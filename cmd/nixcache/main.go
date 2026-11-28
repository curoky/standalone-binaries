// Command nixcache stores this repository's Nix binary cache in GHCR.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	os.Exit(run())
}

func newCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "nixcache",
		Short:         "GHCR-backed Nix cache for standalone-binaries",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	var packageKey string
	push := &cobra.Command{
		Use:   "push <store-path>...",
		Short: "Publish store path closures to the cache",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if packageKey == "" {
				packageKey = os.Getenv("NIXCACHE_PACKAGE_KEY")
			}
			if packageKey == "" {
				return fmt.Errorf("package key is required via --key or NIXCACHE_PACKAGE_KEY")
			}
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			repoRoot, err := os.Getwd()
			if err != nil {
				return err
			}
			return pushPaths(cmd.Context(), client, repoRoot, packageKey, args)
		},
	}
	push.Flags().StringVar(&packageKey, "key", "", "stable package identity for retention")

	var indexSystem string
	index := &cobra.Command{
		Use:   "index <path>",
		Short: "Write a frozen index of a platform cache",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateSystem(indexSystem); err != nil {
				return err
			}
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			return createFrozenIndex(cmd.Context(), client, indexSystem, args[0])
		},
	}
	index.Flags().StringVar(&indexSystem, "system", currentSystem(), "target Nix system")

	var discoverSystem, suffix, indexPath, packageRootsPath string
	discover := &cobra.Command{
		Use:   "discover",
		Short: "Check package cache roots and publications in one batch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateSystem(discoverSystem); err != nil {
				return err
			}
			client, err := newRegistryClient(artifactRepository, false)
			if err != nil {
				return err
			}
			statuses, err := discoverFromFiles(cmd.Context(), client, discoverSystem, suffix, indexPath, packageRootsPath)
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(statuses)
		},
	}
	discover.Flags().StringVar(&discoverSystem, "system", currentSystem(), "target Nix system")
	discover.Flags().StringVar(&suffix, "artifact-suffix", "", "tool publication tag suffix")
	discover.Flags().StringVar(&indexPath, "index", "", "validated frozen cache index")
	discover.Flags().StringVar(&packageRootsPath, "roots", "", "package roots JSON from flake cacheRoots")
	for _, name := range []string{"artifact-suffix", "index", "roots"} {
		if err := discover.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}

	config := serveConfig{host: defaultHost, port: defaultPort}
	serve := &cobra.Command{
		Use:   "serve",
		Short: "Serve the cache as a local Nix substituter",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			return serveCache(cmd.Context(), client, currentSystem(), config)
		},
	}
	serve.Flags().StringVar(&config.host, "host", defaultHost, "listen host (no authentication; use trusted networks only)")
	serve.Flags().IntVar(&config.port, "port", defaultPort, "listen port (0 selects an available port)")
	serve.Flags().StringVar(&config.indexPath, "index", "", "serve a frozen cache index without metadata refresh")

	var cacheURL string
	probe := &cobra.Command{
		Use:   "probe <store-path>",
		Short: "Check whether an exact store path exists in the local cache",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			hit, err := probeStorePath(cmd.Context(), http.DefaultClient, cacheURL, args[0])
			if err != nil {
				return &probeCommandError{err: err}
			}
			if !hit {
				return errProbeMiss
			}
			return nil
		},
	}
	probe.Flags().StringVar(&cacheURL, "cache", "http://127.0.0.1:37515", "local cache URL")

	publication := &cobra.Command{
		Use:   "publication <tag> <system> <out-path> <archive-path>",
		Short: "Check whether the tool artifact matches the current outputs",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newRegistryClient(artifactRepository, false)
			if err != nil {
				return &probeCommandError{err: err}
			}
			ready, err := publicationReady(cmd.Context(), client, args[0], args[1], args[2], args[3])
			if err != nil {
				return &probeCommandError{err: err}
			}
			if !ready {
				return errProbeMiss
			}
			return nil
		},
	}

	var keep int
	var packageRetainDays int
	var packageKeep int
	var dryRun bool
	var rootsPath string
	prune := &cobra.Command{
		Use:   "prune",
		Short: "Prune unreachable cache segments after history retention and a grace period",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newRegistryClient(cacheRepository, false)
			if err != nil {
				return err
			}
			roots, err := loadRoots(rootsPath)
			if err != nil {
				return err
			}
			return pruneCache(cmd.Context(), client, roots, keep, packageRetainDays, packageKeep, dryRun)
		},
	}
	prune.Flags().StringVar(&rootsPath, "roots", "", "complete current store-path roots JSON from flake gcRoots")
	_ = prune.MarkFlagRequired("roots")
	prune.Flags().IntVar(&keep, "snapshot-keep", 2, "number of most recent snapshots to keep per system")
	prune.Flags().IntVar(&packageRetainDays, "package-retain-days", 2, "within a kept snapshot, keep every segment pushed within this many days of each package's newest segment")
	prune.Flags().IntVar(&packageKeep, "package-keep", 2, "within a kept snapshot, keep at least this many newest segments per package when the day window holds fewer")
	prune.Flags().BoolVar(&dryRun, "dry-run", false, "list segments that would be deleted without deleting")

	size := &cobra.Command{
		Use:   "size",
		Short: "Print the deduplicated total size of the cache",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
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

	root.AddCommand(push, index, discover, serve, probe, publication, prune, size)
	return root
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

var errProbeMiss = errors.New("cache miss")

type probeCommandError struct{ err error }

func (err *probeCommandError) Error() string { return err.err.Error() }
func (err *probeCommandError) Unwrap() error { return err.err }
