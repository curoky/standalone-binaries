package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"golang.org/x/sync/errgroup"
	"oras.land/oras-go/v2/errdef"
)

const (
	artifactRepository = "ghcr.io/curoky/standalone-binaries"
	publicationSystem  = "dev.curoky.standalone.system"
	publicationOut     = "dev.curoky.standalone.out-path"
	publicationArchive = "dev.curoky.standalone.archive-path"
	archiveMediaType   = "application/vnd.oci.image.layer.v1.tar+gzip"
)

type packageRoots struct {
	Out     string   `json:"out"`
	Archive string   `json:"archive"`
	Sources []string `json:"sources"`
}

type discoveryStatus struct {
	Name       string `json:"name"`
	CacheReady bool   `json:"cacheReady"`
	Published  bool   `json:"published"`
}

type publicationCheck func(context.Context, string, string, string, string) (bool, error)

func probePaths(ctx context.Context, client *registryClient, system string, storePaths []string) ([]string, error) {
	if err := validateSystem(system); err != nil {
		return nil, err
	}
	for _, p := range storePaths {
		if _, err := storeHash(p); err != nil {
			return nil, err
		}
	}
	snap, err := client.loadSnapshot(ctx, system)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, p := range storePaths {
		hash, _ := storeHash(p)
		entry, ok := snap.entries[hash]
		if !ok {
			missing = append(missing, p)
			continue
		}
		if entry.StorePath != p {
			return nil, fmt.Errorf("cache returned StorePath %q for %q", entry.StorePath, p)
		}
	}
	return missing, nil
}

func discoverFromRegistry(ctx context.Context, cacheClient, artifactClient *registryClient, system, suffix, rootsPath string) ([]discoveryStatus, error) {
	if err := validateSystem(system); err != nil {
		return nil, err
	}
	snap, err := cacheClient.loadSnapshot(ctx, system)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(rootsPath)
	if err != nil {
		return nil, err
	}
	var roots map[string]packageRoots
	if err := json.Unmarshal(data, &roots); err != nil {
		return nil, err
	}
	if roots == nil {
		return nil, fmt.Errorf("package roots must be a JSON object")
	}
	return discoverPackages(ctx, snap, roots, system, suffix, func(ctx context.Context, tag, sys, out, archive string) (bool, error) {
		return publicationReady(ctx, artifactClient, tag, sys, out, archive)
	})
}

func discoverPackages(ctx context.Context, snap *cacheSnapshot, roots map[string]packageRoots, system, suffix string, check publicationCheck) ([]discoveryStatus, error) {
	names := slices.Sorted(maps.Keys(roots))
	statuses := make([]discoveryStatus, len(names))
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(loadConcurrency)
	for i, name := range names {
		group.Go(func() error {
			paths := roots[name]
			if paths.Sources == nil {
				return fmt.Errorf("package %s: sources must be a JSON array", name)
			}
			ready := true
			for _, p := range append([]string{paths.Out, paths.Archive}, paths.Sources...) {
				hash, err := storeHash(p)
				if err != nil {
					return fmt.Errorf("package %s: invalid root %q: %w", name, p, err)
				}
				entry, ok := snap.entries[hash]
				if ok && entry.StorePath != p {
					return fmt.Errorf("package %s: cache store path %q does not match %q", name, entry.StorePath, p)
				}
				ready = ready && ok
			}
			published, err := check(ctx, name+"-"+suffix, system, paths.Out, paths.Archive)
			if err != nil {
				return fmt.Errorf("package %s: %w", name, err)
			}
			statuses[i] = discoveryStatus{Name: name, CacheReady: ready, Published: published}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return statuses, nil
}

func publicationReady(ctx context.Context, client *registryClient, tag, system, out, archive string) (bool, error) {
	if _, err := storeHash(out); err != nil {
		return false, err
	}
	if _, err := storeHash(archive); err != nil {
		return false, err
	}
	return registryRequest(ctx, "check publication "+tag, func(ctx context.Context) (bool, error) {
		_, manifest, err := client.fetchManifest(ctx, tag)
		if errors.Is(err, errdef.ErrNotFound) || isNameUnknown(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if manifest.SchemaVersion != 2 || len(manifest.Layers) != 1 ||
			manifest.Layers[0].MediaType != archiveMediaType ||
			manifest.Layers[0].Size <= 0 || manifest.Layers[0].Digest.Validate() != nil {
			return false, fmt.Errorf("invalid publication manifest %s", tag)
		}
		if manifest.Annotations[publicationSystem] != system ||
			manifest.Annotations[publicationOut] != out ||
			manifest.Annotations[publicationArchive] != archive {
			return false, nil
		}
		return client.repo.Blobs().Exists(ctx, manifest.Layers[0])
	})
}
