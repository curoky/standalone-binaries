# libjxl — static CLI build without gdk-pixbuf plugin and with static Brotli link order fixed.
#
# Why local:
# 1. Stock libjxl enables gdk-pixbuf plugin loading (enablePlugins = true),
#    which builds a shared module libpixbufloader-jxl.so that fails to link
#    under static musl and installs a Nix-store thumbnailer wrapper on Darwin.
#    Even with enablePlugins = false, stock libjxl keeps gdk-pixbuf in
#    nativeBuildInputs/buildInputs.
# 2. lib/jxl.cmake appends brotlienc after JPEGXL_DEC_INTERNAL_LIBS (which ends
#    with brotlicommon), causing undefined brotlicommon symbol errors when
#    linking static archives (e.g. encode_oneshot) with GNU ld.
#
# Remove when stock pkgsStatic.libjxl builds static standalone CLI tools
# without gdk-pixbuf shared plugins or static Brotli archive link-order errors.
{
  libjxl,
}:
let
  dropGdkPixbuf = builtins.filter (p: (p.pname or "") != "gdk-pixbuf");
in
(libjxl.override {
  enablePlugins = false;
}).overrideAttrs
  (old: {
    nativeBuildInputs = dropGdkPixbuf (old.nativeBuildInputs or [ ]);
    buildInputs = dropGdkPixbuf (old.buildInputs or [ ]);
    propagatedBuildInputs = dropGdkPixbuf (old.propagatedBuildInputs or [ ]);

    postPatch = (old.postPatch or "") + ''
      substituteInPlace lib/jxl.cmake \
        --replace-fail $'set(JPEGXL_INTERNAL_LIBS\n  ''${JPEGXL_DEC_INTERNAL_LIBS}\n  brotlienc\n)' \
          $'set(JPEGXL_INTERNAL_LIBS\n  brotlienc\n  ''${JPEGXL_DEC_INTERNAL_LIBS}\n)'
    '';
  })
