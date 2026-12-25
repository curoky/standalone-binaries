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
	"sync"
	"testing"
	"time"

	"oras.land/oras-go/v2/content"
)

type fakeVersionStore struct {
	mu       sync.Mutex
	versions []packageVersion
	deleted  []int64
	err      error
}

func (f *fakeVersionStore) allVersions(context.Context) ([]packageVersion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.versions), nil
}

func (f *fakeVersionStore) deleteVersion(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.deleted = append(f.deleted, id)
	return nil
}

func testRoots() gcRoots {
	roots := make(gcRoots)
	for _, sys := range cacheSystems {
		roots[sys] = []string{"/nix/store/" + strings.Repeat("a", 32) + "-root"}
	}
	return roots
}

func TestLoadRootsValidation(t *testing.T) {
	valid, _ := json.Marshal(testRoots())
	for name, body := range map[string]string{
		"empty":          "{}",
		"missing system": `{"x86_64-linux":["/nix/store/` + strings.Repeat("a", 32) + `-a"]}`,
		"invalid path":   strings.Replace(string(valid), "/nix/store/", "/tmp/", 1),
		"trailing json":  string(valid) + " {}",
	} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "roots.json")
			_ = os.WriteFile(p, []byte(body), 0o600)
			if _, err := loadRoots(p); err == nil {
				t.Fatalf("accepted invalid roots %s", name)
			}
		})
	}
	p := filepath.Join(t.TempDir(), "roots.json")
	_ = os.WriteFile(p, valid, 0o600)
	if _, err := loadRoots(p); err != nil {
		t.Fatal(err)
	}
}

func TestCompactParentsBeforeChildren(t *testing.T) {
	prev := maxLayersPerChunk
	maxLayersPerChunk = 1
	t.Cleanup(func() { maxLayersPerChunk = prev })

	client := testRegistryClient(t)
	h1, h2, h3 := strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)
	d1, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{
		h1: testCacheEntry(t, h1, "one", []byte("body-1")),
		h2: testCacheEntry(t, h2, "two", []byte("body-2")),
	})
	if err != nil {
		t.Fatal(err)
	}

	store1 := &fakeVersionStore{versions: []packageVersion{{ID: 1, Digest: d1.Digest.String(), Tags: []string{d1.Tag}}}}
	for i, c := range d1.ChildDigests {
		store1.versions = append(store1.versions, packageVersion{ID: int64(10 + i), Digest: c.String()})
	}
	if err := compactCache(context.Background(), client, store1, []string{"x86_64-linux"}); err != nil {
		t.Fatal(err)
	}
	if len(store1.deleted) == 0 || store1.deleted[0] != 1 {
		t.Fatalf("deleted order=%v want parent 1 first", store1.deleted)
	}

	base1, err := client.getCatalog(context.Background(), baseTag("x86_64-linux"), "x86_64-linux")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{
		h3: testCacheEntry(t, h3, "three", []byte("body-3")),
	})
	if err != nil {
		t.Fatal(err)
	}
	store2 := &fakeVersionStore{versions: []packageVersion{
		{ID: 1, Digest: base1.Digest.String()},
		{ID: 2, Digest: d2.Digest.String(), Tags: []string{d2.Tag}},
	}}
	for i, c := range base1.ChildDigests {
		store2.versions = append(store2.versions, packageVersion{ID: int64(20 + i), Digest: c.String()})
	}
	if err := compactCache(context.Background(), client, store2, []string{"x86_64-linux"}); err != nil {
		t.Fatal(err)
	}
	seenChild := false
	for _, id := range store2.deleted {
		if id >= 20 {
			seenChild = true
		} else if seenChild {
			t.Fatalf("parent %d deleted after child in %v", id, store2.deleted)
		}
	}
	base2, err := client.getCatalog(context.Background(), baseTag("x86_64-linux"), "x86_64-linux")
	if err != nil || len(base2.Entries) != 3 {
		t.Fatalf("base2 entries=%d err=%v", len(base2.Entries), err)
	}
}

func TestCompactPreservesCrossPlatformSharedChunk(t *testing.T) {
	prev := maxLayersPerChunk
	maxLayersPerChunk = 1
	t.Cleanup(func() { maxLayersPerChunk = prev })

	client := testRegistryClient(t)
	sharedH := strings.Repeat("a", 32)
	otherH := strings.Repeat("b", 32)
	extraH := strings.Repeat("c", 32)
	shared := testCacheEntry(t, sharedH, "src", []byte("identical-source-tarball"))
	other := testCacheEntry(t, otherH, "pkg", []byte("linux-only"))
	extra := testCacheEntry(t, extraH, "pkg2", []byte("linux-new"))
	darwinOnly := testCacheEntry(t, strings.Repeat("d", 32), "darwin", []byte("darwin-only"))

	// Both x86_64-linux and aarch64-darwin bases pin the identical single-NAR chunk for sharedH.
	if _, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{sharedH: shared, otherH: other}); err != nil {
		t.Fatal(err)
	}
	if err := compactCache(context.Background(), client, &fakeVersionStore{}, []string{"x86_64-linux"}); err != nil {
		t.Fatal(err)
	}
	// Leave aarch64-darwin as an uncompacted active delta sharing the chunk for sharedH.
	darwinDelta, err := client.pushDelta(context.Background(), "aarch64-darwin", map[string]cacheEntry{sharedH: shared, strings.Repeat("d", 32): darwinOnly})
	if err != nil {
		t.Fatal(err)
	}
	linuxBase, err := client.getCatalog(context.Background(), baseTag("x86_64-linux"), "x86_64-linux")
	if err != nil {
		t.Fatal(err)
	}
	// Find the chunk digest shared between linuxBase and darwinDelta.
	var sharedChunk string
	for _, d := range linuxBase.ChildDigests {
		if slices.Contains(darwinDelta.ChildDigests, d) {
			sharedChunk = d.String()
			break
		}
	}
	if sharedChunk == "" {
		t.Fatal("expected a shared NAR chunk manifest between linux base and darwin delta")
	}

	// Compact ONLY x86_64-linux with a new entry replacing sharedH so x86_64-linux no longer uses sharedChunk.
	replacement := testCacheEntry(t, sharedH, "src", []byte("linux-updated-source"))
	d3, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{sharedH: replacement, extraH: extra})
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeVersionStore{versions: []packageVersion{
		{ID: 1, Digest: linuxBase.Digest.String()},
		{ID: 2, Digest: d3.Digest.String(), Tags: []string{d3.Tag}},
		{ID: 99, Digest: sharedChunk},
	}}
	if err := compactCache(context.Background(), client, store, []string{"x86_64-linux"}); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(store.deleted, 99) {
		t.Fatalf("compact deleted chunk %s still referenced by aarch64-darwin: deleted=%v", sharedChunk, store.deleted)
	}
}

func TestPruneMissingSinceGracePeriodAndReset(t *testing.T) {
	client := testRegistryClient(t)
	rootH, depH, recentH, graceDepH, staleH := strings.Repeat("a", 32), strings.Repeat("d", 32), strings.Repeat("g", 32), strings.Repeat("h", 32), strings.Repeat("f", 32)
	root := testCacheEntry(t, rootH, "root", []byte("root"))
	dep := testCacheEntry(t, depH, "dep", []byte("dep"))
	root.NARInfo = strings.Replace(root.NARInfo, "References: \n", "References: "+strings.TrimPrefix(dep.StorePath, "/nix/store/")+"\n", 1)
	root.NARInfo += "Provenance: opaque: value\n"
	// Newly unreachable parent references an expired dependency (graceDepH);
	// grace closure protection must keep graceDepH alive while recentH is in grace.
	newlyMissing := testCacheEntry(t, recentH, "recent", []byte("recent"))
	graceDep := testCacheEntry(t, graceDepH, "grace-dep", []byte("grace-dep"))
	graceDep.MissingSince = time.Now().UTC().Add(-10 * 24 * time.Hour)
	newlyMissing.NARInfo = strings.Replace(newlyMissing.NARInfo, "References: \n", "References: "+strings.TrimPrefix(graceDep.StorePath, "/nix/store/")+"\n", 1)
	// Already expired unreachable entry has MissingSince > 7d ago; must be dropped.
	expired := testCacheEntry(t, staleH, "stale", []byte("stale"))
	expired.MissingSince = time.Now().UTC().Add(-10 * 24 * time.Hour)
	// Reachable entry carrying an old MissingSince must have it cleared on prune.
	root.MissingSince = time.Now().UTC().Add(-5 * 24 * time.Hour)

	// Missing transitive reference fails closed.
	if _, err := reachableHashes("x86_64-linux", map[string]cacheEntry{rootH: root}, testRoots()["x86_64-linux"]); err == nil {
		t.Fatal("incomplete closure must fail")
	}

	delta, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{
		rootH: root, depH: dep, recentH: newlyMissing, graceDepH: graceDep, staleH: expired,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Dry-run performs no writes or deletions.
	noTouch := &fakeVersionStore{err: errors.New("dry-run touched GHCR")}
	if err := pruneCache(context.Background(), client, noTouch, testRoots(), 7, true); err != nil {
		t.Fatal(err)
	}

	store := &fakeVersionStore{versions: []packageVersion{
		{ID: 1, Digest: delta.Digest.String(), Tags: []string{delta.Tag}},
		{ID: 2, Digest: "sha256:" + strings.Repeat("9", 64), Tags: []string{"v1-legacy"}},
		{ID: 3, Digest: "sha256:" + strings.Repeat("8", 64)},
	}}
	if err := pruneCache(context.Background(), client, store, testRoots(), 7, false); err != nil {
		t.Fatal(err)
	}
	base, err := client.getCatalog(context.Background(), baseTag("x86_64-linux"), "x86_64-linux")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := base.Entries[rootH]; !ok || !got.MissingSince.IsZero() {
		t.Fatalf("reachable root should clear MissingSince: %+v", got)
	}
	if _, ok := base.Entries[depH]; !ok {
		t.Fatal("reachable dependency was pruned")
	}
	if got, ok := base.Entries[recentH]; !ok || got.MissingSince.IsZero() {
		t.Fatalf("newly unreachable entry should be marked and kept during grace: %+v", got)
	}
	if _, ok := base.Entries[graceDepH]; !ok {
		t.Fatal("dependency of within-grace entry was dropped, breaking restorability")
	}
	if _, ok := base.Entries[staleH]; ok {
		t.Fatal("expired unreachable entry was not pruned")
	}
	if len(store.deleted) != 3 || store.deleted[2] != 3 {
		t.Fatalf("deleted=%v want tagged (1,2) before untagged (3)", store.deleted)
	}

	// Re-running prune on an already-compacted base with no deltas or state changes
	// must reuse the existing base without rewriting or deleting it.
	cleanClient := testRegistryClient(t)
	for _, body := range [][]byte{[]byte("root"), []byte("dep"), []byte("recent"), []byte("grace-dep")} {
		if err := cleanClient.pushBlobIfAbsent(context.Background(), content.NewDescriptorFromBytes(narMediaType, body), body); err != nil {
			t.Fatal(err)
		}
	}
	cleanCatalog := base.catalog
	cleanCatalog.Absorbed = nil
	cleanBase, err := cleanClient.publishCatalog(context.Background(), baseTag("x86_64-linux"), cleanCatalog)
	if err != nil {
		t.Fatal(err)
	}
	store2 := &fakeVersionStore{versions: []packageVersion{{ID: 10, Digest: cleanBase.Digest.String(), Tags: []string{baseTag("x86_64-linux")}}}}
	if err := pruneCache(context.Background(), cleanClient, store2, testRoots(), 7, false); err != nil {
		t.Fatal(err)
	}
	baseAfter, err := cleanClient.getCatalog(context.Background(), baseTag("x86_64-linux"), "x86_64-linux")
	if err != nil || baseAfter.Digest != cleanBase.Digest || len(store2.deleted) != 0 {
		t.Fatalf("unchanged prune rewrote base: before=%s after=%s deleted=%v err=%v", cleanBase.Digest, baseAfter.Digest, store2.deleted, err)
	}

	// retainDays=0 drops unreachable entries immediately.
	store3 := &fakeVersionStore{versions: []packageVersion{{ID: 10, Digest: cleanBase.Digest.String()}}}
	if err := pruneCache(context.Background(), cleanClient, store3, testRoots(), 0, false); err != nil {
		t.Fatal(err)
	}
	baseZero, err := cleanClient.getCatalog(context.Background(), baseTag("x86_64-linux"), "x86_64-linux")
	if err != nil || baseZero.Entries[recentH].StorePath != "" || len(baseZero.Entries) != 2 {
		t.Fatalf("retainDays=0 entries=%v err=%v", baseZero.Entries, err)
	}

	// Size deduplicates shared NAR blobs across platforms.
	shared := testCacheEntry(t, strings.Repeat("b", 32), "shared", []byte("shared-payload"))
	if _, err := client.pushDelta(context.Background(), "aarch64-linux", map[string]cacheEntry{strings.Repeat("b", 32): shared}); err != nil {
		t.Fatal(err)
	}
	size, err := cacheSize(context.Background(), client)
	if err != nil || size <= int64(len("shared-payload")) {
		t.Fatalf("size=%d err=%v", size, err)
	}
}

func TestDeleteVersionsCancelsOnFirstError(t *testing.T) {
	started := make(chan int64, deleteConcurrency)
	canceled := make(chan struct{}, deleteConcurrency-1)
	fail := make(chan struct{})
	store := &cancelingStore{started: started, canceled: canceled, fail: fail}

	versions := make([]packageVersion, deleteConcurrency+2)
	for i := range versions {
		versions[i] = packageVersion{ID: int64(i + 1), Digest: fmt.Sprintf("sha256:%064x", i+1)}
	}
	done := make(chan error, 1)
	go func() {
		_, err := deleteVersions(context.Background(), store, versions)
		done <- err
	}()
	for range deleteConcurrency {
		<-started
	}
	close(fail)
	if err := <-done; err == nil {
		t.Fatal("expected delete error")
	}
	for range deleteConcurrency - 1 {
		<-canceled
	}
}

type cancelingStore struct {
	started  chan int64
	canceled chan struct{}
	fail     chan struct{}
}

func (c *cancelingStore) allVersions(context.Context) ([]packageVersion, error) { return nil, nil }
func (c *cancelingStore) deleteVersion(ctx context.Context, id int64) error {
	c.started <- id
	if id == 1 {
		<-c.fail
		return errors.New("delete failed")
	}
	<-ctx.Done()
	c.canceled <- struct{}{}
	return ctx.Err()
}
