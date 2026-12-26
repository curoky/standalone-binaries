# rumdl's LSP code-block tests (tests/support/native_tool.rs) invoke host rustc
# without an explicit linker to compile a test fixture, which looks for an
# unprefixed `cc`. Under pkgsCross musl static sets only the target-prefixed
# compiler is on PATH, and adding buildPackages.stdenv.cc to nativeCheckInputs
# leaks its cc-wrapper setup hook into proc-macro/build-script linking.
# Expose build-platform cc on PATH during checkPhase only; remove when stock
# cross-musl pkgsStatic.rumdl passes checkPhase directly.
{
  rumdl,
  buildPackages,
}:
rumdl.overrideAttrs (old: {
  preCheck = (old.preCheck or "") + ''
    export PATH="$PATH:${buildPackages.stdenv.cc}/bin"
  '';
})
