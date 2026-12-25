# codex — musl-static CLI-only build.
#
# Why local:
# 1. Stock builds both the CLI and code-mode host. Only code-mode host depends
#    on V8, but denoland publishes no musl `librusty_v8` archive, so the full
#    derivation cannot fetch or link that target. Build only `codex-cli` and
#    replace the now-unused V8 sources with empty inputs.
# 2. Bindgen needs a build-platform shared libclang. Keep LIBCLANG_PATH pointed
#    at the native library; stock Clang inputs no longer need overrides.
# 3. Stock daemon-layout patch and `postInstall` package rg/bwrap/ps through
#    absolute store paths. The CLI uses PATH helpers; omit daemon packaging
#    and its patch so unused stock Ripgrep does not block the CLI build.
# 4. The CLI's onig_sys, tikv-jemalloc-sys and aws-lc-sys crates need system
#    libraries under the Cargo hook's no-vendoring policy.
#
# Regress these independently when upstream can build the full musl CLI output
# without V8 archives, missing build tools/libraries or store-path packaging.
{
  lib,
  codex,
  emptyFile,
  oniguruma,
  rust-jemalloc-sys,
  aws-lc,
  buildPackages,
}:

(codex.override {
  librusty_v8 = emptyFile;
  librusty_v8_src_binding = emptyFile;
}).overrideAttrs
  (old: {
    patches = builtins.filter (
      patch: !(lib.hasSuffix "nix-package-layout.patch" (toString patch))
    ) old.patches;
    cargoBuildFlags = [
      "--package"
      "codex-cli"
    ];
    cargoCheckFlags = [
      "--package"
      "codex-cli"
    ];

    buildInputs = old.buildInputs ++ [
      oniguruma
      rust-jemalloc-sys
      aws-lc
    ];

    env =
      builtins.removeAttrs (old.env or { }) [
        "RUSTY_V8_ARCHIVE"
        "RUSTY_V8_SRC_BINDING_PATH"
      ]
      // {
        # The inherited value references target static libclang; bindgen loads
        # the build-platform shared library into its own process.
        LIBCLANG_PATH = "${lib.getLib buildPackages.libclang}/lib";
      };

    postInstall = "";
  })
