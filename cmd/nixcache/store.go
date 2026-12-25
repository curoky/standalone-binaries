package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"path"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/nix-community/go-nix/pkg/narinfo"
	"github.com/nix-community/go-nix/pkg/storepath"
	"github.com/opencontainers/go-digest"
	"github.com/opencontainers/image-spec/specs-go"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"golang.org/x/sync/errgroup"
	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/errdef"
	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
	"oras.land/oras-go/v2/registry/remote/credentials"
	"oras.land/oras-go/v2/registry/remote/errcode"
	"oras.land/oras-go/v2/registry/remote/retry"
)

const (
	cacheRepository = "ghcr.io/curoky/standalone-binaries-cache"
	baseTagPrefix   = "base-"
	deltaTagPrefix  = "delta-"

	catalogMediaType     = "application/vnd.curoky.nixcache.catalog+json+gzip"
	narMediaType         = "application/vnd.curoky.nixcache.nar"
	emptyConfigMediaType = "application/vnd.oci.empty.v1+json"

	manifestRoleAnnotation = "org.nixos.nixcache.role"
	manifestRoleCatalog    = "catalog"
	manifestRoleChunk      = "chunk"

	registryTimeout         = 30 * time.Second
	registryTimeoutAttempts = 3
	snapshotLoadAttempts    = 3
	loadConcurrency         = 16
	maxMetadataSize         = 64 << 20
)

var (
	cacheSystems      = []string{"x86_64-linux", "aarch64-linux", "aarch64-darwin"}
	maxLayersPerChunk = 1000

	// GHCR enforces a per-minute request ceiling; allow wider jittered backoff
	// and longer Retry-After delays than ORAS's default 5-retry / 3s cap.
	registryRetryPolicy retry.Policy = &retry.GenericPolicy{
		Retryable: retry.DefaultPredicate,
		Backoff:   retry.ExponentialBackoff(500*time.Millisecond, 2, 0.2),
		MinWait:   250 * time.Millisecond,
		MaxWait:   10 * time.Second,
		MaxRetry:  8,
	}
)

type cacheEntry struct {
	StorePath    string    `json:"storePath"`
	NARURL       string    `json:"narUrl"`
	NARDigest    string    `json:"narDigest"`
	NARSize      int64     `json:"narSize"`
	NARInfo      string    `json:"narInfo"`
	MissingSince time.Time `json:"missingSince,omitempty"`
	NARPath      string    `json:"-"`
}

type catalog struct {
	System    string                `json:"system"`
	CreatedAt time.Time             `json:"createdAt"`
	Absorbed  []string              `json:"absorbed,omitempty"`
	Entries   map[string]cacheEntry `json:"entries"`
}

type catalogRef struct {
	catalog
	Tag          string
	Digest       digest.Digest
	ChildDigests []digest.Digest
	CatalogSize  int64
}

type narBlob struct {
	Digest string
	Size   int64
}

type cacheSnapshot struct {
	entries map[string]cacheEntry
	nars    map[string]narBlob
}

type registryClient struct {
	repo *remote.Repository
}

func baseTag(system string) string        { return baseTagPrefix + system }
func deltaPrefix(system string) string    { return deltaTagPrefix + system + "-" }
func validateSystem(system string) error  {
	if slices.Contains(cacheSystems, system) {
		return nil
	}
	return fmt.Errorf("unsupported system %q", system)
}

func currentSystem() string {
	switch {
	case runtime.GOOS == "linux" && runtime.GOARCH == "amd64":
		return "x86_64-linux"
	case runtime.GOOS == "linux" && runtime.GOARCH == "arm64":
		return "aarch64-linux"
	case runtime.GOOS == "darwin" && runtime.GOARCH == "arm64":
		return "aarch64-darwin"
	default:
		return runtime.GOARCH + "-" + runtime.GOOS
	}
}

func storeHash(p string) (string, error) {
	sp, err := storepath.FromAbsolutePath(p)
	if err != nil {
		return "", err
	}
	return strings.SplitN(sp.String(), "-", 2)[0], nil
}

func parseNarInfo(body string) (*narinfo.NarInfo, error) {
	const provenance = "Provenance: "
	if strings.HasPrefix(body, provenance) || strings.Contains(body, "\n"+provenance) {
		// go-nix does not recognize Provenance; keep it in raw served narinfo
		// while excluding it from core metadata validation.
		var filtered strings.Builder
		for line := range strings.Lines(body) {
			if !strings.HasPrefix(line, provenance) {
				filtered.WriteString(line)
			}
		}
		body = filtered.String()
	}
	return narinfo.Parse(strings.NewReader(body))
}

func newRegistryClient(repository string, insecure bool) (*registryClient, error) {
	repo, err := remote.NewRepository(repository)
	if err != nil {
		return nil, fmt.Errorf("parse repository: %w", err)
	}
	repo.PlainHTTP = insecure

	var credential auth.CredentialFunc
	var authSource string
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		username := os.Getenv("GITHUB_ACTOR")
		if username == "" {
			username = "token"
		}
		credential = auth.StaticCredential(repo.Reference.Registry, auth.Credential{
			Username: username,
			Password: token,
		})
		authSource = fmt.Sprintf("GITHUB_TOKEN (user %q)", username)
	} else {
		store, err := credentials.NewStoreFromDocker(credentials.StoreOptions{})
		if err != nil {
			return nil, fmt.Errorf("load registry credentials: %w", err)
		}
		credential = credentials.Credential(store)
		authSource = "docker credential store"
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = loadConcurrency
	retryTransport := retry.NewTransport(transport)
	retryTransport.Policy = func() retry.Policy { return registryRetryPolicy }
	repo.Client = &auth.Client{
		Client:     &http.Client{Transport: retryTransport},
		Cache:      auth.NewCache(),
		Credential: credential,
		Header:     auth.DefaultClient.Header.Clone(),
	}
	log.Printf("cache client: repo=%s registry=%s plain-http=%t auth=%s",
		repo.Reference.Repository, repo.Reference.Registry, repo.PlainHTTP, authSource)
	return &registryClient{repo: repo}, nil
}

// The deadline covers body reads, which transport retries cannot restart.
func registryRequest[T any](ctx context.Context, name string, request func(context.Context) (T, error)) (T, error) {
	var zero T
	for attempt := 1; ; attempt++ {
		reqCtx, cancel := context.WithTimeout(ctx, registryTimeout)
		value, err := request(reqCtx)
		cancel()
		if err == nil {
			return value, nil
		}
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		if !errors.Is(err, context.DeadlineExceeded) || attempt == registryTimeoutAttempts {
			return zero, err
		}
		log.Printf("%s timed out, retrying (%d/%d)", name, attempt+1, registryTimeoutAttempts)
	}
}

func isNameUnknown(err error) bool {
	var response *errcode.ErrorResponse
	if !errors.As(err, &response) {
		return false
	}
	for _, item := range response.Errors {
		if item.Code == errcode.ErrorCodeNameUnknown {
			return true
		}
	}
	return false
}

func (client *registryClient) repositoryTags(ctx context.Context) ([]string, error) {
	tags, err := registryRequest(ctx, "list cache tags", func(ctx context.Context) ([]string, error) {
		return registry.Tags(ctx, client.repo)
	})
	if errors.Is(err, errdef.ErrNotFound) || isNameUnknown(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list cache tags: %w", err)
	}
	return tags, nil
}

func deltaTags(tags []string, system string) []string {
	prefix := deltaPrefix(system)
	var selected []string
	for _, tag := range tags {
		if strings.HasPrefix(tag, prefix) {
			selected = append(selected, tag)
		}
	}
	slices.Sort(selected)
	return selected
}

func (client *registryClient) loadSystemCatalogs(ctx context.Context, tags []string, system string) (*catalogRef, []catalogRef, error) {
	var base *catalogRef
	if slices.Contains(tags, baseTag(system)) {
		ref, err := client.getCatalog(ctx, baseTag(system), system)
		if err != nil {
			return nil, nil, fmt.Errorf("load %s: %w", baseTag(system), err)
		}
		base = &ref
	}

	absorbed := make(map[string]bool)
	if base != nil {
		for _, tag := range base.Absorbed {
			absorbed[tag] = true
		}
	}

	var dTags []string
	for _, tag := range deltaTags(tags, system) {
		if !absorbed[tag] {
			dTags = append(dTags, tag)
		}
	}
	items := make([]catalogRef, len(dTags))
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(loadConcurrency)
	for i, tag := range dTags {
		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}
			ref, err := client.getCatalog(groupCtx, tag, system)
			if err != nil {
				return fmt.Errorf("load %s: %w", tag, err)
			}
			items[i] = ref
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, nil, err
	}
	slices.SortFunc(items, compareCatalogs)
	return base, items, nil
}

func (client *registryClient) loadSnapshot(ctx context.Context, system string) (*cacheSnapshot, error) {
	started := time.Now()
	var (
		base   *catalogRef
		deltas []catalogRef
	)
	for attempt := 1; ; attempt++ {
		tags, err := client.repositoryTags(ctx)
		if err != nil {
			return nil, err
		}
		base, deltas, err = client.loadSystemCatalogs(ctx, tags, system)
		if err == nil {
			break
		}
		if errors.Is(err, errdef.ErrNotFound) && attempt < snapshotLoadAttempts {
			log.Printf("cache %s changed while loading (%v), retrying (%d/%d)", system, err, attempt+1, snapshotLoadAttempts)
			continue
		}
		return nil, err
	}
	snap, err := mergeCatalogs(base, deltas)
	if err != nil {
		return nil, err
	}
	log.Printf("loaded cache %s: %d entries (base=%t deltas=%d) in %s",
		system, len(snap.entries), base != nil, len(deltas), time.Since(started).Round(time.Millisecond))
	return snap, nil
}

func mergeCatalogs(base *catalogRef, deltas []catalogRef) (*cacheSnapshot, error) {
	snap := &cacheSnapshot{
		entries: make(map[string]cacheEntry),
		nars:    make(map[string]narBlob),
	}
	apply := func(ref catalogRef) error {
		for hash, entry := range ref.Entries {
			blob := narBlob{Digest: entry.NARDigest, Size: entry.NARSize}
			if prev, ok := snap.nars[entry.NARURL]; ok && prev != blob {
				return fmt.Errorf("conflicting NAR URL %s", entry.NARURL)
			}
			snap.entries[hash] = entry
			snap.nars[entry.NARURL] = blob
		}
		return nil
	}
	if base != nil {
		if err := apply(*base); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(deltas, compareCatalogs)
	for _, ref := range deltas {
		if err := apply(ref); err != nil {
			return nil, err
		}
	}
	return snap, nil
}

func compareCatalogs(a, b catalogRef) int {
	if order := a.CreatedAt.Compare(b.CreatedAt); order != 0 {
		return order
	}
	return cmp.Compare(a.Tag, b.Tag)
}

func encodeCatalog(cat catalog) ([]byte, error) {
	raw, err := json.Marshal(cat)
	if err != nil {
		return nil, err
	}
	if len(raw) > maxMetadataSize {
		return nil, fmt.Errorf("catalog JSON size %d exceeds limit %d", len(raw), maxMetadataSize)
	}
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if buf.Len() > maxMetadataSize {
		return nil, fmt.Errorf("compressed catalog size %d exceeds limit %d", buf.Len(), maxMetadataSize)
	}
	return buf.Bytes(), nil
}

func decodeCatalog(compressed []byte) (catalog, error) {
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return catalog{}, fmt.Errorf("decompress catalog: %w", err)
	}
	defer func() { _ = zr.Close() }()
	raw, err := io.ReadAll(io.LimitReader(zr, maxMetadataSize+1))
	if err != nil {
		return catalog{}, fmt.Errorf("read catalog: %w", err)
	}
	if len(raw) > maxMetadataSize {
		return catalog{}, fmt.Errorf("catalog exceeds size limit %d", maxMetadataSize)
	}
	var cat catalog
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cat); err != nil {
		return catalog{}, fmt.Errorf("decode catalog: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return catalog{}, fmt.Errorf("catalog must contain a single JSON document")
	}
	return cat, nil
}

func (client *registryClient) fetchManifest(ctx context.Context, reference string) (ocispec.Descriptor, ocispec.Manifest, error) {
	desc, body, err := oras.FetchBytes(ctx, client.repo, reference, oras.FetchBytesOptions{MaxBytes: maxMetadataSize})
	if err != nil {
		return ocispec.Descriptor{}, ocispec.Manifest{}, err
	}
	var m ocispec.Manifest
	return desc, m, json.Unmarshal(body, &m)
}

func (client *registryClient) fetchBlob(ctx context.Context, desc ocispec.Descriptor) ([]byte, error) {
	if desc.Size < 0 || desc.Size > maxMetadataSize {
		return nil, fmt.Errorf("blob size %d exceeds allowed range", desc.Size)
	}
	return content.FetchAll(ctx, client.repo, desc)
}

// Catalogs with <= maxLayersPerChunk unique NARs are stored as a single OCI
// Image Manifest (2 requests to read, 1 GHCR version); larger catalogs use an
// OCI Image Index (manifests[0] = catalog manifest, manifests[1..K] = NAR chunks).
func (client *registryClient) getCatalog(ctx context.Context, reference, expectedSystem string) (catalogRef, error) {
	return registryRequest(ctx, "fetch catalog "+reference, func(ctx context.Context) (catalogRef, error) {
		topDesc, topBody, err := oras.FetchBytes(ctx, client.repo, reference, oras.FetchBytesOptions{MaxBytes: maxMetadataSize})
		if err != nil {
			return catalogRef{}, err
		}
		catalogDesc, childDigests, pinnedNARs, err := client.parseCatalogEnvelope(ctx, topDesc.MediaType, topBody)
		if err != nil {
			return catalogRef{}, err
		}
		body, err := client.fetchBlob(ctx, catalogDesc)
		if err != nil {
			return catalogRef{}, err
		}
		cat, err := decodeCatalog(body)
		if err != nil {
			return catalogRef{}, err
		}
		if err := validateCatalog(cat, expectedSystem, pinnedNARs); err != nil {
			return catalogRef{}, err
		}
		return catalogRef{
			catalog:      cat,
			Tag:          reference,
			Digest:       topDesc.Digest,
			ChildDigests: childDigests,
			CatalogSize:  catalogDesc.Size,
		}, nil
	})
}

// inspectCatalogDigests returns the top-level and child manifest digests for a
// tag without downloading the catalog payload (used to protect other systems'
// live chunks during compaction).
func (client *registryClient) inspectCatalogDigests(ctx context.Context, reference string) (digest.Digest, []digest.Digest, error) {
	var topDigest digest.Digest
	var children []digest.Digest
	_, err := registryRequest(ctx, "inspect catalog "+reference, func(ctx context.Context) (bool, error) {
		topDesc, topBody, err := oras.FetchBytes(ctx, client.repo, reference, oras.FetchBytesOptions{MaxBytes: maxMetadataSize})
		if err != nil {
			return false, err
		}
		topDigest = topDesc.Digest
		if topDesc.MediaType == ocispec.MediaTypeImageIndex {
			var index ocispec.Index
			if err := json.Unmarshal(topBody, &index); err != nil {
				return false, fmt.Errorf("decode catalog index: %w", err)
			}
			children = make([]digest.Digest, 0, len(index.Manifests))
			for _, item := range index.Manifests {
				if item.Digest.Validate() != nil {
					return false, fmt.Errorf("catalog index has invalid digest %q", item.Digest)
				}
				children = append(children, item.Digest)
			}
		}
		return true, nil
	})
	return topDigest, children, err
}

func (client *registryClient) parseCatalogEnvelope(ctx context.Context, mediaType string, body []byte) (ocispec.Descriptor, []digest.Digest, map[digest.Digest]int64, error) {
	switch mediaType {
	case ocispec.MediaTypeImageManifest:
		var m ocispec.Manifest
		if err := json.Unmarshal(body, &m); err != nil {
			return ocispec.Descriptor{}, nil, nil, fmt.Errorf("decode catalog manifest: %w", err)
		}
		if len(m.Layers) == 0 || m.Layers[0].MediaType != catalogMediaType {
			return ocispec.Descriptor{}, nil, nil, fmt.Errorf("invalid catalog manifest layers")
		}
		pinned := make(map[digest.Digest]int64, len(m.Layers)-1)
		for _, layer := range m.Layers[1:] {
			if layer.MediaType != narMediaType || layer.Digest.Validate() != nil || layer.Digest.Algorithm() != digest.SHA256 || layer.Size <= 0 {
				return ocispec.Descriptor{}, nil, nil, fmt.Errorf("invalid NAR layer descriptor %s (%d)", layer.Digest, layer.Size)
			}
			if prev, ok := pinned[layer.Digest]; ok && prev != layer.Size {
				return ocispec.Descriptor{}, nil, nil, fmt.Errorf("conflicting size for NAR layer %s", layer.Digest)
			}
			pinned[layer.Digest] = layer.Size
		}
		return m.Layers[0], nil, pinned, nil

	case ocispec.MediaTypeImageIndex:
		var index ocispec.Index
		if err := json.Unmarshal(body, &index); err != nil {
			return ocispec.Descriptor{}, nil, nil, fmt.Errorf("decode catalog index: %w", err)
		}
		if len(index.Manifests) == 0 || index.Manifests[0].Annotations[manifestRoleAnnotation] != manifestRoleCatalog {
			return ocispec.Descriptor{}, nil, nil, fmt.Errorf("catalog index missing %s=%s manifest", manifestRoleAnnotation, manifestRoleCatalog)
		}
		children := make([]digest.Digest, 0, len(index.Manifests))
		for i, item := range index.Manifests {
			if item.Digest.Validate() != nil {
				return ocispec.Descriptor{}, nil, nil, fmt.Errorf("catalog index manifest %d has invalid digest", i)
			}
			if i > 0 && item.Annotations[manifestRoleAnnotation] != manifestRoleChunk {
				return ocispec.Descriptor{}, nil, nil, fmt.Errorf("catalog index manifest %d has unexpected role %q", i, item.Annotations[manifestRoleAnnotation])
			}
			children = append(children, item.Digest)
		}
		_, catManifest, err := client.fetchManifest(ctx, index.Manifests[0].Digest.String())
		if err != nil {
			return ocispec.Descriptor{}, nil, nil, fmt.Errorf("fetch catalog manifest: %w", err)
		}
		if len(catManifest.Layers) != 1 || catManifest.Layers[0].MediaType != catalogMediaType {
			return ocispec.Descriptor{}, nil, nil, fmt.Errorf("invalid catalog manifest layers")
		}
		chunkManifests := make([]ocispec.Manifest, len(index.Manifests)-1)
		group, groupCtx := errgroup.WithContext(ctx)
		group.SetLimit(loadConcurrency)
		for i := 1; i < len(index.Manifests); i++ {
			idx := i - 1
			ref := index.Manifests[i].Digest.String()
			group.Go(func() error {
				_, m, err := client.fetchManifest(groupCtx, ref)
				if err != nil {
					return fmt.Errorf("fetch NAR chunk manifest %s: %w", ref, err)
				}
				if len(m.Layers) == 0 {
					return fmt.Errorf("NAR chunk manifest %s has no layers", ref)
				}
				chunkManifests[idx] = m
				return nil
			})
		}
		if err := group.Wait(); err != nil {
			return ocispec.Descriptor{}, nil, nil, err
		}
		pinned := make(map[digest.Digest]int64)
		for _, cm := range chunkManifests {
			for _, layer := range cm.Layers {
				if layer.MediaType != narMediaType || layer.Digest.Validate() != nil || layer.Digest.Algorithm() != digest.SHA256 || layer.Size <= 0 {
					return ocispec.Descriptor{}, nil, nil, fmt.Errorf("invalid NAR layer descriptor %s (%d)", layer.Digest, layer.Size)
				}
				if prev, ok := pinned[layer.Digest]; ok && prev != layer.Size {
					return ocispec.Descriptor{}, nil, nil, fmt.Errorf("conflicting size for NAR layer %s", layer.Digest)
				}
				pinned[layer.Digest] = layer.Size
			}
		}
		return catManifest.Layers[0], children, pinned, nil

	default:
		return ocispec.Descriptor{}, nil, nil, fmt.Errorf("unexpected catalog media type %q", mediaType)
	}
}

func (client *registryClient) publishCatalog(ctx context.Context, tag string, cat catalog) (catalogRef, error) {
	if err := validateCatalog(cat, cat.System, nil); err != nil {
		return catalogRef{}, err
	}
	uniqueNARs := make(map[digest.Digest]int64, len(cat.Entries))
	for _, entry := range cat.Entries {
		d := digest.Digest(entry.NARDigest)
		if prev, ok := uniqueNARs[d]; ok && prev != entry.NARSize {
			return catalogRef{}, fmt.Errorf("conflicting size for NAR digest %s", d)
		}
		uniqueNARs[d] = entry.NARSize
	}
	narDigests := slices.Sorted(maps.Keys(uniqueNARs))
	narLayers := make([]ocispec.Descriptor, 0, len(narDigests))
	for _, d := range narDigests {
		narLayers = append(narLayers, ocispec.Descriptor{
			MediaType: narMediaType,
			Digest:    d,
			Size:      uniqueNARs[d],
		})
	}

	encoded, err := encodeCatalog(cat)
	if err != nil {
		return catalogRef{}, err
	}
	catalogDesc := content.NewDescriptorFromBytes(catalogMediaType, encoded)
	if err := client.pushBlobIfAbsent(ctx, catalogDesc, encoded); err != nil {
		return catalogRef{}, fmt.Errorf("push catalog blob: %w", err)
	}
	// Always use a valid 2-byte JSON config blob so registries never attempt to
	// parse the gzipped catalog payload as OCI JSON config.
	emptyBody := []byte("{}")
	emptyDesc := content.NewDescriptorFromBytes(emptyConfigMediaType, emptyBody)
	if err := client.pushBlobIfAbsent(ctx, emptyDesc, emptyBody); err != nil {
		return catalogRef{}, fmt.Errorf("push empty config blob: %w", err)
	}

	if len(narLayers) <= maxLayersPerChunk {
		layers := make([]ocispec.Descriptor, 0, 1+len(narLayers))
		layers = append(layers, catalogDesc)
		layers = append(layers, narLayers...)
		desc, err := client.pushManifest(ctx, emptyDesc, layers, tag)
		if err != nil {
			return catalogRef{}, fmt.Errorf("publish catalog manifest %s: %w", tag, err)
		}
		return catalogRef{
			catalog:     cat,
			Tag:         tag,
			Digest:      desc.Digest,
			CatalogSize: catalogDesc.Size,
		}, nil
	}

	catManifestDesc, err := client.pushManifest(ctx, emptyDesc, []ocispec.Descriptor{catalogDesc}, "")
	if err != nil {
		return catalogRef{}, fmt.Errorf("push catalog manifest: %w", err)
	}
	catManifestDesc.Annotations = map[string]string{manifestRoleAnnotation: manifestRoleCatalog}

	manifests := []ocispec.Descriptor{catManifestDesc}
	childDigests := []digest.Digest{catManifestDesc.Digest}
	for start := 0; start < len(narLayers); start += maxLayersPerChunk {
		end := min(start+maxLayersPerChunk, len(narLayers))
		chunkDesc, err := client.pushManifest(ctx, emptyDesc, narLayers[start:end], "")
		if err != nil {
			return catalogRef{}, fmt.Errorf("push NAR chunk manifest: %w", err)
		}
		chunkDesc.Annotations = map[string]string{manifestRoleAnnotation: manifestRoleChunk}
		manifests = append(manifests, chunkDesc)
		childDigests = append(childDigests, chunkDesc.Digest)
	}

	indexBody, err := json.Marshal(ocispec.Index{
		Versioned: specs.Versioned{SchemaVersion: 2},
		MediaType: ocispec.MediaTypeImageIndex,
		Manifests: manifests,
	})
	if err != nil {
		return catalogRef{}, err
	}
	indexDesc := content.NewDescriptorFromBytes(ocispec.MediaTypeImageIndex, indexBody)
	if err := client.repo.PushReference(ctx, indexDesc, bytes.NewReader(indexBody), tag); err != nil {
		return catalogRef{}, fmt.Errorf("publish catalog index %s: %w", tag, err)
	}
	return catalogRef{
		catalog:      cat,
		Tag:          tag,
		Digest:       indexDesc.Digest,
		ChildDigests: childDigests,
		CatalogSize:  catalogDesc.Size,
	}, nil
}

func (client *registryClient) pushBlobIfAbsent(ctx context.Context, desc ocispec.Descriptor, body []byte) error {
	if err := client.repo.Blobs().Push(ctx, desc, bytes.NewReader(body)); err != nil && !errors.Is(err, errdef.ErrAlreadyExists) {
		return err
	}
	return nil
}

func (client *registryClient) pushManifest(ctx context.Context, cfg ocispec.Descriptor, layers []ocispec.Descriptor, tag string) (ocispec.Descriptor, error) {
	body, err := json.Marshal(ocispec.Manifest{
		Versioned: specs.Versioned{SchemaVersion: 2},
		MediaType: ocispec.MediaTypeImageManifest,
		Config:    cfg,
		Layers:    layers,
	})
	if err != nil {
		return ocispec.Descriptor{}, err
	}
	desc := content.NewDescriptorFromBytes(ocispec.MediaTypeImageManifest, body)
	if tag != "" {
		err = client.repo.PushReference(ctx, desc, bytes.NewReader(body), tag)
	} else {
		err = client.repo.Manifests().Push(ctx, desc, bytes.NewReader(body))
	}
	if err != nil && !errors.Is(err, errdef.ErrAlreadyExists) {
		return ocispec.Descriptor{}, err
	}
	return desc, nil
}

func (client *registryClient) blobReader(ctx context.Context, d string) (io.ReadCloser, error) {
	_, reader, err := client.repo.Blobs().FetchReference(ctx, d)
	return reader, err
}

func validateCatalog(cat catalog, expectedSystem string, pinnedNARs map[digest.Digest]int64) error {
	if err := validateSystem(cat.System); err != nil {
		return fmt.Errorf("catalog system: %w", err)
	}
	if expectedSystem != "" && cat.System != expectedSystem {
		return fmt.Errorf("catalog system %q does not match expected %q", cat.System, expectedSystem)
	}
	if cat.CreatedAt.IsZero() {
		return fmt.Errorf("catalog is missing createdAt")
	}
	if cat.Entries == nil {
		return fmt.Errorf("catalog entries must be a JSON object")
	}
	for hash, entry := range cat.Entries {
		if err := validateEntry(hash, entry); err != nil {
			return err
		}
		if pinnedNARs != nil {
			if size, ok := pinnedNARs[digest.Digest(entry.NARDigest)]; !ok || size != entry.NARSize {
				return fmt.Errorf("entry %s is not pinned by a matching NAR layer", hash)
			}
		}
	}
	return nil
}

func validateEntry(hash string, entry cacheEntry) error {
	actualHash, err := storeHash(entry.StorePath)
	if err != nil {
		return fmt.Errorf("entry %s has invalid store path: %w", hash, err)
	}
	if actualHash != hash {
		return fmt.Errorf("entry key %q does not match store path hash %q", hash, actualHash)
	}
	if path.Clean(entry.NARURL) != entry.NARURL || !strings.HasPrefix(entry.NARURL, "nar/") {
		return fmt.Errorf("entry %s has invalid NAR URL %q", hash, entry.NARURL)
	}
	narDigest, err := digest.Parse(entry.NARDigest)
	if err != nil || narDigest.Algorithm() != digest.SHA256 || entry.NARSize <= 0 {
		return fmt.Errorf("entry %s has invalid NAR digest or size", hash)
	}
	info, err := parseNarInfo(entry.NARInfo)
	if err != nil {
		return fmt.Errorf("entry %s has invalid narinfo: %w", hash, err)
	}
	if err := info.Check(); err != nil {
		return fmt.Errorf("entry %s has invalid narinfo: %w", hash, err)
	}
	if info.StorePath != entry.StorePath || info.URL != entry.NARURL ||
		info.FileHash == nil || info.FileHash.Algo().String() != digest.SHA256.String() ||
		digest.NewDigestFromEncoded(digest.SHA256, digest.SHA256.Encode(info.FileHash.Digest())).String() != entry.NARDigest ||
		int64(info.FileSize) != entry.NARSize {
		return fmt.Errorf("entry %s metadata does not match narinfo", hash)
	}
	return nil
}
