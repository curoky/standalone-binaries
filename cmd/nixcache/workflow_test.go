package main

import (
	"context"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type actionStep struct{ Name, Uses, Run string }

func readActionSteps(t *testing.T, name string) []actionStep {
	t.Helper()
	data, err := os.ReadFile("../../.github/actions/" + name + "/action.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var action struct{ Runs struct{ Steps []actionStep } }
	if err := yaml.Unmarshal(data, &action); err != nil {
		t.Fatal(err)
	}
	return action.Runs.Steps
}

func workflowStep(t *testing.T, file, job, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../.github/workflows/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct{ Steps []actionStep }
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	for _, step := range workflow.Jobs[job].Steps {
		if step.Name == name {
			return step.Run
		}
	}
	t.Fatalf("missing step %s/%s/%s", file, job, name)
	return ""
}

func TestCompositeActionsAndWorkflowBoundaries(t *testing.T) {
	for _, name := range []string{"install-nixcache", "setup-nix-cache"} {
		for _, step := range readActionSteps(t, name) {
			if step.Run == "" {
				continue
			}
			cmd := exec.Command("bash", "-n")
			cmd.Stdin = strings.NewReader(step.Run)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s/%s bash -n: %s %v", name, step.Name, out, err)
			}
			if sc, err := exec.LookPath("shellcheck"); err == nil {
				cmd := exec.Command(sc, "--shell=bash", "-")
				cmd.Stdin = strings.NewReader(step.Run)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s/%s shellcheck: %s %v", name, step.Name, out, err)
				}
			}
		}
	}

	paths, err := filepath.Glob("../../.github/workflows/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var wf struct {
			Jobs map[string]struct {
				RunsOn string `yaml:"runs-on"`
				Steps  []actionStep
			}
		}
		if err := yaml.Unmarshal(data, &wf); err != nil {
			t.Fatal(err)
		}
		if filepath.Base(p) == "build-platform.yaml" {
			if wf.Jobs["discover"].RunsOn != "ubuntu-latest" || wf.Jobs["build"].RunsOn != "${{ inputs.runner }}" {
				t.Fatal("discover must run on Linux and build on target runner")
			}
		}
		for _, job := range wf.Jobs {
			for _, step := range job.Steps {
				if (strings.Contains(step.Uses, "setup-go") || strings.Contains(step.Run, "go build")) && filepath.Base(p) != "build-cmd.yaml" {
					t.Fatalf("Go build outside build-cmd.yaml: %s", p)
				}
			}
		}
	}
}

func TestInstallNixcacheAction(t *testing.T) {
	steps := readActionSteps(t, "install-nixcache")
	script := steps[len(steps)-1].Run
	for _, tc := range []struct {
		name, bootstrapStatus, installStatus string
		wantErr                              bool
	}{
		{"success", "0", "0", false},
		{"bootstrap error", "1", "0", true},
		{"install error", "0", "1", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			_ = os.MkdirAll(filepath.Join(dir, "cmd", "binman"), 0o700)
			for p, body := range map[string]string{
				filepath.Join(dir, "cmd", "binman", "install.sh"): "#!/bin/sh\n[ \"$BOOTSTRAP_STATUS\" = 0 ] || exit \"$BOOTSTRAP_STATUS\"\nmkdir -p \"$2/bin\"\ncp \"$TEST_BM\" \"$2/bin/bm\"\n",
				filepath.Join(dir, "bm"):                          "#!/bin/sh\n[ \"$INSTALL_STATUS\" = 0 ] || exit \"$INSTALL_STATUS\"\ncp \"$TEST_NIXCACHE\" \"$2/bin/nixcache\"\n",
				filepath.Join(dir, "nixcache"):                    "#!/bin/sh\nexit 0\n",
			} {
				_ = os.WriteFile(p, []byte(body), 0o755)
			}
			prefix := filepath.Join(dir, "prefix")
			t.Setenv("RUNNER_TEMP", prefix)
			t.Setenv("GITHUB_PATH", filepath.Join(dir, "paths"))
			t.Setenv("TEST_BM", filepath.Join(dir, "bm"))
			t.Setenv("TEST_NIXCACHE", filepath.Join(dir, "nixcache"))
			t.Setenv("BOOTSTRAP_STATUS", tc.bootstrapStatus)
			t.Setenv("INSTALL_STATUS", tc.installStatus)
			cmd := exec.Command("bash", "-e", "-o", "pipefail", "-c", script)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if (err != nil) != tc.wantErr {
				t.Fatalf("out=%s err=%v", out, err)
			}
			paths, err := os.ReadFile(filepath.Join(dir, "paths"))
			if tc.wantErr {
				if !os.IsNotExist(err) {
					t.Fatalf("failed install published PATH: %s", paths)
				}
				return
			}
			if err != nil || string(paths) != filepath.Join(prefix, "bin")+"\n" {
				t.Fatalf("paths=%q err=%v", paths, err)
			}
		})
	}
}

func TestIntermediateCacheWorkflowTriggersAndCacheStep(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/cache-intermediates.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		On map[string]yaml.Node
	}
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	for _, event := range []string{"push", "schedule", "workflow_dispatch"} {
		if _, ok := wf.On[event]; !ok {
			t.Fatalf("missing %s trigger", event)
		}
	}
	var sched []struct{ Cron string }
	schedNode := wf.On["schedule"]
	if err := schedNode.Decode(&sched); err != nil || len(sched) != 1 || sched[0].Cron != "0 18 * * 6" {
		t.Fatalf("schedule=%+v err=%v", sched, err)
	}

	script := workflowStep(t, "cache-intermediates.yaml", "cache", "Cache intermediate output")
	path := "/nix/store/" + strings.Repeat("a", 32) + "-go"
	for _, tc := range []struct {
		name, buildStatus, pushStatus string
		wantErr                       bool
	}{
		{"ok", "0", "0", false},
		{"build error", "1", "0", true},
		{"push error", "0", "1", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			bin := filepath.Join(dir, "bin")
			_ = os.Mkdir(bin, 0o700)
			_ = os.WriteFile(filepath.Join(bin, "nix"), []byte("#!/bin/sh\nprintf 'nix %s\\n' \"$*\" >>\"$TEST_CALLS\"\ncase $1 in\neval) printf '%s\\n' \"$TEST_PATH\" ;;\nbuild) exit \"$BUILD_STATUS\" ;;\nesac\n"), 0o700)
			_ = os.WriteFile(filepath.Join(bin, "nixcache"), []byte("#!/bin/sh\nprintf 'nixcache %s\\n' \"$*\" >>\"$TEST_CALLS\"\nexit \"$PUSH_STATUS\"\n"), 0o700)
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("RUNNER_TEMP", dir)
			t.Setenv("SYSTEM", "x86_64-linux")
			t.Setenv("INTERMEDIATE_NAME", "go")
			t.Setenv("NIXCACHE_STORE", "http://127.0.0.1:37515")
			t.Setenv("NIXCACHE_SUBSTITUTER", "http://127.0.0.1:37515?trusted=true")
			t.Setenv("TEST_PATH", path)
			t.Setenv("TEST_CALLS", filepath.Join(dir, "calls"))
			t.Setenv("BUILD_STATUS", tc.buildStatus)
			t.Setenv("PUSH_STATUS", tc.pushStatus)
			out, err := exec.Command("bash", "-c", script).CombinedOutput()
			if (err != nil) != tc.wantErr {
				t.Fatalf("out=%s err=%v", out, err)
			}
			calls, _ := os.ReadFile(filepath.Join(dir, "calls"))
			if !tc.wantErr && !strings.Contains(string(calls), "nixcache push --cache http://127.0.0.1:37515 "+path) {
				t.Fatalf("calls=%s", calls)
			}
		})
	}
}

func TestSelectIntermediateOutputsWorkflow(t *testing.T) {
	script := workflowStep(t, "cache-intermediates.yaml", "select", "Select intermediate outputs")
	config := `{"platforms":[{"system":"x86_64-linux","runner":"linux-runner"},{"system":"aarch64-darwin","runner":"darwin-runner"}]}`
	for _, tc := range []struct {
		name, outputs, missingOut, probeExit, want string
		wantCalls                                  int
		wantErr                                    bool
	}{
		{"all hit", `{"x86_64-linux":{"go":"/nix/store/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-go","ghc":"/nix/store/cccccccccccccccccccccccccccccccc-ghc"},"aarch64-darwin":{}}`, "", "0", "matrix={\"include\":[]}\ncount=0\n", 1, false},
		{"partial miss single call per platform", `{"x86_64-linux":{"go":"/nix/store/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-go","ghc":"/nix/store/cccccccccccccccccccccccccccccccc-ghc"},"aarch64-darwin":{"ghc":"/nix/store/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb-ghc"}}`,
			"/nix/store/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-go\n/nix/store/bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb-ghc", "0",
			`matrix={"include":[{"system":"x86_64-linux","runner":"linux-runner","name":"go"},{"system":"aarch64-darwin","runner":"darwin-runner","name":"ghc"}]}` + "\ncount=2\n", 2, false},
		{"probe error", `{"x86_64-linux":{"go":"/nix/store/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-go"}}`, "", "2", "", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			_ = os.Mkdir(filepath.Join(dir, ".github"), 0o700)
			_ = os.WriteFile(filepath.Join(dir, ".github", "release-platforms.json"), []byte(config), 0o600)
			_ = os.WriteFile(filepath.Join(dir, "nix"), []byte("#!/bin/sh\nprintf '%s\\n' \"$TEST_OUTPUTS\"\n"), 0o700)
			_ = os.WriteFile(filepath.Join(dir, "nixcache"), []byte("#!/bin/sh\nprintf 'probe %s\\n' \"$*\" >>\"$TEST_CALLS\"\nprintf '%s\\n' \"$TEST_MISSING\"\nexit \"$TEST_EXIT\"\n"), 0o700)
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("TEST_OUTPUTS", tc.outputs)
			t.Setenv("TEST_MISSING", tc.missingOut)
			t.Setenv("TEST_EXIT", tc.probeExit)
			t.Setenv("TEST_CALLS", filepath.Join(dir, "calls"))
			t.Setenv("GITHUB_OUTPUT", filepath.Join(dir, "out"))
			cmd := exec.Command("bash", "-c", script)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if (err != nil) != tc.wantErr {
				t.Fatalf("out=%s err=%v", out, err)
			}
			if !tc.wantErr {
				got, _ := os.ReadFile(filepath.Join(dir, "out"))
				if string(got) != tc.want {
					t.Fatalf("got=%s want=%s", got, tc.want)
				}
				calls, _ := os.ReadFile(filepath.Join(dir, "calls"))
				if count := len(strings.Split(strings.TrimSpace(string(calls)), "\n")); count != tc.wantCalls {
					t.Fatalf("probe calls=%d want %d:\n%s", count, tc.wantCalls, calls)
				}
			}
		})
	}
}

func TestProbeCommandExitCodes(t *testing.T) {
	if os.Getenv("NIXCACHE_TEST_CLI") == "1" {
		os.Args = append([]string{"nixcache"}, strings.Split(os.Getenv("NIXCACHE_TEST_ARGS"), "\n")...)
		os.Exit(run())
	}
	// Invalid system triggers probeCommandError -> exit code 2.
	cmd := exec.Command(os.Args[0], "-test.run=^TestProbeCommandExitCodes$")
	cmd.Env = append(os.Environ(), "NIXCACHE_TEST_CLI=1", "NIXCACHE_TEST_ARGS=probe\n--system\ninvalid\n/nix/store/"+strings.Repeat("a", 32)+"-x")
	out, _ := cmd.CombinedOutput()
	if cmd.ProcessState.ExitCode() != probeErrorExitCode {
		t.Fatalf("invalid system exit=%d want %d output=%s", cmd.ProcessState.ExitCode(), probeErrorExitCode, out)
	}
}

func TestDiscoverySelectionWorkflow(t *testing.T) {
	script := workflowStep(t, "build-platform.yaml", "discover", "Select packages")
	for _, tc := range []struct {
		name, event, pkg, roots, statuses, queryStatus string
		wantCount                                      string
		wantErr                                        bool
	}{
		{"ready", "push", "", `{"tool":{}}`, `[{"name":"tool","cacheReady":true,"published":true}]`, "0", "count=0\n", false},
		{"cache miss", "push", "", `{"tool":{}}`, `[{"name":"tool","cacheReady":false,"published":true}]`, "0", "count=1\n", false},
		{"schedule", "schedule", "", `{"tool":{}}`, ``, "0", "count=1\n", false},
		{"single package", "workflow_dispatch", "tool", ``, ``, "0", "count=1\n", false},
		{"query error", "push", "", `{"tool":{}}`, ``, "2", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			_ = os.WriteFile(filepath.Join(dir, "nix"), []byte("#!/bin/sh\nprintf '%s\\n' \"$TEST_ROOTS\"\n"), 0o700)
			_ = os.WriteFile(filepath.Join(dir, "nixcache"), []byte("#!/bin/sh\nprintf '%s\\n' \"$TEST_STATUSES\"\nexit \"$QUERY_STATUS\"\n"), 0o700)
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("GITHUB_OUTPUT", filepath.Join(dir, "out"))
			t.Setenv("TEST_ROOTS", tc.roots)
			t.Setenv("TEST_STATUSES", tc.statuses)
			t.Setenv("QUERY_STATUS", tc.queryStatus)
			t.Setenv("EVENT_NAME", tc.event)
			t.Setenv("PACKAGE_NAME", tc.pkg)
			t.Setenv("SKIP_DISCOVER", "false")
			t.Setenv("SYSTEM", "aarch64-darwin")
			t.Setenv("ARTIFACT_SUFFIX", "darwin-arm64")
			t.Setenv("EXCLUDE_PKGS", "excluded")
			t.Setenv("PUSH_EXCLUDE_PKGS", "slow")
			cmd := exec.Command("bash", "-c", script)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if (err != nil) != tc.wantErr {
				t.Fatalf("out=%s err=%v", out, err)
			}
			if !tc.wantErr {
				got, _ := os.ReadFile(filepath.Join(dir, "out"))
				if !strings.Contains(string(got), tc.wantCount) {
					t.Fatalf("outputs=%s want %s", got, tc.wantCount)
				}
			}
		})
	}
}

func TestNixRoundTrip(t *testing.T) {
	storePaths := strings.Fields(os.Getenv("NIXCACHE_TEST_STORE_PATH"))
	if len(storePaths) == 0 {
		t.Skip("set NIXCACHE_TEST_STORE_PATH to run the Nix integration test")
	}
	nix, err := exec.LookPath("nix")
	if err != nil {
		t.Skip("nix is not available")
	}

	client := testRegistryClient(t)
	ctx := context.Background()
	closure, err := closurePaths(ctx, storePaths)
	if err != nil {
		t.Fatal(err)
	}

	// Exercise partial-hit incremental push: seed a proper subset of dependencies
	// first, then push the remaining parent paths through both direct GHCR and
	// local --cache serve modes.
	if len(closure) >= 3 {
		dep1 := closure[0]
		if err := pushPaths(ctx, client, currentSystem(), "", []string{dep1}); err != nil {
			t.Fatalf("seed dep1: %v", err)
		}
		// Partial hit via direct GHCR snapshot (pushing dep2 referencing or alongside dep1).
		if err := pushPaths(ctx, client, currentSystem(), "", closure[:len(closure)/2]); err != nil {
			t.Fatalf("partial hit via registry: %v", err)
		}
		// Start local serve with the partial cache, then push the full storePaths via --cache.
		partialSnap, err := client.loadSnapshot(ctx, currentSystem())
		if err != nil {
			t.Fatal(err)
		}
		partialSrv := httptest.NewServer(func() *cacheServer {
			h := &cacheServer{client: client}
			h.snapshot.Store(partialSnap)
			return h
		}())
		defer partialSrv.Close()
		if err := pushPaths(ctx, client, currentSystem(), partialSrv.URL, storePaths); err != nil {
			t.Fatalf("partial hit via --cache: %v", err)
		}
	} else {
		if err := pushPaths(ctx, client, currentSystem(), "", storePaths); err != nil {
			t.Fatal(err)
		}
	}
	tags1, err := client.repositoryTags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := client.loadSnapshot(ctx, currentSystem())
	if err != nil {
		t.Fatal(err)
	}
	handler := &cacheServer{client: client}
	handler.snapshot.Store(snap)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	// Second push using --cache against local serve must be a no-op with zero new delta.
	if err := pushPaths(ctx, client, currentSystem(), server.URL, storePaths); err != nil {
		t.Fatal(err)
	}
	tags2, err := client.repositoryTags(ctx)
	if err != nil || !slices.Equal(tags1, tags2) {
		t.Fatalf("redundant delta pushed: before=%v after=%v err=%v", tags1, tags2, err)
	}

	dest := "file://" + filepath.Join(t.TempDir(), "cache")
	cmd := exec.Command(nix, append([]string{"copy", "--no-check-sigs", "--from", server.URL, "--to", dest}, storePaths...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	for _, sp := range storePaths {
		hash, _ := storeHash(sp)
		if _, err := os.Stat(filepath.Join(strings.TrimPrefix(dest, "file://"), hash+narInfoSuffix)); err != nil {
			t.Fatalf("missing copied narinfo for %s: %v", sp, err)
		}
	}
}
