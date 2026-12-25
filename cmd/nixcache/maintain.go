package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/google/go-github/v75/github"
	"github.com/opencontainers/go-digest"
	"golang.org/x/sync/errgroup"
)

const deleteConcurrency = 8

type gcRoots map[string][]string

type packageVersion struct {
	ID     int64
	Digest string
	Tags   []string
}

type versionStore interface {
	allVersions(context.Context) ([]packageVersion, error)
	deleteVersion(context.Context, int64) error
}

func loadRoots(filePath string) (gcRoots, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() > maxMetadataSize {
		return nil, fmt.Errorf("roots exceed metadata size limit")
	}
	var roots gcRoots
	dec := json.NewDecoder(io.LimitReader(file, maxMetadataSize+1))
	if err := dec.Decode(&roots); err != nil {
		return nil, fmt.Errorf("decode roots: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("roots must contain a single JSON document")
	}
	return roots, roots.validate()
}

func (roots gcRoots) validate() error {
	if len(roots) != len(cacheSystems) {
		return fmt.Errorf("roots must include all three supported systems")
	}
	for system, paths := range roots {
		if validateSystem(system) != nil || len(paths) == 0 {
			return fmt.Errorf("invalid or empty roots for system %q", system)
		}
		for _, p := range paths {
			if _, err := storeHash(p); err != nil {
				return fmt.Errorf("root %s: %w", system, err)
			}
		}
	}
	return nil
}

func reachableHashes(system string, entries map[string]cacheEntry, rootPaths []string) (map[string]bool, error) {
	byPath := make(map[string]string, len(entries))
	for hash, entry := range entries {
		byPath[entry.StorePath] = hash
	}
	var pending []string
	missing := 0
	for _, p := range rootPaths {
		if _, ok := byPath[p]; ok {
			pending = append(pending, p)
		} else {
			missing++
		}
	}
	reachable := make(map[string]bool)
	visited := make(map[string]bool)
	for len(pending) > 0 {
		p := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if visited[p] {
			continue
		}
		hash, ok := byPath[p]
		if !ok {
			return nil, fmt.Errorf("cached root closure is incomplete on %s: missing %s", system, p)
		}
		visited[p] = true
		reachable[hash] = true
		info, err := parseNarInfo(entries[hash].NARInfo)
		if err != nil {
			return nil, err
		}
		for _, ref := range info.References {
			pending = append(pending, "/nix/store/"+ref)
		}
	}
	log.Printf("roots %s: %d roots, %d uncached, %d reachable paths", system, len(rootPaths), missing, len(reachable))
	return reachable, nil
}

func cacheSize(ctx context.Context, client *registryClient) (int64, error) {
	tags, err := client.repositoryTags(ctx)
	if err != nil {
		return 0, err
	}
	seenNARs := make(map[digest.Digest]int64)
	var total int64
	for _, system := range cacheSystems {
		base, deltas, err := client.loadSystemCatalogs(ctx, tags, system)
		if err != nil {
			return 0, err
		}
		record := func(ref catalogRef) {
			total += ref.CatalogSize
			for _, entry := range ref.Entries {
				seenNARs[digest.Digest(entry.NARDigest)] = entry.NARSize
			}
		}
		if base != nil {
			record(*base)
		}
		for _, delta := range deltas {
			record(delta)
		}
	}
	for _, size := range seenNARs {
		total += size
	}
	return total, nil
}

func compactCache(ctx context.Context, client *registryClient, ghcr versionStore, systems []string) error {
	for _, system := range systems {
		if err := validateSystem(system); err != nil {
			return err
		}
	}
	tags, err := client.repositoryTags(ctx)
	if err != nil {
		return err
	}

	keep := make(map[string]bool)
	parents := make(map[string]bool)
	children := make(map[string]bool)
	compactedSystems := make(map[string]bool)
	compacted := 0

	for _, system := range systems {
		allDTags := deltaTags(tags, system)
		if len(allDTags) == 0 {
			log.Printf("compact %s: no pending deltas", system)
			continue
		}
		base, deltas, err := client.loadSystemCatalogs(ctx, tags, system)
		if err != nil {
			return err
		}
		if len(deltas) > 0 || base == nil {
			merged, err := mergeCatalogs(base, deltas)
			if err != nil {
				return fmt.Errorf("merge %s catalogs: %w", system, err)
			}
			published, err := client.publishCatalog(ctx, baseTag(system), catalog{
				System:    system,
				CreatedAt: time.Now().UTC(),
				Absorbed:  allDTags,
				Entries:   merged.entries,
			})
			if err != nil {
				return fmt.Errorf("publish compacted base for %s: %w", system, err)
			}
			log.Printf("compact %s: folded %d delta(s) into %s (%d entries)", system, len(deltas), published.Tag, len(merged.entries))
			markRef(keep, published)
			if base != nil {
				markParentAndChildren(parents, children, *base)
			}
		} else {
			// All listed deltas were already absorbed into base by an earlier
			// interrupted compact; keep base and finish deleting the stale deltas.
			log.Printf("compact %s: cleaning %d already-absorbed delta(s)", system, len(allDTags))
			markRef(keep, *base)
		}
		compactedSystems[system] = true
		compacted++

		unabsorbedSet := make(map[string]bool, len(deltas))
		for _, delta := range deltas {
			unabsorbedSet[delta.Tag] = true
			markParentAndChildren(parents, children, delta)
		}
		for _, tag := range allDTags {
			if unabsorbedSet[tag] {
				continue
			}
			top, childList, err := client.inspectCatalogDigests(ctx, tag)
			if err != nil {
				return fmt.Errorf("inspect stale delta %s: %w", tag, err)
			}
			parents[top.String()] = true
			for _, d := range childList {
				children[d.String()] = true
			}
		}
	}
	if compacted == 0 {
		return nil
	}

	// Protect live base AND active delta manifests/chunks of systems not compacted
	// in this run so cross-platform shared chunk manifests are never deleted.
	for _, system := range cacheSystems {
		if compactedSystems[system] {
			continue
		}
		var liveTags []string
		if slices.Contains(tags, baseTag(system)) {
			liveTags = append(liveTags, baseTag(system))
		}
		liveTags = append(liveTags, deltaTags(tags, system)...)
		for _, tag := range liveTags {
			topDigest, childDigests, err := client.inspectCatalogDigests(ctx, tag)
			if err != nil {
				return fmt.Errorf("inspect live catalog %s: %w", tag, err)
			}
			keep[topDigest.String()] = true
			for _, d := range childDigests {
				keep[d.String()] = true
			}
		}
	}

	if ghcr == nil {
		if ghcr, err = newGHCRClient(client.repo.Reference.Repository); err != nil {
			return err
		}
	}
	versions, err := ghcr.allVersions(ctx)
	if err != nil {
		return fmt.Errorf("list package versions: %w", err)
	}
	allSystemsCompacted := len(systems) == len(cacheSystems)
	var phase1, phase2 []packageVersion
	for _, v := range versions {
		if keep[v.Digest] {
			continue
		}
		if parents[v.Digest] {
			phase1 = append(phase1, v)
		} else if children[v.Digest] || (allSystemsCompacted && len(v.Tags) == 0) {
			phase2 = append(phase2, v)
		}
	}
	deleted, err := deleteTwoPhase(ctx, ghcr, phase1, phase2)
	if err != nil {
		return err
	}
	log.Printf("compact complete: compacted %d system(s), deleted %d superseded version(s)", compacted, deleted)
	return nil
}

func pruneCache(ctx context.Context, client *registryClient, ghcr versionStore, roots gcRoots, retainDays int, dryRun bool) error {
	if err := roots.validate(); err != nil {
		return err
	}
	if retainDays < 0 {
		return fmt.Errorf("retain-days must not be negative, got %d", retainDays)
	}
	tags, err := client.repositoryTags(ctx)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	grace := time.Duration(retainDays) * 24 * time.Hour

	type systemPlan struct {
		system   string
		base     *catalogRef
		deltas   []catalogRef
		allDTags []string
		kept     map[string]cacheEntry
		changed  bool
	}
	plans := make([]systemPlan, 0, len(cacheSystems))
	for _, system := range cacheSystems {
		allDTags := deltaTags(tags, system)
		base, deltas, err := client.loadSystemCatalogs(ctx, tags, system)
		if err != nil {
			return err
		}
		merged, err := mergeCatalogs(base, deltas)
		if err != nil {
			return fmt.Errorf("merge %s catalogs: %w", system, err)
		}
		reachable, err := reachableHashes(system, merged.entries, roots[system])
		if err != nil {
			return err
		}

		marked, waiting, dropped := 0, 0, 0
		changed := len(deltas) > 0
		var graceCandidates []string
		for hash, entry := range merged.entries {
			if reachable[hash] {
				if !entry.MissingSince.IsZero() {
					entry.MissingSince = time.Time{}
					merged.entries[hash] = entry
					changed = true
				}
				continue
			}
			if retainDays == 0 {
				changed = true
				continue
			}
			if entry.MissingSince.IsZero() {
				entry.MissingSince = now
				merged.entries[hash] = entry
				graceCandidates = append(graceCandidates, hash)
				marked++
				changed = true
				continue
			}
			if now.Sub(entry.MissingSince) < grace {
				graceCandidates = append(graceCandidates, hash)
				waiting++
			}
		}

		// Treat entries within the grace window as retention roots and protect
		// their transitive references so no partially restorable path remains.
		graceKept := completeGraceClosure(merged.entries, graceCandidates)
		kept := make(map[string]cacheEntry, len(reachable)+len(graceKept))
		for hash, entry := range merged.entries {
			if reachable[hash] || graceKept[hash] {
				kept[hash] = entry
			} else {
				dropped++
				changed = true
			}
		}
		log.Printf("prune plan %s: reachable=%d marked=%d waiting=%d grace-deps=%d dropped=%d deltas=%d",
			system, len(reachable), marked, waiting, len(graceKept)-min(len(graceKept), len(graceCandidates)), dropped, len(deltas))
		plans = append(plans, systemPlan{system: system, base: base, deltas: deltas, allDTags: allDTags, kept: kept, changed: changed})
	}
	if dryRun {
		log.Printf("prune dry-run: no registry writes or deletions")
		return nil
	}

	keep := make(map[string]bool)
	oldParents := make(map[string]bool)
	for _, plan := range plans {
		for _, delta := range plan.deltas {
			oldParents[delta.Digest.String()] = true
		}
		if len(plan.kept) == 0 {
			if plan.base != nil {
				oldParents[plan.base.Digest.String()] = true
			}
			continue
		}
		if plan.base != nil && !plan.changed {
			markRef(keep, *plan.base)
			continue
		}
		if plan.base != nil {
			oldParents[plan.base.Digest.String()] = true
		}
		published, err := client.publishCatalog(ctx, baseTag(plan.system), catalog{
			System:    plan.system,
			CreatedAt: now,
			Absorbed:  plan.allDTags,
			Entries:   plan.kept,
		})
		if err != nil {
			return fmt.Errorf("publish pruned base for %s: %w", plan.system, err)
		}
		markRef(keep, published)
	}
	if ghcr == nil {
		if ghcr, err = newGHCRClient(client.repo.Reference.Repository); err != nil {
			return err
		}
	}
	versions, err := ghcr.allVersions(ctx)
	if err != nil {
		return fmt.Errorf("list package versions: %w", err)
	}
	var phase1, phase2 []packageVersion
	for _, v := range versions {
		if keep[v.Digest] {
			continue
		}
		if len(v.Tags) > 0 || oldParents[v.Digest] {
			phase1 = append(phase1, v)
		} else {
			phase2 = append(phase2, v)
		}
	}
	deleted, err := deleteTwoPhase(ctx, ghcr, phase1, phase2)
	if err != nil {
		return err
	}
	log.Printf("prune complete: deleted %d unreferenced version(s)", deleted)
	return nil
}

// completeGraceClosure returns the subset of entries reachable from graceRoots
// whose full transitive closure exists in entries. A grace root whose own
// references are already incomplete is excluded so base never advertises an
// un-restorable store path.
func completeGraceClosure(entries map[string]cacheEntry, graceRoots []string) map[string]bool {
	byPath := make(map[string]string, len(entries))
	for hash, entry := range entries {
		byPath[entry.StorePath] = hash
	}
	kept := make(map[string]bool)
	for _, rootHash := range graceRoots {
		pending := []string{rootHash}
		local := make(map[string]bool)
		complete := true
		for len(pending) > 0 {
			h := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if local[h] || kept[h] {
				continue
			}
			entry, ok := entries[h]
			if !ok {
				complete = false
				break
			}
			info, err := parseNarInfo(entry.NARInfo)
			if err != nil {
				complete = false
				break
			}
			local[h] = true
			for _, ref := range info.References {
				refHash, exists := byPath["/nix/store/"+ref]
				if !exists {
					complete = false
					break
				}
				pending = append(pending, refHash)
			}
			if !complete {
				break
			}
		}
		if complete {
			for h := range local {
				kept[h] = true
			}
		}
	}
	return kept
}
func markRef(dst map[string]bool, ref catalogRef) {
	dst[ref.Digest.String()] = true
	for _, d := range ref.ChildDigests {
		dst[d.String()] = true
	}
}

func markParentAndChildren(parents, children map[string]bool, ref catalogRef) {
	parents[ref.Digest.String()] = true
	for _, d := range ref.ChildDigests {
		children[d.String()] = true
	}
}

// Delete parent indexes / tagged versions before untagged child manifests so
// GHCR never rejects removing a child still referenced by an index.
func deleteTwoPhase(ctx context.Context, ghcr versionStore, phase1, phase2 []packageVersion) (int, error) {
	n1, err := deleteVersions(ctx, ghcr, phase1)
	if err != nil {
		return n1, err
	}
	n2, err := deleteVersions(ctx, ghcr, phase2)
	return n1 + n2, err
}

func deleteVersions(ctx context.Context, ghcr versionStore, versions []packageVersion) (int, error) {
	if len(versions) == 0 {
		return 0, nil
	}
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(deleteConcurrency)
	for _, v := range versions {
		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}
			if err := ghcr.deleteVersion(groupCtx, v.ID); err != nil {
				return fmt.Errorf("delete version %d (%s): %w", v.ID, v.Digest, err)
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return 0, err
	}
	return len(versions), nil
}

func humanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// ghcrClient deletes GHCR container package versions via the GitHub Packages
// REST API because GHCR does not support OCI manifest DELETE.
type ghcrClient struct {
	api      *github.Client
	owner    string
	pkg      string
	isOrg    bool
	resolved bool
}

func newGHCRClient(repository string) (*ghcrClient, error) {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("GITHUB_TOKEN is required to delete GHCR package versions")
	}
	owner, pkg, ok := strings.Cut(repository, "/")
	if !ok || owner == "" || pkg == "" {
		return nil, fmt.Errorf("cannot derive owner/package from repository %q", repository)
	}
	return &ghcrClient{
		api:   github.NewClient(&http.Client{Timeout: 30 * time.Second}).WithAuthToken(token),
		owner: owner,
		pkg:   pkg,
	}, nil
}

func (client *ghcrClient) allVersions(ctx context.Context) ([]packageVersion, error) {
	var result []packageVersion
	opts := &github.PackageListOptions{ListOptions: github.ListOptions{PerPage: 100}}
	for {
		versions, resp, err := client.listVersions(ctx, opts)
		if err != nil {
			return nil, err
		}
		for _, v := range versions {
			var tags []string
			if meta, ok := v.GetMetadata(); ok && meta.Container != nil {
				tags = slices.Clone(meta.Container.Tags)
			}
			result = append(result, packageVersion{ID: v.GetID(), Digest: v.GetName(), Tags: tags})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return result, nil
}

func (client *ghcrClient) listVersions(ctx context.Context, opts *github.PackageListOptions) ([]*github.PackageVersion, *github.Response, error) {
	const pkgType = "container"
	if client.resolved {
		if client.isOrg {
			return client.api.Organizations.PackageGetAllVersions(ctx, client.owner, pkgType, client.pkg, opts)
		}
		return client.api.Users.PackageGetAllVersions(ctx, client.owner, pkgType, client.pkg, opts)
	}
	versions, resp, err := client.api.Users.PackageGetAllVersions(ctx, client.owner, pkgType, client.pkg, opts)
	if err == nil {
		client.isOrg, client.resolved = false, true
		return versions, resp, nil
	}
	if resp == nil || resp.StatusCode != http.StatusNotFound {
		return nil, resp, err
	}
	versions, resp, orgErr := client.api.Organizations.PackageGetAllVersions(ctx, client.owner, pkgType, client.pkg, opts)
	if orgErr != nil {
		return nil, resp, orgErr
	}
	client.isOrg, client.resolved = true, true
	return versions, resp, nil
}

func (client *ghcrClient) deleteVersion(ctx context.Context, versionID int64) error {
	const pkgType = "container"
	if client.isOrg {
		_, err := client.api.Organizations.PackageDeleteVersion(ctx, client.owner, pkgType, client.pkg, versionID)
		return err
	}
	_, err := client.api.Users.PackageDeleteVersion(ctx, client.owner, pkgType, client.pkg, versionID)
	return err
}
