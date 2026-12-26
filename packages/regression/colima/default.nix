# Colima for macOS — drop upstream postInstall PATH wrapper.
#
# Why local:
# 1. Upstream nixpkgs wraps `$out/bin/colima` with a PATH containing
#    `lima-full`, `qemu`, `docker`, and `krunkit`.
# 2. On `aarch64-darwin`, `krunkit` pulls in `libkrun-efi` -> `rutabaga_gfx`
#    -> `gfxstream` 0.1.2, which fails to compile `MacNative.m` under the
#    current nixpkgs-unstable Clang / Apple SDK toolchain.
# 3. `cmd/artifact/normalize.go` already restores `.colima-wrapped` back to
#    `bin/colima` and discards the upstream PATH wrapper anyway; runtime
#    dependencies are installed separately and resolved from ambient PATH.
# 4. Override `postInstall` to keep only shell completions so the unused
#    wrapper dependencies do not enter the build closure.
#
# Remove this override and move `colima` back to `packages/upstream.nix`
# (`isStatic = false`) once stock `pkgs.colima` (including `krunkit` /
# `gfxstream`) builds cleanly on `aarch64-darwin` and passes the full artifact
# flow.
{
  colima,
}:

colima.overrideAttrs (_: {
  postInstall = ''
    installShellCompletion --cmd colima \
      --bash <($out/bin/colima completion bash) \
      --fish <($out/bin/colima completion fish) \
      --zsh <($out/bin/colima completion zsh)
  '';
})
