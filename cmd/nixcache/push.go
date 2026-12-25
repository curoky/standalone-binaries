package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"golang.org/x/sync/errgroup"
	"oras.land/oras-go/v2/errdef"
)

const narUploadConcurrency = 8

func pushPaths(ctx context.Context, client *registryClient, system, localCacheURL string, storePaths []string) error {
	if err := validateSystem(system); err != nil {
		return err
	}
	closure, err := closurePaths(ctx, storePaths)
	if err != nil {
		return err
	}
	var (
		missing        []string
		cachedNARInfos map[string]string
	)
	if localCacheURL != "" {
		missing, cachedNARInfos, err = partitionClosureFromHTTP(ctx, http.DefaultClient, localCacheURL, closure)
	} else {
		var snap *cacheSnapshot
		snap, err = client.loadSnapshot(ctx, system)
		if err == nil {
			missing, cachedNARInfos, err = partitionClosure(closure, snap.entries)
		}
	}
	if err != nil {
		return fmt.Errorf("check cached closure: %w", err)
	}
	if len(missing) == 0 {
		log.Printf("all %d closure path(s) for %s are already cached", len(closure), system)
		return nil
	}
	log.Printf("pushing %d missing path(s) (%d of %d already cached) for %s",
		len(missing), len(closure)-len(missing), len(closure), system)

	cacheDir, err := os.MkdirTemp("", "nixcache-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(cacheDir) }()

	// Pre-populate already-cached closure narinfo files so `nix copy --no-recursive`
	// sees all transitive references in the destination file cache without
	// re-exporting or duplicating already-cached NAR payloads.
	for hash, raw := range cachedNARInfos {
		if err := os.WriteFile(filepath.Join(cacheDir, hash+narInfoSuffix), []byte(raw), 0o644); err != nil {
			return fmt.Errorf("seed cached narinfo %s: %w", hash, err)
		}
	}

	query := url.Values{
		"compression":          {"zstd"},
		"parallel-compression": {"true"},
	}
	if key := os.Getenv("NIX_SIGNING_KEY_FILE"); key != "" {
		query.Set("secret-key", key)
	}
	dest := url.URL{Scheme: "file", Path: cacheDir, RawQuery: query.Encode()}
	args := append([]string{"copy", "--no-recursive", "--to", dest.String()}, missing...)
	cmd := exec.CommandContext(ctx, "nix", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("nix copy: %w", err)
	}
	missingHashes := make(map[string]struct{}, len(missing))
	for _, p := range missing {
		hash, err := storeHash(p)
		if err != nil {
			return err
		}
		missingHashes[hash] = struct{}{}
	}
	entries, err := readLocalCache(cacheDir, missingHashes)
	if err != nil {
		return err
	}
	_, err = client.pushDelta(ctx, system, entries)
	return err
}

func closurePaths(ctx context.Context, storePaths []string) ([]string, error) {
	output, err := exec.CommandContext(ctx, "nix", append([]string{"path-info", "-r"}, storePaths...)...).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("nix path-info -r: %s: %w", strings.TrimSpace(string(exitErr.Stderr)), err)
		}
		return nil, fmt.Errorf("nix path-info -r: %w", err)
	}
	seen := make(map[string]struct{})
	var paths []string
	for line := range strings.Lines(string(output)) {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("nix path-info -r returned no store paths")
	}
	return paths, nil
}

func partitionClosure(closure []string, existing map[string]cacheEntry) ([]string, map[string]string, error) {
	var missing []string
	cached := make(map[string]string)
	for _, p := range closure {
		hash, err := storeHash(p)
		if err != nil {
			return nil, nil, err
		}
		if entry, ok := existing[hash]; ok && entry.StorePath == p {
			cached[hash] = entry.NARInfo
			continue
		}
		missing = append(missing, p)
	}
	return missing, cached, nil
}

func partitionClosureFromHTTP(ctx context.Context, httpClient *http.Client, baseURL string, closure []string) ([]string, map[string]string, error) {
	endpoint, err := url.Parse(baseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("parse cache URL: %w", err)
	}
	var missing []string
	cached := make(map[string]string)
	const maxNarInfoSize = 1 << 20
	for _, p := range closure {
		hash, err := storeHash(p)
		if err != nil {
			return nil, nil, err
		}
		u := *endpoint
		u.Path = path.Join(u.Path, hash+narInfoSuffix)
		u.RawQuery = ""
		u.Fragment = ""
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, nil, err
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			return nil, nil, fmt.Errorf("query local cache for %s: %w", p, err)
		}
		switch resp.StatusCode {
		case http.StatusOK:
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxNarInfoSize+1))
			_ = resp.Body.Close()
			if readErr != nil {
				return nil, nil, fmt.Errorf("read local narinfo for %s: %w", p, readErr)
			}
			if len(body) > maxNarInfoSize {
				return nil, nil, fmt.Errorf("local narinfo for %s exceeds size limit", p)
			}
			raw := string(body)
			info, parseErr := parseNarInfo(raw)
			if parseErr != nil {
				return nil, nil, fmt.Errorf("parse local narinfo for %s: %w", p, parseErr)
			}
			if checkErr := info.Check(); checkErr != nil {
				return nil, nil, fmt.Errorf("validate local narinfo for %s: %w", p, checkErr)
			}
			if info.StorePath != p {
				return nil, nil, fmt.Errorf("local cache returned StorePath %q for %q", info.StorePath, p)
			}
			cached[hash] = raw
		case http.StatusNotFound:
			_ = resp.Body.Close()
			missing = append(missing, p)
		default:
			_ = resp.Body.Close()
			return nil, nil, fmt.Errorf("query local cache for %s: unexpected status %s", p, resp.Status)
		}
	}
	return missing, cached, nil
}

func readLocalCache(cacheDir string, onlyHashes map[string]struct{}) (map[string]cacheEntry, error) {
	files, err := filepath.Glob(filepath.Join(cacheDir, "*"+narInfoSuffix))
	if err != nil {
		return nil, err
	}
	entries := make(map[string]cacheEntry, len(files))
	for _, file := range files {
		if onlyHashes != nil {
			fileHash := strings.TrimSuffix(filepath.Base(file), narInfoSuffix)
			if _, wanted := onlyHashes[fileHash]; !wanted {
				continue
			}
		}
		body, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		raw := string(body)
		info, err := parseNarInfo(raw)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", filepath.Base(file), err)
		}
		if err := info.Check(); err != nil {
			return nil, fmt.Errorf("check %s: %w", filepath.Base(file), err)
		}
		if path.Clean(info.URL) != info.URL || !strings.HasPrefix(info.URL, "nar/") {
			return nil, fmt.Errorf("invalid NAR URL %q", info.URL)
		}
		if info.FileHash == nil || info.FileHash.Algo().String() != digest.SHA256.String() || info.FileSize == 0 {
			return nil, fmt.Errorf("invalid NAR metadata for %q", info.URL)
		}
		hash, err := storeHash(info.StorePath)
		if err != nil {
			return nil, err
		}
		entries[hash] = cacheEntry{
			StorePath: info.StorePath,
			NARURL:    info.URL,
			NARDigest: digest.NewDigestFromEncoded(digest.SHA256, digest.SHA256.Encode(info.FileHash.Digest())).String(),
			NARSize:   int64(info.FileSize),
			NARInfo:   raw,
			NARPath:   filepath.Join(cacheDir, filepath.FromSlash(info.URL)),
		}
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("nix copy produced no narinfo files")
	}
	if onlyHashes != nil && len(entries) != len(onlyHashes) {
		return nil, fmt.Errorf("nix copy exported %d of %d expected path(s)", len(entries), len(onlyHashes))
	}
	return entries, nil
}

func (client *registryClient) pushDelta(ctx context.Context, system string, entries map[string]cacheEntry) (catalogRef, error) {
	hashes := slices.Sorted(maps.Keys(entries))
	uploaded := make([]bool, len(hashes))
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(narUploadConcurrency)
	for i, hash := range hashes {
		entry := entries[hash]
		desc := ocispec.Descriptor{
			MediaType: narMediaType,
			Digest:    digest.Digest(entry.NARDigest),
			Size:      entry.NARSize,
		}
		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}
			pushed, err := client.pushFile(groupCtx, desc, entry.NARPath)
			if err != nil {
				return fmt.Errorf("push NAR for %s: %w", hash, err)
			}
			uploaded[i] = pushed
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return catalogRef{}, err
	}
	var uploadedCount int
	for _, pushed := range uploaded {
		if pushed {
			uploadedCount++
		}
	}
	log.Printf("pushed %d NAR blob(s), skipped %d already present", uploadedCount, len(uploaded)-uploadedCount)

	now := time.Now().UTC()
	tag := fmt.Sprintf("%s%s-%s", deltaPrefix(system), now.Format("20060102T150405.000000000Z"), rand.Text())
	ref, err := client.publishCatalog(ctx, tag, catalog{
		System:    system,
		CreatedAt: now,
		Entries:   entries,
	})
	if err != nil {
		return catalogRef{}, fmt.Errorf("publish delta %s: %w", tag, err)
	}
	log.Printf("published delta %s (%d entries)", tag, len(entries))
	return ref, nil
}

func (client *registryClient) pushFile(ctx context.Context, desc ocispec.Descriptor, filePath string) (bool, error) {
	exists, err := client.repo.Blobs().Exists(ctx, desc)
	if err != nil || exists {
		return false, err
	}
	file, err := os.Open(filePath)
	if err != nil {
		return false, err
	}
	defer func() { _ = file.Close() }()
	if err := client.repo.Blobs().Push(ctx, desc, file); err != nil {
		if errors.Is(err, errdef.ErrAlreadyExists) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
