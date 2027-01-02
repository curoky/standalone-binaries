# jbig2enc — static CLI build without Python script or broken Leptonica probe.
#
# Why local:
# 1. Stock nixpkgs jbig2enc adds target `python3` to `buildInputs` only for the
#    auxiliary `jbig2topdf.py` script. Under `pkgsStatic`, that breaks
#    `aarch64-darwin` evaluation (broken static Python) and pulls a full static
#    Python build into Linux targets while leaving a Python script in `bin/`.
# 2. Upstream `configure.ac` probes `-lleptonica` with `AC_CHECK_LIB` before
#    `PKG_CHECK_MODULES` and without `lept`'s static transitive libraries, so
#    static configure fails to detect Leptonica and static linking misses its
#    image codec dependencies.
#
# Remove when stock `pkgsStatic.jbig2enc` builds without target `python3` /
# `jbig2topdf.py` and links static `leptonica` via `pkg-config --static`.
{
  jbig2enc,
}:
(jbig2enc.override {
  python3 = null;
}).overrideAttrs
  (old: {
    preConfigure = (old.preConfigure or "") + ''
      export LIBS="$("''${PKG_CONFIG:-pkg-config}" --static --libs lept) ''${LIBS:-}"
    '';

    postInstall = (old.postInstall or "") + ''
      rm -f "$out/bin/jbig2topdf.py"
    '';
  })
