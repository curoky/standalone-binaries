package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/nix-community/go-nix/pkg/nixhash"
	"github.com/opencontainers/go-digest"
	"oras.land/oras-go/v2/content"
)

func testRegistryClient(t *testing.T) *registryClient {
	t.Helper()
	server := httptest.NewServer(registry.New())
	t.Cleanup(server.Close)
	client, err := newRegistryClient(server.Listener.Addr().String()+"/cache", true)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func testCacheEntry(t *testing.T, hash, name string, body []byte) cacheEntry {
	t.Helper()
	sum := sha256.Sum256(body)
	fileHash := nixhash.MustNewHash(nixhash.SHA256, sum[:]).Format(nixhash.NixBase32, true)
	narURL := "nar/" + digest.FromBytes(body).Encoded() + ".nar.zst"
	narPath := filepath.Join(t.TempDir(), filepath.FromSlash(narURL))
	if err := os.MkdirAll(filepath.Dir(narPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(narPath, body, 0o644); err != nil {
		t.Fatal(err)
	}
	storePath := "/nix/store/" + hash + "-" + name
	narInfo := "StorePath: " + storePath + "\n" +
		"URL: " + narURL + "\n" +
		"Compression: zstd\n" +
		"FileHash: " + fileHash + "\n" +
		"FileSize: " + strconv.FormatInt(int64(len(body)), 10) + "\n" +
		"NarHash: " + fileHash + "\n" +
		"NarSize: " + strconv.FormatInt(int64(len(body)), 10) + "\n" +
		"References: \n"
	return cacheEntry{
		StorePath: storePath,
		NARURL:    narURL,
		NARDigest: digest.FromBytes(body).String(),
		NARSize:   int64(len(body)),
		NARInfo:   narInfo,
		NARPath:   narPath,
	}
}

func TestCatalogChunkedRoundTripAndMerge(t *testing.T) {
	prev := maxLayersPerChunk
	maxLayersPerChunk = 2
	t.Cleanup(func() { maxLayersPerChunk = prev })

	client := testRegistryClient(t)
	entries := make(map[string]cacheEntry)
	for i := range 5 {
		hash := fmt.Sprintf("%032x", i+1)
		body := fmt.Appendf(nil, "nar-%d", i)
		entry := testCacheEntry(t, hash, fmt.Sprintf("pkg-%d", i), body)
		entry.NARInfo += "Provenance: opaque: value\n"
		if err := client.pushBlobIfAbsent(context.Background(), content.NewDescriptorFromBytes(narMediaType, body), body); err != nil {
			t.Fatal(err)
		}
		entries[hash] = entry
	}

	published, err := client.publishCatalog(context.Background(), baseTag("x86_64-linux"), catalog{
		System:    "x86_64-linux",
		CreatedAt: time.Now().UTC(),
		Entries:   entries,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 1 catalog manifest + ceil(5/2) = 3 chunk manifests.
	if len(published.ChildDigests) != 4 {
		t.Fatalf("ChildDigests=%d want 4", len(published.ChildDigests))
	}

	// Push a delta overriding pkg-0 with newer metadata.
	h0 := fmt.Sprintf("%032x", 1)
	updated := testCacheEntry(t, h0, "pkg-0", []byte("nar-0-new"))
	deltaRef, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{h0: updated})
	if err != nil {
		t.Fatal(err)
	}
	// Small delta (<= maxLayersPerChunk) must publish as a single manifest with no children.
	if len(deltaRef.ChildDigests) != 0 {
		t.Fatalf("small delta ChildDigests=%d want 0", len(deltaRef.ChildDigests))
	}

	snap, err := client.loadSnapshot(context.Background(), "x86_64-linux")
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.entries) != 5 {
		t.Fatalf("entries=%d want 5", len(snap.entries))
	}
	if snap.entries[h0].NARDigest != updated.NARDigest {
		t.Fatalf("delta did not override base entry")
	}
	// Both old base NAR URL and new delta NAR URL must remain addressable.
	if _, ok := snap.nars[entries[h0].NARURL]; !ok {
		t.Fatal("base NAR URL lost after delta override")
	}
	if _, ok := snap.nars[updated.NARURL]; !ok {
		t.Fatal("delta NAR URL missing")
	}
}

func TestCatalogValidationFailClosed(t *testing.T) {
	hash := strings.Repeat("a", 32)
	valid := testCacheEntry(t, hash, "root", []byte("nar"))
	now := time.Now().UTC()

	cases := []struct {
		name string
		cat  catalog
		sys  string
	}{
		{"wrong system", catalog{System: "aarch64-linux", CreatedAt: now, Entries: map[string]cacheEntry{}}, "x86_64-linux"},
		{"missing createdAt", catalog{System: "x86_64-linux", Entries: map[string]cacheEntry{}}, "x86_64-linux"},
		{"nil entries", catalog{System: "x86_64-linux", CreatedAt: now}, "x86_64-linux"},
		{"hash key mismatch", catalog{System: "x86_64-linux", CreatedAt: now, Entries: map[string]cacheEntry{strings.Repeat("b", 32): valid}}, "x86_64-linux"},
		{"unknown narinfo key", func() catalog {
			e := valid
			e.NARInfo += "Unknown: value\n"
			return catalog{System: "x86_64-linux", CreatedAt: now, Entries: map[string]cacheEntry{hash: e}}
		}(), "x86_64-linux"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateCatalog(tc.cat, tc.sys, nil); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
	// Single-manifest pinning check must reject entries absent from manifest layers.
	if err := validateCatalog(catalog{System: "x86_64-linux", CreatedAt: now, Entries: map[string]cacheEntry{hash: valid}}, "x86_64-linux", map[digest.Digest]int64{}); err == nil {
		t.Fatal("expected unpinned NAR error")
	}
}

func TestFetchBlobAndManifestVerifiesBody(t *testing.T) {
	body := []byte(`{"schemaVersion":2}`)
	desc := content.NewDescriptorFromBytes(catalogMediaType, body)
	for _, tc := range []struct {
		name  string
		body  []byte
		size  int64
		valid bool
	}{
		{"valid", body, int64(len(body)), true},
		{"tampered digest", []byte(`{"schemaVersion":3}`), int64(len(body)), false},
		{"truncated", body[:len(body)-1], int64(len(body)), false},
		{"oversized", body, maxMetadataSize + 1, false},
		{"negative", body, -1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.size < 0 || tc.size > maxMetadataSize {
					t.Error("invalid descriptor size triggered a network request")
				}
				_, _ = w.Write(tc.body)
			}))
			defer server.Close()
			client, err := newRegistryClient(server.Listener.Addr().String()+"/cache", true)
			if err != nil {
				t.Fatal(err)
			}
			d := desc
			d.Size = tc.size
			got, err := client.fetchBlob(context.Background(), d)
			if (err == nil) != tc.valid || (tc.valid && !bytes.Equal(got, body)) {
				t.Fatalf("valid=%t got=%q err=%v", tc.valid, got, err)
			}
		})
	}
}

func TestMissingRepositoryIsEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/cache/tags/list" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"code":"NAME_UNKNOWN","message":"unknown"}]}`))
	}))
	defer server.Close()

	client, err := newRegistryClient(server.Listener.Addr().String()+"/cache", true)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := client.loadSnapshot(context.Background(), "x86_64-linux")
	if err != nil || len(snap.entries) != 0 {
		t.Fatalf("snap=%+v err=%v", snap, err)
	}
}

func TestRegistryRetryPolicyAndClientRateLimit(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"7"}},
	}
	if wait, err := registryRetryPolicy.Retry(0, resp, nil); err != nil || wait != 7*time.Second {
		t.Fatalf("wait=%s err=%v want 7s", wait, err)
	}
	capped := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"Retry-After": []string{"60"}},
	}
	if wait, err := registryRetryPolicy.Retry(7, capped, nil); err != nil || wait != 10*time.Second {
		t.Fatalf("wait=%s err=%v want 10s", wait, err)
	}
	if wait, err := registryRetryPolicy.Retry(8, resp, nil); err != nil || wait >= 0 {
		t.Fatalf("exhausted wait=%s err=%v want <0", wait, err)
	}

	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"cache","tags":["base-x86_64-linux"]}`))
	}))
	defer server.Close()
	client, err := newRegistryClient(server.Listener.Addr().String()+"/cache", true)
	if err != nil {
		t.Fatal(err)
	}
	tags, err := client.repositoryTags(context.Background())
	if err != nil || attempts.Load() != 2 || !slices.Equal(tags, []string{"base-x86_64-linux"}) {
		t.Fatalf("attempts=%d tags=%v err=%v", attempts.Load(), tags, err)
	}
}

func TestRegistryRequestTimeoutRetry(t *testing.T) {
	attempts := 0
	got, err := registryRequest(context.Background(), "op", func(context.Context) (string, error) {
		attempts++
		if attempts < registryTimeoutAttempts {
			return "", context.DeadlineExceeded
		}
		return "ok", nil
	})
	if err != nil || got != "ok" || attempts != registryTimeoutAttempts {
		t.Fatalf("got=%q attempts=%d err=%v", got, attempts, err)
	}

	sentinel := errors.New("fatal")
	attempts = 0
	if _, err := registryRequest(context.Background(), "op", func(context.Context) (string, error) {
		attempts++
		return "", sentinel
	}); !errors.Is(err, sentinel) || attempts != 1 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}

func TestBlobReaderUsesCallerContext(t *testing.T) {
	started, canceled := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/blobs/") {
			http.NotFound(w, r)
			return
		}
		close(started)
		<-r.Context().Done()
		close(canceled)
	}))
	defer server.Close()
	client, err := newRegistryClient(server.Listener.Addr().String()+"/cache", true)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := client.blobReader(ctx, digest.FromBytes([]byte("nar")).String())
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
	<-canceled
}

func TestServeHTTPAndListen(t *testing.T) {
	client := testRegistryClient(t)
	hash := strings.Repeat("a", 32)
	entry := testCacheEntry(t, hash, "root", []byte("compressed nar"))
	if _, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{hash: entry}); err != nil {
		t.Fatal(err)
	}
	handler := &cacheServer{client: client}

	// Readiness returns 503 before snapshot is loaded.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nix-cache-info", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("before load status=%d want 503", rec.Code)
	}

	snap, err := client.loadSnapshot(context.Background(), "x86_64-linux")
	if err != nil {
		t.Fatal(err)
	}
	handler.snapshot.Store(snap)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	check := func(method, reqPath, wantType, wantBody string, wantStatus int) {
		t.Helper()
		req, _ := http.NewRequest(method, server.URL+reqPath, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != wantStatus || (wantType != "" && resp.Header.Get("Content-Type") != wantType) || string(body) != wantBody {
			t.Fatalf("%s %s: status=%d type=%q body=%q", method, reqPath, resp.StatusCode, resp.Header.Get("Content-Type"), body)
		}
	}
	check(http.MethodGet, "/nix-cache-info", "text/x-nix-cache-info", nixCacheInfo, 200)
	check(http.MethodGet, "/"+hash+".narinfo", "text/x-nix-narinfo", entry.NARInfo, 200)
	check(http.MethodGet, "/"+entry.NARURL, "application/x-nix-nar", "compressed nar", 200)
	check(http.MethodHead, "/"+entry.NARURL, "application/x-nix-nar", "", 200)
	check(http.MethodGet, "/missing.narinfo", "", "404 page not found\n", 404)
	check(http.MethodPost, "/nix-cache-info", "", "method not allowed\n", 405)

	// Missing blob in registry returns 502 before committing NAR headers.
	badHandler := &cacheServer{client: client}
	badHandler.snapshot.Store(&cacheSnapshot{nars: map[string]narBlob{
		"nar/missing.nar.zst": {Digest: "sha256:" + strings.Repeat("0", 64), Size: 42},
	}})
	rec = httptest.NewRecorder()
	badHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nar/missing.nar.zst", nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("missing blob status=%d want 502", rec.Code)
	}

	for _, host := range []string{"127.0.0.1", "::1"} {
		ln, err := (serveConfig{host: host, port: 0}).listen()
		if err != nil {
			t.Fatal(err)
		}
		addr := ln.Addr().(*net.TCPAddr)
		_ = ln.Close()
		if !addr.IP.Equal(net.ParseIP(host)) || addr.Port == 0 {
			t.Fatalf("unexpected listen addr %v", addr)
		}
	}
}

func TestLoadSnapshotRetriesOnConcurrentCompactionAndSkipsAbsorbedDelta(t *testing.T) {
	backend := registry.New()
	var (
		mu          sync.Mutex
		failOnceTag string
		tagsSeq     [][]string
		listIdx     int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if r.Method == http.MethodGet && r.URL.Path == "/v2/cache/tags/list" && len(tagsSeq) > 0 {
			idx := min(listIdx, len(tagsSeq)-1)
			tags := tagsSeq[idx]
			listIdx++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "cache", "tags": tags})
			return
		}
		if r.Method == http.MethodGet && failOnceTag != "" && r.URL.Path == "/v2/cache/manifests/"+failOnceTag {
			failOnceTag = ""
			mu.Unlock()
			http.NotFound(w, r)
			return
		}
		mu.Unlock()
		backend.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	client, err := newRegistryClient(server.Listener.Addr().String()+"/cache", true)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	h1, h2 := strings.Repeat("a", 32), strings.Repeat("b", 32)
	e1Old := testCacheEntry(t, h1, "one", []byte("old-one"))
	e1New := testCacheEntry(t, h1, "one", []byte("new-one"))
	e2 := testCacheEntry(t, h2, "two", []byte("two"))

	dOld, err := client.pushDelta(ctx, "x86_64-linux", map[string]cacheEntry{h1: e1Old})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := client.pushDelta(ctx, "x86_64-linux", map[string]cacheEntry{h2: e2})
	if err != nil {
		t.Fatal(err)
	}
	// Publish compacted base with e1New + e2, marking dOld and d2 as absorbed.
	for _, body := range [][]byte{[]byte("new-one"), []byte("two")} {
		_ = client.pushBlobIfAbsent(ctx, content.NewDescriptorFromBytes(narMediaType, body), body)
	}
	if _, err := client.publishCatalog(ctx, baseTag("x86_64-linux"), catalog{
		System:    "x86_64-linux",
		CreatedAt: time.Now().UTC(),
		Absorbed:  []string{dOld.Tag, d2.Tag},
		Entries:   map[string]cacheEntry{h1: e1New, h2: e2},
	}); err != nil {
		t.Fatal(err)
	}

	// Simulate generation swap: first listing sees only d2 (which 404s during load),
	// second listing sees compacted base + stale undeleted dOld.
	mu.Lock()
	failOnceTag = d2.Tag
	tagsSeq = [][]string{
		{d2.Tag},
		{baseTag("x86_64-linux"), dOld.Tag},
	}
	mu.Unlock()

	snap, err := client.loadSnapshot(ctx, "x86_64-linux")
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.entries) != 2 {
		t.Fatalf("entries=%d want 2", len(snap.entries))
	}
	if snap.entries[h1].NARDigest != e1New.NARDigest {
		t.Fatalf("stale absorbed delta overwrote newer base entry")
	}
}

func TestChunkedCatalogFailsClosedOnMissingChunk(t *testing.T) {
	prev := maxLayersPerChunk
	maxLayersPerChunk = 1
	t.Cleanup(func() { maxLayersPerChunk = prev })

	backend := registry.New()
	var missingDigest atomic.Value
	missingDigest.Store("")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if md := missingDigest.Load().(string); md != "" && r.Method == http.MethodGet && r.URL.Path == "/v2/cache/manifests/"+md {
			http.NotFound(w, r)
			return
		}
		backend.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	client, err := newRegistryClient(server.Listener.Addr().String()+"/cache", true)
	if err != nil {
		t.Fatal(err)
	}
	h1, h2 := strings.Repeat("a", 32), strings.Repeat("b", 32)
	ref, err := client.pushDelta(context.Background(), "x86_64-linux", map[string]cacheEntry{
		h1: testCacheEntry(t, h1, "one", []byte("one")),
		h2: testCacheEntry(t, h2, "two", []byte("two")),
	})
	if err != nil || len(ref.ChildDigests) != 3 {
		t.Fatalf("ref=%+v err=%v", ref, err)
	}
	// Make chunk manifest unreachable; getCatalog must fail closed.
	missingDigest.Store(ref.ChildDigests[1].String())
	if _, err := client.getCatalog(context.Background(), ref.Tag, "x86_64-linux"); err == nil {
		t.Fatal("expected failure when a chunk manifest is missing")
	}
}

func TestReadLocalCacheAndMissingClosurePaths(t *testing.T) {
	dir := t.TempDir()
	narURL := "nar/root.nar.zst"
	narBody := []byte("compressed nar")
	if err := os.Mkdir(filepath.Join(dir, "nar"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(narURL)), narBody, 0o644); err != nil {
		t.Fatal(err)
	}
	hash := "c2h2f4cw9p8i8zcfy52fd1dd6g0yhnki"
	narInfo := "StorePath: /nix/store/" + hash + "-root\n" +
		"URL: " + narURL + "\n" +
		"Compression: zstd\n" +
		"Provenance: opaque: value\n" +
		"FileHash: sha256:0qczlpkw79b8gfzh97i7gkb0c5mp98mcb78gj0braxm1x9y5qw0m\n" +
		"FileSize: 14\n" +
		"NarHash: sha256:0jvbywkmjaq0rxzvw9yi1rcpv4y57j23m7xhhhjd3isq93qldr6i\n" +
		"NarSize: 14\n" +
		"References: \n"
	if err := os.WriteFile(filepath.Join(dir, hash+narInfoSuffix), []byte(narInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := readLocalCache(dir, map[string]struct{}{hash: {}})
	if err != nil {
		t.Fatal(err)
	}
	if got := entries[hash]; got.NARDigest != digest.FromBytes(narBody).String() {
		t.Fatalf("entry=%#v", got)
	}

	cachedHash := strings.Repeat("a", 32)
	cachedEntry := testCacheEntry(t, cachedHash, "cached", []byte("cached-nar"))
	cached := cachedEntry.StorePath
	missing := "/nix/store/" + strings.Repeat("b", 32) + "-missing"
	renamed := "/nix/store/" + strings.Repeat("c", 32) + "-new"
	gotMissing, gotCached, err := partitionClosure([]string{cached, missing, renamed}, map[string]cacheEntry{
		cachedHash:              cachedEntry,
		strings.Repeat("c", 32): {StorePath: "/nix/store/" + strings.Repeat("c", 32) + "-old"},
	})
	if err != nil || !slices.Equal(gotMissing, []string{missing, renamed}) || gotCached[cachedHash] != cachedEntry.NARInfo {
		t.Fatalf("missing=%v cached=%v err=%v", gotMissing, gotCached, err)
	}

	// Local HTTP diff fetches and validates cached narinfo without touching GHCR.
	handler := &cacheServer{}
	handler.snapshot.Store(&cacheSnapshot{entries: map[string]cacheEntry{
		cachedHash: cachedEntry,
	}})
	srv := httptest.NewServer(handler)
	defer srv.Close()
	gotHTTP, gotHTTPCached, err := partitionClosureFromHTTP(context.Background(), srv.Client(), srv.URL, []string{cached, missing})
	if err != nil || !slices.Equal(gotHTTP, []string{missing}) || gotHTTPCached[cachedHash] != cachedEntry.NARInfo {
		t.Fatalf("http missing=%v cached=%v err=%v", gotHTTP, gotHTTPCached, err)
	}
}

func BenchmarkServeNarInfo(b *testing.B) {
	hash := strings.Repeat("a", 32)
	handler := &cacheServer{}
	handler.snapshot.Store(&cacheSnapshot{entries: map[string]cacheEntry{hash: {NARInfo: strings.Repeat("x", 1024)}}})
	req := httptest.NewRequest(http.MethodGet, "/"+hash+".narinfo", nil)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			handler.ServeHTTP(httptest.NewRecorder(), req)
		}
	})
}

func BenchmarkNARStream(b *testing.B) {
	prevLog := log.Writer()
	log.SetOutput(io.Discard)
	b.Cleanup(func() { log.SetOutput(prevLog) })
	body := bytes.Repeat([]byte("nar"), 1<<18)
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write(body)
	}))
	defer backend.Close()
	client, err := newRegistryClient(backend.Listener.Addr().String()+"/cache", true)
	if err != nil {
		b.Fatal(err)
	}
	handler := &cacheServer{client: client}
	handler.snapshot.Store(&cacheSnapshot{nars: map[string]narBlob{"nar/test": {Digest: digest.FromBytes(body).String(), Size: int64(len(body))}}})
	server := httptest.NewServer(handler)
	defer server.Close()
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for b.Loop() {
		resp, err := http.Get(server.URL + "/nar/test")
		if err != nil {
			b.Fatal(err)
		}
		n, err := io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if err != nil || n != int64(len(body)) || resp.StatusCode != http.StatusOK {
			b.Fatalf("stream: n=%d status=%d err=%v", n, resp.StatusCode, err)
		}
	}
}
