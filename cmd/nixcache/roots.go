package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/nix-community/go-nix/pkg/narinfo"
)

type gcRoots map[string][]string

var cacheSystems = []string{"x86_64-linux", "aarch64-linux", "aarch64-darwin"}

func loadRoots(path string) (gcRoots, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }() // Read-only file; decoding reports read errors.
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > maxMetadataSize {
		return nil, fmt.Errorf("roots exceed metadata size limit")
	}
	var roots gcRoots
	decoder := json.NewDecoder(io.LimitReader(file, maxMetadataSize+1))
	if err := decoder.Decode(&roots); err != nil {
		return nil, fmt.Errorf("decode roots: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("roots must contain exactly one JSON document")
	}
	if err := roots.validate(); err != nil {
		return nil, err
	}
	return roots, nil
}

func (roots gcRoots) validate() error {
	if len(roots) != len(cacheSystems) {
		return fmt.Errorf("roots must include all three supported systems")
	}
	for system, paths := range roots {
		if !slices.Contains(cacheSystems, system) || len(paths) == 0 {
			return fmt.Errorf("invalid or empty roots for system %q", system)
		}
		for _, path := range paths {
			if _, err := storeHash(path); err != nil {
				return fmt.Errorf("root %s: %w", system, err)
			}
		}
	}
	return nil
}

func protectedSegments(segments []segmentRef, roots gcRoots) (map[string]bool, error) {
	if err := roots.validate(); err != nil {
		return nil, err
	}
	protected := make(map[string]bool)
	type provider struct {
		ref   segmentRef
		entry cacheEntry
	}
	for system, paths := range roots {
		providers := make(map[string]provider)
		for _, ref := range segments {
			if ref.System != system {
				continue
			}
			for _, entry := range ref.Entries {
				previous, ok := providers[entry.StorePath]
				if !ok || compareSegments(previous.ref, ref) < 0 {
					providers[entry.StorePath] = provider{ref, entry}
				}
			}
		}
		var pending []string
		missing := 0
		for _, path := range paths {
			if _, ok := providers[path]; ok {
				pending = append(pending, path)
			} else {
				missing++
			}
		}
		visited := make(map[string]bool)
		for len(pending) > 0 {
			path := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if visited[path] {
				continue
			}
			item, ok := providers[path]
			if !ok {
				return nil, fmt.Errorf("cached root closure is incomplete on %s: missing %s", system, path)
			}
			visited[path] = true
			protected[item.ref.Tag] = true
			info, err := narinfo.Parse(strings.NewReader(item.entry.NARInfo))
			if err != nil {
				return nil, err
			}
			for _, reference := range info.References {
				pending = append(pending, "/nix/store/"+reference)
			}
		}
		log.Printf("roots %s: %d roots, %d uncached roots, %d reachable paths", system, len(paths), missing, len(visited))
	}
	return protected, nil
}
