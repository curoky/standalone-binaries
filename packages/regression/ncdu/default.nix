# ncdu — static build fixes for Zig cross-musl Linux and pkgsStatic Darwin.
#
# Why local:
# 1. On Linux musl cross-static sets (pkgsCross.musl64.pkgsStatic and
#    pkgsCross.aarch64-multiplatform-musl.pkgsStatic), nixpkgs's zig setup hook
#    does not pass -Dtarget=<cpu>-linux-musl, so `zig build` falls back to the
#    glibc build-host target (`native-native`) and emits glibc-only symbols
#    (`open64`, `lseek64`, `mmap64`, `getrlimit64`, `arc4random_buf`, etc.)
#    that fail to link under musl.
# 2. On aarch64-darwin pkgsStatic, `ncdu` calls `zig.fetchDeps` on the spliced
#    target `zig_0_17`, pulling in static `zig` -> static `llvm` -> broken
#    `python3`. Inject build-platform `nativePkgs.zig_0_17` instead.
#
# Remove when nixpkgs's zig hook passes the target triple for cross-musl builds
# and stock `pkgsStatic.ncdu` on Darwin uses a build-platform `zig_0_17` without
# evaluating static Zig/LLVM.
{
  stdenv,
  ncdu,
  nativePkgs,
}:
let
  hp = stdenv.hostPlatform;
in
if hp.isDarwin then
  ncdu.override { zig_0_17 = nativePkgs.zig_0_17; }
else if hp.isLinux && hp.isMusl then
  ncdu.overrideAttrs (old: {
    zigBuildFlags = (old.zigBuildFlags or [ ]) ++ [
      "-Dtarget=${hp.parsed.cpu.name}-${hp.parsed.kernel.name}-${hp.parsed.abi.name}"
    ];
  })
else
  ncdu
