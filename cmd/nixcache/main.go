// Command nixcache stores this repository's Nix binary cache in GHCR.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const probeErrorExitCode = 2

var errProbeMiss = errors.New("cache miss")

type probeCommandError struct{ err error }

func (err *probeCommandError) Error() string { return err.err.Error() }
func (err *probeCommandError) Unwrap() error { return err.err }

func main() {
	os.Exit(run())
}

func run() int {
	if err := newCommand().Execute(); err != nil {
		if errors.Is(err, errProbeMiss) {
			return 1
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		var probeErr *probeCommandError
		if errors.As(err, &probeErr) {
			return probeErrorExitCode
		}
		return 1
	}
	return 0
}

func newCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "nixcache",
		Short:         "GHCR-backed Nix binary cache for standalone-binaries",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	config := serveConfig{host: defaultHost, port: defaultPort}
	serve := &cobra.Command{
		Use:   "serve",
		Short: "Serve the cache as a local Nix substituter",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			return serveCache(cmd.Context(), client, currentSystem(), config)
		},
	}
	serve.Flags().StringVar(&config.host, "host", defaultHost, "listen host (no authentication; use trusted networks only)")
	serve.Flags().IntVar(&config.port, "port", defaultPort, "listen port (0 selects an available port)")
	serve.Flags().DurationVar(&config.refresh, "refresh", 0, "optional periodic refresh interval (0 disables background refresh)")

	var pushCacheURL string
	push := &cobra.Command{
		Use:   "push <store-path>...",
		Short: "Publish missing closure store paths as a cache delta",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			return pushPaths(cmd.Context(), client, currentSystem(), pushCacheURL, args)
		},
	}
	push.Flags().StringVar(&pushCacheURL, "cache", "", "optional local serve URL used to diff closure without reloading GHCR")

	var probeSystem string
	var probeMissing bool
	probe := &cobra.Command{
		Use:   "probe <store-path>...",
		Short: "Check whether exact store paths exist in the cache",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return &probeCommandError{err: err}
			}
			missing, err := probePaths(cmd.Context(), client, probeSystem, args)
			if err != nil {
				return &probeCommandError{err: err}
			}
			if probeMissing {
				for _, p := range missing {
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), p)
				}
				return nil
			}
			if len(missing) > 0 {
				return errProbeMiss
			}
			return nil
		},
	}
	probe.Flags().StringVar(&probeSystem, "system", currentSystem(), "target Nix system")
	probe.Flags().BoolVar(&probeMissing, "missing", false, "print missing store paths one per line and exit 0")

	var discoverSystem, suffix, packageRootsPath string
	discover := &cobra.Command{
		Use:   "discover",
		Short: "Check package cache roots and tool publications in one batch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateSystem(discoverSystem); err != nil {
				return err
			}
			cacheClient, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			artifactClient, err := newRegistryClient(artifactRepository, false)
			if err != nil {
				return err
			}
			statuses, err := discoverFromRegistry(cmd.Context(), cacheClient, artifactClient, discoverSystem, suffix, packageRootsPath)
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(statuses)
		},
	}
	discover.Flags().StringVar(&discoverSystem, "system", currentSystem(), "target Nix system")
	discover.Flags().StringVar(&suffix, "artifact-suffix", "", "tool publication tag suffix")
	discover.Flags().StringVar(&packageRootsPath, "roots", "", "package roots JSON from flake cacheRoots")
	for _, name := range []string{"artifact-suffix", "roots"} {
		if err := discover.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}

	var compactSystem string
	compact := &cobra.Command{
		Use:   "compact",
		Short: "Fold pending delta catalogs into per-platform base catalogs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			systems := cacheSystems
			if compactSystem != "" {
				if err := validateSystem(compactSystem); err != nil {
					return err
				}
				systems = []string{compactSystem}
			}
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			return compactCache(cmd.Context(), client, nil, systems)
		},
	}
	compact.Flags().StringVar(&compactSystem, "system", "", "target Nix system (empty compacts all supported systems)")

	var retainDays int
	var dryRun bool
	var rootsPath string
	prune := &cobra.Command{
		Use:   "prune",
		Short: "Rebuild per-platform base catalogs from reachable roots and remove unreferenced versions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			roots, err := loadRoots(rootsPath)
			if err != nil {
				return err
			}
			return pruneCache(cmd.Context(), client, nil, roots, retainDays, dryRun)
		},
	}
	prune.Flags().StringVar(&rootsPath, "roots", "", "complete current store-path roots JSON from flake gcRoots")
	_ = prune.MarkFlagRequired("roots")
	prune.Flags().IntVar(&retainDays, "retain-days", 7, "grace window in days after an entry first becomes unreachable")
	prune.Flags().BoolVar(&dryRun, "dry-run", false, "validate and print prune plan without writing or deleting")

	size := &cobra.Command{
		Use:   "size",
		Short: "Print the deduplicated total size of the cache",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			total, err := cacheSize(cmd.Context(), client)
			if err != nil {
				return err
			}
			fmt.Printf("%d\t%s\n", total, humanSize(total))
			return nil
		},
	}

	root.AddCommand(serve, push, probe, discover, compact, prune, size)
	return root
}
