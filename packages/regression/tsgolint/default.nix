# nixpkgs still ships tsgolint 7.0.2006, but the packaged oxlint requires
# oxlint-tsgolint >= 7.0.2008: older versions panic on rules and options that
# oxlint sends for type-aware linting. Use the version oxlint locks upstream.
# Remove when stock tsgolint satisfies the packaged oxlint's requirement.
{ tsgolint, fetchFromGitHub }:
tsgolint.overrideAttrs (
  finalAttrs: old: {
    version = "7.0.2008";
    src = fetchFromGitHub {
      owner = "oxc-project";
      repo = "tsgolint";
      tag = "v${finalAttrs.version}";
      hash = "sha256-RdQirmCLPYpALsnrbprS4t/D/9dhsg6nUEjxkvCSmCc=";
      fetchSubmodules = true;
    };
    patches = old.patches ++ [
      (finalAttrs.src + "/patches/0007-perf-batch-selected-file-declaration-diagnostics.patch")
    ];
  }
)
