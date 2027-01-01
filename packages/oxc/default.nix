# oxlint / oxfmt — upstream's pure Rust CLIs instead of the npm CLIs.
#
# Why local:
# nixpkgs builds the npm distribution: a Node.js wrapper around a N-API addon.
# This product ships the Rust executables that upstream also publishes for its
# GitHub releases, so they need neither Node.js nor the Nix store at runtime.
# JS plugins (oxlint) and the bundled Prettier languages (oxfmt) are only
# available in the npm CLIs.
#
# This is an intentional product configuration, not a build workaround.
# Version, source and vendored crates follow the nixpkgs package.
{
  rustPlatform,
  cmake,
  versionCheckHook,
  upstream,
  nativeCheckInputs ? [ ],
}:
rustPlatform.buildRustPackage {
  inherit (upstream)
    pname
    version
    src
    cargoDeps
    ;

  __structuredAttrs = true;

  # mimalloc's Cargo build script invokes CMake.
  nativeBuildInputs = [ cmake ];
  dontUseCmakeConfigure = true;

  env.OXC_VERSION = upstream.version;

  buildNoDefaultFeatures = true;
  buildFeatures = [ "allocator" ];
  cargoBuildFlags = [
    "--package=${upstream.pname}"
    "--bin=${upstream.pname}"
  ];
  cargoTestFlags = [ "--package=${upstream.pname}" ];
  # Match upstream's test profile and avoid a second fat-LTO build.
  checkType = "debug";
  # Tests expect to run inside a git checkout.
  preCheck = "mkdir .git";
  inherit nativeCheckInputs;

  nativeInstallCheckInputs = [ versionCheckHook ];
  doInstallCheck = true;

  meta = removeAttrs upstream.meta [ "platforms" ];
}
