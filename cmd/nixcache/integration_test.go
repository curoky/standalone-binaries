package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func workflowStep(t *testing.T, job, name string) string {
	t.Helper()
	workflowData, err := os.ReadFile("../../.github/workflows/cache-intermediates.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct{ Name, Run string }
		}
	}
	if err := yaml.Unmarshal(workflowData, &workflow); err != nil {
		t.Fatal(err)
	}
	for _, step := range workflow.Jobs[job].Steps {
		if step.Name == name {
			return step.Run
		}
	}
	t.Fatalf("workflow step %s/%s is missing", job, name)
	return ""
}

func TestIntermediateCacheWorkflowTriggers(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/cache-intermediates.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		On map[string]yaml.Node
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	for _, event := range []string{"push", "schedule", "workflow_dispatch"} {
		if _, ok := workflow.On[event]; !ok {
			t.Fatalf("missing %s trigger", event)
		}
	}
	var push struct{ Paths []string }
	pushNode := workflow.On["push"]
	if err := pushNode.Decode(&push); err != nil {
		t.Fatal(err)
	}
	want := []string{".github/workflows/cache-intermediates.yaml", ".github/actions/**", ".github/release-platforms.json", "packages/**", "lib/**", "cmd/binman/install.sh", "flake*"}
	if !slices.Equal(push.Paths, want) {
		t.Fatalf("push paths=%v want=%v", push.Paths, want)
	}
	var schedule []struct{ Cron string }
	scheduleNode := workflow.On["schedule"]
	if err := scheduleNode.Decode(&schedule); err != nil {
		t.Fatal(err)
	}
	if len(schedule) != 1 || schedule[0].Cron != "0 18 * * 6" {
		t.Fatalf("unexpected schedule: %+v", schedule)
	}
}

func TestSelectIntermediateOutputsWorkflow(t *testing.T) {
	script := workflowStep(t, "select", "Select intermediate outputs")
	config := `{"platforms":[{"system":"x86_64-linux","runner":"linux-runner"},{"system":"aarch64-linux","runner":"arm-runner"},{"system":"aarch64-darwin","runner":"darwin-runner"}]}`
	for _, test := range []struct {
		name, outputs, want string
	}{
		{"empty", `{"x86_64-linux":[],"aarch64-linux":[],"aarch64-darwin":[]}`, "matrix={\"include\":[]}\ncount=0\n"},
		{"multiple targets", `{"x86_64-linux":["compiler","library"],"aarch64-linux":["compiler"],"aarch64-darwin":["compiler"]}`,
			`matrix={"include":[{"system":"x86_64-linux","runner":"linux-runner","name":"compiler"},{"system":"x86_64-linux","runner":"linux-runner","name":"library"},{"system":"aarch64-linux","runner":"arm-runner","name":"compiler"},{"system":"aarch64-darwin","runner":"darwin-runner","name":"compiler"}]}` + "\ncount=4\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, ".github"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".github", "release-platforms.json"), []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "nix"), []byte("#!/bin/sh\nprintf '%s\\n' \"$TEST_OUTPUTS\"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("TEST_OUTPUTS", test.outputs)
			t.Setenv("GITHUB_OUTPUT", filepath.Join(dir, "outputs"))
			command := exec.Command("bash", "-c", script)
			command.Dir = dir
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("output=%s err=%v", output, err)
			}
			output, err := os.ReadFile(filepath.Join(dir, "outputs"))
			if err != nil {
				t.Fatal(err)
			}
			if string(output) != test.want {
				t.Fatalf("outputs=%s want=%s", output, test.want)
			}
		})
	}
}

func TestCacheIntermediateOutputsWorkflow(t *testing.T) {
	script := workflowStep(t, "cache", "Cache intermediate output")
	ordinary, err := os.ReadFile("../../.github/workflows/build-platform.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ordinary), "Cache intermediate output") || strings.Contains(string(ordinary), ".#intermediates.") {
		t.Fatal("ordinary package workflow still prepares intermediate outputs")
	}
	path := "/nix/store/" + strings.Repeat("a", 32) + "-tool"
	for _, test := range []struct {
		name, probeStatus, buildStatus, pushStatus string
		wantBuild, wantPush, wantError             bool
	}{
		{"hit", "0", "0", "0", false, false, false},
		{"miss", "1", "0", "0", true, true, false},
		{"probe error", "2", "0", "0", false, false, true},
		{"build error", "1", "1", "0", true, false, true},
		{"upload error", "1", "0", "1", true, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			bin := filepath.Join(dir, "bin")
			if err := os.Mkdir(bin, 0700); err != nil {
				t.Fatal(err)
			}
			helpers := map[string]string{
				"nix":      "printf 'nix %s\\n' \"$*\" >>\"$TEST_CALLS\"\ncase $1 in\neval) printf '%s\\n' \"$TEST_PATH\" ;;\nbuild) exit \"$BUILD_STATUS\" ;;\nesac\n",
				"nixcache": "printf 'nixcache %s\\n' \"$*\" >>\"$TEST_CALLS\"\ncase $1 in\nprobe) exit \"$PROBE_STATUS\" ;;\npush) exit \"$PUSH_STATUS\" ;;\nesac\n",
			}
			for name, body := range helpers {
				if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body), 0700); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("RUNNER_TEMP", dir)
			t.Setenv("SYSTEM", "x86_64-linux")
			t.Setenv("INTERMEDIATE_NAME", "tool")
			t.Setenv("NIXCACHE_SUBSTITUTER", "http://127.0.0.1:37515?trusted=true")
			t.Setenv("TEST_PATH", path)
			t.Setenv("TEST_CALLS", filepath.Join(dir, "calls"))
			t.Setenv("PROBE_STATUS", test.probeStatus)
			t.Setenv("BUILD_STATUS", test.buildStatus)
			t.Setenv("PUSH_STATUS", test.pushStatus)
			output, err := exec.Command("bash", "-c", script).CombinedOutput()
			if (err != nil) != test.wantError {
				t.Fatalf("output=%s err=%v", output, err)
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil {
				t.Fatal(err)
			}
			want := "nix eval --accept-flake-config --raw .#intermediates.x86_64-linux.tool.outPath\n" +
				"nixcache probe " + path + "\n"
			if test.wantBuild {
				want += "nix build --option extra-substituters http://127.0.0.1:37515?trusted=true --no-link .#intermediates.x86_64-linux.tool\n"
			}
			if test.wantPush {
				want += "nixcache push --key intermediate/tool " + path + "\n"
			}
			if string(calls) != want {
				t.Fatalf("calls=%s want=%s", calls, want)
			}
		})
	}
}

func TestDiscoverySelectionWorkflow(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/build-platform.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct{ Steps []struct{ Name, Run string } }
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	var script string
	for _, step := range workflow.Jobs["discover"].Steps {
		if step.Name == "Select packages" {
			script = step.Run
		}
	}
	if script == "" {
		t.Fatal("discovery selection step is missing")
	}
	for _, test := range []struct {
		name, event, pkg, skip, roots, statuses, queryStatus string
		count                                                int
		checked, wantError                                   bool
	}{
		{name: "ready", event: "push", roots: `{"tool":{}}`, statuses: `[{"name":"tool","cacheReady":true,"published":true}]`, checked: true},
		{name: "cache only", event: "push", roots: `{"tool":{}}`, statuses: `[{"name":"tool","cacheReady":true,"published":false}]`, count: 1, checked: true},
		{name: "publication only", event: "push", roots: `{"tool":{}}`, statuses: `[{"name":"tool","cacheReady":false,"published":true}]`, count: 1, checked: true},
		{name: "neither", event: "push", roots: `{"tool":{}}`, statuses: `[{"name":"tool","cacheReady":false,"published":false}]`, count: 1, checked: true},
		{name: "schedule", event: "schedule", roots: `{"tool":{}}`, count: 1},
		{name: "skip", event: "workflow_dispatch", skip: "true", roots: `{"tool":{}}`, count: 1},
		{name: "single excluded package", event: "workflow_dispatch", pkg: "excluded", count: 1},
		{name: "empty", event: "push", roots: `{}`, statuses: `[]`, checked: true},
		{name: "query error", event: "push", roots: `{"tool":{}}`, queryStatus: "2", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, body := range map[string]string{
				"nix":      "printf 'nix %s\\n' \"$*\" >>\"$TEST_CALLS\"\nprintf '%s\\n' \"$TEST_ROOTS\"\n",
				"nixcache": "printf 'nixcache %s\\n' \"$*\" >>\"$TEST_CALLS\"\nprintf '%s\\n' \"$TEST_STATUSES\"\nexit \"$QUERY_STATUS\"\n",
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0700); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("RUNNER_TEMP", dir)
			t.Setenv("GITHUB_OUTPUT", filepath.Join(dir, "outputs"))
			t.Setenv("TEST_CALLS", filepath.Join(dir, "calls"))
			t.Setenv("TEST_ROOTS", test.roots)
			t.Setenv("TEST_STATUSES", test.statuses)
			t.Setenv("EVENT_NAME", test.event)
			t.Setenv("PACKAGE_NAME", test.pkg)
			t.Setenv("SKIP_DISCOVER", test.skip)
			t.Setenv("SYSTEM", "aarch64-darwin")
			t.Setenv("ARTIFACT_SUFFIX", "darwin-arm64")
			t.Setenv("EXCLUDE_PKGS", "excluded")
			t.Setenv("PUSH_EXCLUDE_PKGS", "slow")
			status := test.queryStatus
			if status == "" {
				status = "0"
			}
			t.Setenv("QUERY_STATUS", status)
			command := exec.Command("bash", "-c", script)
			command.Dir = dir
			output, err := command.CombinedOutput()
			if (err != nil) != test.wantError {
				t.Fatalf("output=%s err=%v", output, err)
			}
			outputs, err := os.ReadFile(filepath.Join(dir, "outputs"))
			if test.wantError {
				if !os.IsNotExist(err) {
					t.Fatalf("failed discovery wrote outputs: %s", outputs)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			wantCount := "count=0\n"
			if test.count == 1 {
				wantCount = "count=1\n"
			}
			if !strings.Contains(string(outputs), wantCount) {
				t.Fatalf("outputs=%s", outputs)
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if strings.Contains(string(calls), "nixcache discover") != test.checked {
				t.Fatalf("calls=%s", calls)
			}
			if test.pkg != "" && len(calls) > 0 {
				t.Fatalf("single package should not eval or probe: %s", calls)
			}
			if !test.checked && !strings.Contains(string(outputs), "hits=not-checked\npublished=not-checked") {
				t.Fatalf("outputs=%s", outputs)
			}
			if test.event == "push" && !strings.Contains(string(calls), "builtins.removeAttrs") {
				t.Fatalf("exclusions must precede eval: %s", calls)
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
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := pushPaths(context.Background(), client, repoRoot, "integration-test", storePaths); err != nil {
		t.Fatal(err)
	}

	t.Chdir(t.TempDir())
	indexPath := filepath.Join(t.TempDir(), "index.json")
	if err := createFrozenIndex(context.Background(), client, currentSystem(), indexPath); err != nil {
		t.Fatal(err)
	}
	current, err := loadFrozenIndex(indexPath, currentSystem())
	if err != nil {
		t.Fatal(err)
	}
	index := newCacheIndex(client, currentSystem())
	index.current.Store(current)
	server := httptest.NewServer(withAccessLog(http.HandlerFunc(index.serveHTTP)))
	t.Cleanup(server.Close)

	destination := "file://" + filepath.Join(t.TempDir(), "cache")
	args := []string{"copy", "--no-check-sigs", "--from", server.URL, "--to", destination}
	command := exec.Command(nix, append(args, storePaths...)...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		t.Fatal(err)
	}

	cacheDir := strings.TrimPrefix(destination, "file://")
	for _, storePath := range storePaths {
		hash, err := storeHash(storePath)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(cacheDir, hash+".narinfo")); err != nil {
			t.Fatalf("copied narinfo is missing for %s: %v", storePath, err)
		}
	}
}
