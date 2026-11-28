# Rizin — portable resources and musl-static cross-build fixes.
#
# Why local:
#   Rizin asks Meson for a build-machine C compiler but its nixpkgs
#   derivation does not provide one for the musl cross build. Add only that
#   build-for-build compiler, plus native Python/Perl for its generators whose
#   dependency selection loses splice metadata.
#
#   Its native build-time utility needs pcre2 and softfloat wrap subprojects,
#   but Meson cannot download them in the sandbox. Populate the native wrap
#   names from the matching sources already present in the Rizin tarball.
#
#   Bundled libdemangle still uses `both_libraries()` and attempts to link an
#   unusable shared object under the static toolchain. Make that target honor
#   Meson's static default.
#
# Remove each fix when the corresponding stock dependency or derivation works.
# Remove nixpkgs' NIX_RZ_PREFIX wrapper patch to restore upstream portable paths
# and override the Meson hook's absolute install directories for bundled data.
# Bundle a static GNU assembler and select it through RZ_X86_AS from relative
# wrappers, so the default x86.as backend does not require host binutils.
# Retain this packaging independently of build fixes.
{
  lib,
  binutils,
  binutils-unwrapped,
  buildPackages,
  nativePkgs,
  rizin,
  symlinkJoin,
}:

let
  wrapper = buildPackages.writeText "rizin-assembler-wrapper.sh" ''
    #!/bin/sh
    script_path=$(readlink -f "$0")
    root="$(dirname "$script_path")/.."
    name=''${script_path##*/}
    export RZ_X86_AS="''${RZ_X86_AS-$root/libexec/rizin/as}"
    exec "$root/bin/_$name" "$@"
  '';
  portableRizin =
    (rizin.override {
      inherit (nativePkgs) perl python3;
    }).overrideAttrs
      (old: {
        depsBuildBuild = (old.depsBuildBuild or [ ]) ++ [ nativePkgs.stdenv.cc ];
        patches = builtins.filter (
          patch: !(lib.hasSuffix "librz-wrapper-support.patch" (toString patch))
        ) old.patches;
        mesonFlags = (old.mesonFlags or [ ]) ++ [
          "--bindir=bin"
          "--libdir=lib"
          "--includedir=include"
        ];
        postPatch = (old.postPatch or "") + ''
          substituteInPlace librz/arch/p/asm/asm_x86_as.c librz/arch/p/asm/asm_ppc_as.c \
            --replace-fail '"${binutils}/bin/as"' '"as"'
          substituteInPlace subprojects/libdemangle/meson.build \
            --replace-fail 'libdemangle = both_libraries(' 'libdemangle = library(' \
            --replace-fail 'libdemangle.get_static_lib()' 'libdemangle' \
            --replace-fail 'libdemangle.get_shared_lib()' 'libdemangle'
          cp -r subprojects/pcre2-10.47 subprojects/pcre2_cross_native
          cp subprojects/packagefiles/pcre2_cross_native/meson.build \
            subprojects/pcre2_cross_native/meson.build
          cp -r subprojects/softfloat subprojects/softfloat_cross_native
        '';
      });
in
symlinkJoin {
  name = "rizin-portable-${rizin.version}";
  inherit (rizin) version;
  paths = [ portableRizin ];
  postBuild = ''
    mkdir -p "$out/libexec/rizin"
    ln -s ${binutils-unwrapped}/bin/as "$out/libexec/rizin/as"
    for entry in rizin rz-asm; do
      mv "$out/bin/$entry" "$out/bin/_$entry"
      cp ${wrapper} "$out/bin/$entry"
      chmod +x "$out/bin/$entry"
    done
  '';
  meta = portableRizin.meta;
}
