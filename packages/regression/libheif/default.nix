# libheif — static CLI build without gdk-pixbuf loader or broken static rav1e.
#
# Why local:
# 1. Stock pkgsStatic.rav1e fails in cargo cinstall because it tries to install
#    a nonexistent librav1e.so on static musl targets, and stock libheif leaves
#    WITH_RAV1E=OFF in CMake anyway (AV1 encode/decode is provided by libaom).
# 2. Stock pkgsStatic.x265 deletes all static archives in postInstall, leaving
#    libheif without HEVC encoding; reuse packages/regression/x265 and teach
#    FindX265.cmake to link its 10/12-bit archives (plus libnuma on Linux).
# 3. Stock libheif builds shared libraries, enables dlopen plugin loading
#    (embedding a Nix-store PLUGIN_DIRECTORY), and builds a shared gdk-pixbuf
#    loader module; disable shared libs, plugin loading, and gdk-pixbuf for
#    relocatable static CLI binaries.
#
# Remove when stock pkgsStatic.rav1e, pkgsStatic.x265, and pkgsStatic.libheif
# build static standalone CLI tools with HEVC/AV1 support and no Nix-store
# plugin path or shared gdk-pixbuf module.
{
  lib,
  callPackage,
  libheif,
}:
let
  x265WithStaticLibrary = callPackage ../x265 { };
  dropGdkPixbuf = builtins.filter (p: (p.pname or "") != "gdk-pixbuf");
in
(libheif.override {
  x265 = x265WithStaticLibrary;
  rav1e = null;
}).overrideAttrs
  (old: {
    cmakeFlags = (old.cmakeFlags or [ ]) ++ [
      (lib.cmakeBool "BUILD_SHARED_LIBS" false)
      (lib.cmakeBool "ENABLE_PLUGIN_LOADING" false)
      (lib.cmakeBool "WITH_GDK_PIXBUF" false)
    ];

    nativeBuildInputs = dropGdkPixbuf (old.nativeBuildInputs or [ ]);
    buildInputs = dropGdkPixbuf (old.buildInputs or [ ]);
    propagatedBuildInputs = dropGdkPixbuf (old.propagatedBuildInputs or [ ]);
    env = builtins.removeAttrs (old.env or { }) [
      "PKG_CONFIG_GDK_PIXBUF_2_0_GDK_PIXBUF_MODULEDIR"
    ];

    postPatch = (old.postPatch or "") + ''
      substituteInPlace cmake/modules/FindX265.cmake \
        --replace-fail 'set(X265_PROCESS_LIBS X265_LIBRARY)' \
        'find_library(X265_LIBRARY_10BIT NAMES x265-10 HINTS ''${X265_PKGCONF_LIBRARY_DIRS})
      find_library(X265_LIBRARY_12BIT NAMES x265-12 HINTS ''${X265_PKGCONF_LIBRARY_DIRS})
      find_library(X265_LIBRARY_NUMA NAMES numa)
      set(X265_PROCESS_LIBS X265_LIBRARY X265_LIBRARY_10BIT X265_LIBRARY_12BIT)
      if(X265_LIBRARY_NUMA)
        list(APPEND X265_PROCESS_LIBS X265_LIBRARY_NUMA)
      endif()'
    '';
  })
