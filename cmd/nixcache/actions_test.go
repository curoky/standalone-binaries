package main

import (
	"os"
	"os/exec"
	"path/filepath"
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

func TestCompositeActionScripts(t *testing.T) {
	for _, name := range []string{"install-nixcache", "setup-nix-cache"} {
		for _, step := range readActionSteps(t, name) {
			if step.Run == "" {
				continue
			}
			t.Run(name+"/"+step.Name, func(t *testing.T) {
				command := exec.Command("bash", "-n")
				command.Stdin = strings.NewReader(step.Run)
				if output, err := command.CombinedOutput(); err != nil {
					t.Fatalf("bash -n: %s %v", output, err)
				}
				if shellcheck, err := exec.LookPath("shellcheck"); err == nil {
					command := exec.Command(shellcheck, "--shell=bash", "-")
					command.Stdin = strings.NewReader(step.Run)
					if output, err := command.CombinedOutput(); err != nil {
						t.Fatalf("shellcheck: %s %v", output, err)
					}
				}
			})
		}
	}
}

func TestInstallNixcacheAction(t *testing.T) {
	steps := readActionSteps(t, "install-nixcache")
	script := steps[len(steps)-1].Run
	for _, test := range []struct {
		name, bootstrapStatus, installStatus string
		wantError                            bool
	}{
		{"success", "0", "0", false},
		{"bootstrap error", "1", "0", true},
		{"install error", "0", "1", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			bootstrap := filepath.Join(dir, "cmd", "binman")
			if err := os.MkdirAll(bootstrap, 0700); err != nil {
				t.Fatal(err)
			}
			helpers := map[string]string{
				filepath.Join(bootstrap, "install.sh"): "#!/bin/sh\nprintf 'bootstrap %s\\n' \"$*\" >>\"$TEST_CALLS\"\n[ \"$BOOTSTRAP_STATUS\" = 0 ] || exit \"$BOOTSTRAP_STATUS\"\nmkdir -p \"$2/bin\"\ncp \"$TEST_BM\" \"$2/bin/bm\"\n",
				filepath.Join(dir, "bm"):               "#!/bin/sh\nprintf 'bm %s\\n' \"$*\" >>\"$TEST_CALLS\"\n[ \"$INSTALL_STATUS\" = 0 ] || exit \"$INSTALL_STATUS\"\ncp \"$TEST_NIXCACHE\" \"$2/bin/nixcache\"\n",
				filepath.Join(dir, "nixcache"):         "#!/bin/sh\nexit 0\n",
			}
			for path, body := range helpers {
				if err := os.WriteFile(path, []byte(body), 0755); err != nil {
					t.Fatal(err)
				}
			}
			prefix := filepath.Join(dir, "prefix")
			t.Setenv("RUNNER_TEMP", prefix)
			t.Setenv("GITHUB_PATH", filepath.Join(dir, "paths"))
			t.Setenv("TEST_CALLS", filepath.Join(dir, "calls"))
			t.Setenv("TEST_BM", filepath.Join(dir, "bm"))
			t.Setenv("TEST_NIXCACHE", filepath.Join(dir, "nixcache"))
			t.Setenv("BOOTSTRAP_STATUS", test.bootstrapStatus)
			t.Setenv("INSTALL_STATUS", test.installStatus)
			command := exec.Command("bash", "-e", "-o", "pipefail", "-c", script)
			command.Dir = dir
			output, err := command.CombinedOutput()
			if (err != nil) != test.wantError {
				t.Fatalf("output=%s err=%v", output, err)
			}
			paths, err := os.ReadFile(filepath.Join(dir, "paths"))
			if test.wantError {
				if !os.IsNotExist(err) {
					t.Fatalf("failed install published PATH: %s", paths)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(paths) != filepath.Join(prefix, "bin")+"\n" {
				t.Fatalf("PATH=%s", paths)
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil {
				t.Fatal(err)
			}
			want := "bootstrap --prefix " + prefix + "\nbm --prefix " + prefix + " install nixcache\n"
			if string(calls) != want {
				t.Fatalf("calls=%s want=%s", calls, want)
			}
			info, err := os.Stat(filepath.Join(prefix, "bin", "nixcache"))
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm()&0111 == 0 {
				t.Fatal("installed client is not executable")
			}
		})
	}
}

func TestPlanningAndBuildBoundary(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/build-platform.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			RunsOn string `yaml:"runs-on"`
			Steps  []actionStep
		}
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	if workflow.Jobs["discover"].RunsOn != "ubuntu-latest" || workflow.Jobs["build"].RunsOn != "${{ inputs.runner }}" {
		t.Fatal("planning must use Linux and builds must use the target runner")
	}
	for _, step := range workflow.Jobs["build"].Steps {
		if strings.Contains(step.Uses, "setup-go") || strings.Contains(step.Run, "go build") {
			t.Fatal("package jobs must install published tools, not recompile them")
		}
	}
}

func TestCommandBuildBoundary(t *testing.T) {
	paths, err := filepath.Glob("../../.github/workflows/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var workflow struct {
			Jobs map[string]struct{ Steps []actionStep }
		}
		if err := yaml.Unmarshal(data, &workflow); err != nil {
			t.Fatal(err)
		}
		for _, job := range workflow.Jobs {
			for _, step := range job.Steps {
				if (strings.Contains(step.Uses, "setup-go") || strings.Contains(step.Run, "go build")) && filepath.Base(path) != "build-cmd.yaml" {
					t.Fatalf("Go builds must be confined to build-cmd: %s", path)
				}
			}
		}
	}
}
