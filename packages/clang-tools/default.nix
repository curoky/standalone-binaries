# clang-tools — versioned clang-format and clang-tidy outputs.
#
# Why local:
# 1. The nixpkgs LLVM package publishes the complete compiler and tool suite,
#    while this product exposes only `clang-format-<major>` and
#    `clang-tidy-<major>` for each selected major.
# 2. Rebuild clang with size-oriented flags, section garbage collection and
#    mold, then copy only the requested executables into the final output.
# 3. The version is supplied by the caller and included in the executable names
#    so multiple LLVM majors can coexist without inheriting the moving default
#    toolchain or overwriting each other's executables.
# 4. clang-tidy parses real translation units and needs clang's builtin headers,
#    so they ship at the executable-relative resource path.
#
# This is intentional output shaping, not an upstream build workaround, except
# for CLANG_RESOURCE_DIR: nixpkgs compiles in the absolute store path of the
# `lib` output, which breaks builtin header lookup after relocation. Stop
# filtering the flag once nixpkgs no longer sets an absolute path.
{
  lib,
  stdenv,
  mold,
}:
{
  llvmPackages,
  version,
}:
let
  clang = llvmPackages.clang-unwrapped.overrideAttrs (oldAttrs: {
    nativeBuildInputs = (oldAttrs.nativeBuildInputs or [ ]) ++ [ mold ];
    env = {
      NIX_CFLAGS_COMPILE =
        (oldAttrs.NIX_CFLAGS_COMPILE or "") + " -g0 -ffunction-sections -fdata-sections";
      NIX_LDFLAGS = (oldAttrs.NIX_LDFLAGS or "") + " --gc-sections -s";
    };

    cmakeFlags =
      builtins.filter (flag: !(lib.hasPrefix "-DCLANG_RESOURCE_DIR" flag)) (oldAttrs.cmakeFlags or [ ])
      ++ [
        "-DCMAKE_BUILD_TYPE=MinSizeRel"
        "-DLLVM_USE_LINKER=mold"
      ];
  });
  major = lib.versions.major version;
in
stdenv.mkDerivation {
  pname = "clang-tools";
  inherit version;

  unpackPhase = ":";
  buildPhase = ":";

  installPhase = ''
    mkdir -p $out/bin $out/lib/clang/${major}
    for tool in clang-format clang-tidy; do
      cp ${clang}/bin/$tool $out/bin/$tool-${major}
    done
    cp -r ${clang}/lib/clang/${major}/include $out/lib/clang/${major}/
  '';
}
