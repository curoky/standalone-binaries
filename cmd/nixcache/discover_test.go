package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestDiscoverCacheAndPublicationStates(t *testing.T) {
	roots := packageRoots{Out: "/nix/store/" + strings.Repeat("a", 32) + "-out", Archive: "/nix/store/" + strings.Repeat("b", 32) + "-archive",
		Sources: []string{"/nix/store/" + strings.Repeat("c", 32) + "-source", "/nix/store/" + strings.Repeat("d", 32) + "-source2"}}
	paths := append([]string{roots.Out, roots.Archive}, roots.Sources...)
	for _, test := range []struct {
		name, missing string
		published     bool
		wantCache     bool
	}{
		{"ready", "", true, true},
		{"cache only", "", false, true},
		{"publication only", "all", true, false},
		{"neither", "all", false, false},
		{"out missing", roots.Out, true, false},
		{"archive missing", roots.Archive, true, false},
		{"source missing", roots.Sources[0], true, false},
		{"second source missing", roots.Sources[1], true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			index := &indexSnapshot{entries: map[string]cacheEntry{}}
			for _, path := range paths {
				if test.missing != "all" && test.missing != path {
					hash, err := storeHash(path)
					if err != nil {
						t.Fatal(err)
					}
					index.entries[hash] = cacheEntry{StorePath: path}
				}
			}
			called := false
			check := func(_ context.Context, tag, system, out, archive string) (bool, error) {
				called = true
				if tag != "pkg-darwin-arm64" || system != "aarch64-darwin" || out != roots.Out || archive != roots.Archive {
					t.Fatal("incorrect publication identity")
				}
				return test.published, nil
			}
			statuses, err := discoverPackages(context.Background(), index, map[string]packageRoots{"pkg": roots}, "aarch64-darwin", "darwin-arm64", check)
			if err != nil {
				t.Fatal(err)
			}
			want := []discoveryStatus{{Name: "pkg", CacheReady: test.wantCache, Published: test.published}}
			if !called || !slices.Equal(statuses, want) {
				t.Fatalf("statuses=%v want=%v called=%t", statuses, want, called)
			}
		})
	}
}

func TestDiscoverErrors(t *testing.T) {
	valid := "/nix/store/" + strings.Repeat("a", 32) + "-tool"
	for _, test := range []struct {
		name             string
		roots            packageRoots
		publicationError error
	}{
		{"invalid root", packageRoots{Out: "bad", Archive: valid, Sources: []string{}}, nil},
		{"invalid source", packageRoots{Out: valid, Archive: valid, Sources: []string{"bad"}}, nil},
		{"publication query error", packageRoots{Out: valid, Archive: valid, Sources: []string{}}, errors.New("registry unavailable")},
		{"missing sources", packageRoots{Out: valid, Archive: valid}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			statuses, err := discoverPackages(context.Background(), &indexSnapshot{entries: map[string]cacheEntry{}}, map[string]packageRoots{"pkg": test.roots}, "x86_64-linux", "linux-x86_64",
				func(context.Context, string, string, string, string) (bool, error) {
					return false, test.publicationError
				})
			if err == nil || statuses != nil {
				t.Fatalf("statuses=%v err=%v", statuses, err)
			}
		})
	}
}

func TestDiscoverFrozenIndex(t *testing.T) {
	client := testRegistryClient(t)
	hash := strings.Repeat("a", 32)
	entry := testCacheEntry(t, hash, "tool", []byte("nar"))
	index := frozenIndex{Version: frozenIndexVersion, System: "aarch64-darwin", Entries: map[string]cacheEntry{hash: entry}, NARs: map[string]narBlob{entry.NARURL: {Digest: entry.NARDigest, Size: entry.NARSize}}}
	dir := t.TempDir()
	indexPath, rootsPath := filepath.Join(dir, "index.json"), filepath.Join(dir, "roots.json")
	data, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(indexPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	data, err = json.Marshal(map[string]packageRoots{"tool": {Out: entry.StorePath, Archive: entry.StorePath, Sources: []string{entry.StorePath}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rootsPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	statuses, err := discoverFromFiles(context.Background(), client, "aarch64-darwin", "darwin-arm64", indexPath, rootsPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 1 || !statuses[0].CacheReady || statuses[0].Published {
		t.Fatalf("statuses=%v", statuses)
	}
	if _, err := discoverFromFiles(context.Background(), client, "x86_64-linux", "linux-x86_64", indexPath, rootsPath); err == nil {
		t.Fatal("mismatching index system must fail")
	}
	if err := os.WriteFile(indexPath, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := discoverFromFiles(context.Background(), client, "aarch64-darwin", "darwin-arm64", indexPath, rootsPath); err == nil {
		t.Fatal("invalid index must fail")
	}
}

func TestIndexSystemFlag(t *testing.T) {
	command := newCommand()
	index, _, err := command.Find([]string{"index"})
	if err != nil {
		t.Fatal(err)
	}
	flag := index.Flags().Lookup("system")
	if flag == nil || flag.DefValue != currentSystem() {
		t.Fatal("index must default to the host system and support an explicit target")
	}
	command.SetArgs([]string{"index", "--system", "invalid", "unused.json"})
	if err := command.Execute(); err == nil || !strings.Contains(err.Error(), "unsupported system") {
		t.Fatalf("err=%v", err)
	}
}

func TestDiscoveryBatch(t *testing.T) {
	path := "/nix/store/" + strings.Repeat("a", 32) + "-tool"
	roots := make(map[string]packageRoots)
	for i := range 40 {
		roots[fmt.Sprintf("pkg-%02d", i)] = packageRoots{Out: path, Archive: path, Sources: []string{path}}
	}
	var active, maximum atomic.Int32
	statuses, err := discoverPackages(context.Background(), &indexSnapshot{entries: map[string]cacheEntry{}}, roots, "x86_64-linux", "linux-x86_64",
		func(context.Context, string, string, string, string) (bool, error) {
			count := active.Add(1)
			defer active.Add(-1)
			for old := maximum.Load(); count > old; old = maximum.Load() {
				if maximum.CompareAndSwap(old, count) {
					break
				}
			}
			time.Sleep(time.Millisecond)
			return true, nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != len(roots) || maximum.Load() > 16 || active.Load() != 0 {
		t.Fatalf("statuses=%d peak=%d active=%d", len(statuses), maximum.Load(), active.Load())
	}
	for i, status := range statuses {
		if status.Name != fmt.Sprintf("pkg-%02d", i) || status.CacheReady || !status.Published {
			t.Fatalf("status=%+v", status)
		}
	}
	statuses, err = discoverPackages(context.Background(), &indexSnapshot{}, map[string]packageRoots{}, "x86_64-linux", "linux-x86_64",
		func(context.Context, string, string, string, string) (bool, error) {
			t.Error("empty batch queried registry")
			return false, nil
		})
	if err != nil || statuses == nil || len(statuses) != 0 {
		t.Fatalf("statuses=%v err=%v", statuses, err)
	}
}
