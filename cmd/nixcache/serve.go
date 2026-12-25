package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	defaultHost   = "127.0.0.1"
	defaultPort   = 37515
	nixCacheInfo  = "StoreDir: /nix/store\nWantMassQuery: 1\nPriority: 30\n"
	narInfoSuffix = ".narinfo"
)

type serveConfig struct {
	host    string
	port    int
	refresh time.Duration
}

func (config serveConfig) listen() (net.Listener, error) {
	if config.port < 0 || config.port > 65535 {
		return nil, fmt.Errorf("port must be between 0 and 65535, got %d", config.port)
	}
	address := net.JoinHostPort(config.host, strconv.Itoa(config.port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", address, err)
	}
	return listener, nil
}

type cacheServer struct {
	client   *registryClient
	snapshot atomic.Pointer[cacheSnapshot]
}

func (s *cacheServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	snap := s.snapshot.Load()
	reqPath := strings.TrimPrefix(r.URL.Path, "/")

	switch {
	case reqPath == "nix-cache-info":
		if snap == nil {
			http.Error(w, "cache not ready", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/x-nix-cache-info")
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(nixCacheInfo))

	case strings.HasSuffix(reqPath, narInfoSuffix):
		if snap == nil {
			http.NotFound(w, r)
			return
		}
		hash := strings.TrimSuffix(reqPath, narInfoSuffix)
		entry, ok := snap.entries[hash]
		if !ok {
			log.Printf("narinfo miss: %s (index has %d entries)", hash, len(snap.entries))
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/x-nix-narinfo")
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(entry.NARInfo))

	case strings.HasPrefix(reqPath, "nar/"):
		if snap == nil {
			http.NotFound(w, r)
			return
		}
		blob, ok := snap.nars[reqPath]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodHead {
			setNARHeaders(w, blob)
			w.WriteHeader(http.StatusOK)
			return
		}
		started := time.Now()
		reader, err := s.client.blobReader(r.Context(), blob.Digest)
		if err != nil {
			log.Printf("read cache blob %s: %v", blob.Digest, err)
			http.Error(w, "read cache blob", http.StatusBadGateway)
			return
		}
		defer func() { _ = reader.Close() }()
		setNARHeaders(w, blob)
		if _, err := io.Copy(w, reader); err != nil {
			log.Printf("stream %s: %v", reqPath, err)
			return
		}
		log.Printf("GET /%s -> 200 (%s)", reqPath, time.Since(started).Round(time.Millisecond))

	default:
		http.NotFound(w, r)
	}
}

func setNARHeaders(w http.ResponseWriter, blob narBlob) {
	w.Header().Set("Content-Type", "application/x-nix-nar")
	w.Header().Set("Content-Length", strconv.FormatInt(blob.Size, 10))
	w.Header().Set("ETag", `"`+blob.Digest+`"`)
}

func serveCache(ctx context.Context, client *registryClient, system string, config serveConfig) error {
	// Listen before loading so readiness checks observe 503 instead of connection refused.
	listener, err := config.listen()
	if err != nil {
		return err
	}
	handler := &cacheServer{client: client}
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	log.Printf("serving Nix cache at http://%s", listener.Addr())

	snap, err := client.loadSnapshot(ctx, system)
	if err != nil {
		_ = server.Close()
		return fmt.Errorf("load cache: %w", err)
	}
	handler.snapshot.Store(snap)

	if config.refresh > 0 {
		go func() {
			ticker := time.NewTicker(config.refresh)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					next, err := client.loadSnapshot(ctx, system)
					if err != nil {
						log.Printf("refresh cache: %v", err)
						continue
					}
					handler.snapshot.Store(next)
				}
			}
		}()
	}

	return <-serveErr
}
