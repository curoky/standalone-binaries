package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/opencontainers/image-spec/specs-go"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content"
)

func TestProbePaths(t *testing.T) {
	client := testRegistryClient(t)
	hash := strings.Repeat("a", 32)
	entry := testCacheEntry(t, hash, "tool", []byte("nar"))
	if _, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{hash: entry}); err != nil {
		t.Fatal(err)
	}

	missPath := "/nix/store/" + strings.Repeat("b", 32) + "-miss"
	if missing, err := probePaths(context.Background(), client, "x86_64-linux", []string{entry.StorePath}); err != nil || len(missing) != 0 {
		t.Fatalf("hit: missing=%v err=%v", missing, err)
	}
	if missing, err := probePaths(context.Background(), client, "x86_64-linux", []string{entry.StorePath, missPath}); err != nil || !slices.Equal(missing, []string{missPath}) {
		t.Fatalf("batch: missing=%v err=%v", missing, err)
	}
	if missing, err := probePaths(context.Background(), client, "aarch64-darwin", []string{entry.StorePath}); err != nil || !slices.Equal(missing, []string{entry.StorePath}) {
		t.Fatalf("wrong system: missing=%v err=%v", missing, err)
	}
	if _, err := probePaths(context.Background(), client, "x86_64-linux", []string{"/nix/store/" + hash + "-wrong-name"}); err == nil {
		t.Fatal("expected StorePath mismatch error")
	}
}

func TestDiscoverPackagesAndBatchLimit(t *testing.T) {
	roots := packageRoots{
		Out:     "/nix/store/" + strings.Repeat("a", 32) + "-out",
		Archive: "/nix/store/" + strings.Repeat("b", 32) + "-archive",
		Sources: []string{"/nix/store/" + strings.Repeat("c", 32) + "-src"},
	}
	snap := &cacheSnapshot{entries: map[string]cacheEntry{
		strings.Repeat("a", 32): {StorePath: roots.Out},
		strings.Repeat("b", 32): {StorePath: roots.Archive},
		strings.Repeat("c", 32): {StorePath: roots.Sources[0]},
	}}

	got, err := discoverPackages(context.Background(), snap, map[string]packageRoots{"pkg": roots}, "aarch64-darwin", "darwin-arm64",
		func(_ context.Context, tag, sys, out, archive string) (bool, error) {
			if tag != "pkg-darwin-arm64" || sys != "aarch64-darwin" || out != roots.Out || archive != roots.Archive {
				t.Fatal("wrong publication args")
			}
			return true, nil
		})
	if err != nil || !slices.Equal(got, []discoveryStatus{{Name: "pkg", CacheReady: true, Published: true}}) {
		t.Fatalf("got=%v err=%v", got, err)
	}

	// Publication errors abort discovery instead of reporting a miss.
	if _, err := discoverPackages(context.Background(), snap, map[string]packageRoots{"pkg": roots}, "x86_64-linux", "linux-x86_64",
		func(context.Context, string, string, string, string) (bool, error) { return false, errors.New("boom") }); err == nil {
		t.Fatal("expected publication error")
	}

	// Concurrency stays bounded by loadConcurrency.
	batch := make(map[string]packageRoots)
	for i := range 32 {
		batch[fmt.Sprintf("pkg-%02d", i)] = roots
	}
	var active, peak atomic.Int32
	statuses, err := discoverPackages(context.Background(), snap, batch, "x86_64-linux", "linux-x86_64",
		func(context.Context, string, string, string, string) (bool, error) {
			cur := active.Add(1)
			defer active.Add(-1)
			for old := peak.Load(); cur > old && !peak.CompareAndSwap(old, cur); old = peak.Load() {
			}
			time.Sleep(time.Millisecond)
			return false, nil
		})
	if err != nil || len(statuses) != 32 || peak.Load() > loadConcurrency {
		t.Fatalf("len=%d peak=%d err=%v", len(statuses), peak.Load(), err)
	}
}

func TestDiscoverFromRegistryAndPublicationIdentity(t *testing.T) {
	ctx := context.Background()
	cacheClient := testRegistryClient(t)
	artifactClient := testRegistryClient(t)

	hash := strings.Repeat("a", 32)
	entry := testCacheEntry(t, hash, "tool", []byte("nar"))
	if _, err := cacheClient.pushDelta(ctx, "aarch64-darwin", map[string]cacheEntry{hash: entry}); err != nil {
		t.Fatal(err)
	}

	// Publish matching tool OCI manifest.
	tarball := []byte("tarball")
	layer := content.NewDescriptorFromBytes(archiveMediaType, tarball)
	if err := artifactClient.repo.Blobs().Push(ctx, layer, bytes.NewReader(tarball)); err != nil {
		t.Fatal(err)
	}
	cfg := content.NewDescriptorFromBytes(ocispec.MediaTypeImageConfig, []byte("{}"))
	if err := artifactClient.repo.Blobs().Push(ctx, cfg, bytes.NewReader([]byte("{}"))); err != nil {
		t.Fatal(err)
	}
	manifestBytes, _ := json.Marshal(ocispec.Manifest{
		Versioned: specs.Versioned{SchemaVersion: 2},
		MediaType: ocispec.MediaTypeImageManifest,
		Config:    cfg,
		Layers:    []ocispec.Descriptor{layer},
		Annotations: map[string]string{
			publicationSystem:  "aarch64-darwin",
			publicationOut:     entry.StorePath,
			publicationArchive: entry.StorePath,
		},
	})
	if err := artifactClient.repo.PushReference(ctx, content.NewDescriptorFromBytes(ocispec.MediaTypeImageManifest, manifestBytes), bytes.NewReader(manifestBytes), "tool-darwin-arm64"); err != nil {
		t.Fatal(err)
	}

	rootsPath := filepath.Join(t.TempDir(), "roots.json")
	data, _ := json.Marshal(map[string]packageRoots{"tool": {Out: entry.StorePath, Archive: entry.StorePath, Sources: []string{entry.StorePath}}})
	if err := os.WriteFile(rootsPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	statuses, err := discoverFromRegistry(ctx, cacheClient, artifactClient, "aarch64-darwin", "darwin-arm64", rootsPath)
	if err != nil || !slices.Equal(statuses, []discoveryStatus{{Name: "tool", CacheReady: true, Published: true}}) {
		t.Fatalf("statuses=%v err=%v", statuses, err)
	}

	// Auth/protocol errors must fail closed, never report a miss.
	badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer badServer.Close()
	badClient, err := newRegistryClient(badServer.Listener.Addr().String()+"/artifacts", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := publicationReady(ctx, badClient, "tool-darwin-arm64", "aarch64-darwin", entry.StorePath, entry.StorePath); err == nil {
		t.Fatal("403 must fail closed")
	}
}
