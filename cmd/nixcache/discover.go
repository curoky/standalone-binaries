package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"

	"golang.org/x/sync/errgroup"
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

// Read the validated frozen index directly; discovery does not need a local HTTP server.
func discoverPackages(ctx context.Context, index *indexSnapshot, roots map[string]packageRoots, system, suffix string, check publicationCheck) ([]discoveryStatus, error) {
	names := slices.Sorted(maps.Keys(roots))
	statuses := make([]discoveryStatus, len(names))
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(16)
	for i, name := range names {
		group.Go(func() error {
			paths := roots[name]
			if paths.Sources == nil {
				return fmt.Errorf("package %s: sources must be a JSON array", name)
			}
			ready := true
			for _, path := range append([]string{paths.Out, paths.Archive}, paths.Sources...) {
				hash, err := storeHash(path)
				if err != nil {
					return fmt.Errorf("package %s: invalid root %q: %w", name, path, err)
				}
				entry, ok := index.entries[hash]
				if ok && entry.StorePath != path {
					return fmt.Errorf("package %s: cache store path %q does not match %q", name, entry.StorePath, path)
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

func discoverFromFiles(ctx context.Context, client *registryClient, system, suffix, indexPath, rootsPath string) ([]discoveryStatus, error) {
	index, err := loadFrozenIndex(indexPath, system)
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
	return discoverPackages(ctx, index, roots, system, suffix, func(ctx context.Context, tag, system, out, archive string) (bool, error) {
		return publicationReady(ctx, client, tag, system, out, archive)
	})
}

func validateSystem(system string) error {
	switch system {
	case "x86_64-linux", "aarch64-linux", "aarch64-darwin":
		return nil
	default:
		return fmt.Errorf("unsupported system %q", system)
	}
}
