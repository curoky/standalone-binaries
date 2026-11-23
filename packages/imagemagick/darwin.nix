# Stock pkgsStatic ImageMagick enables FFTW on Darwin. FFTW propagates static
# OpenMP, whose current package graph reaches a broken target Python and makes
# ImageMagick fail during evaluation. FFTW is an optional acceleration feature;
# keep all image-format delegates and disable only it. shared-mime-info's
# fetchFromGitLab source also fails while Nix imports its extracted calc.sct
# fixture into the Darwin store. Keep the same verified upstream archive as a
# flat fixed-output source so stdenv extracts it inside the package build, and
# apply it to the static librsvg delegate and DjVu's native librsvg build tool.
# Earlier Meson cross files used the unrecognized "arm64" CPU family. The
# current generator emits "aarch64" but still omits "macos" subsystem and ObjC
# configuration. Keep the local cross file until removal is built and run on
# Darwin, and inject patched GLib through its ImageMagick consumers.
# HarfBuzz's HarfBust font forms its diagnostic ligature through CoreText on
# current macOS, contrary to that single test's expected output. Keep the
# OpenType assertion and all other CoreText tests.
# libheif's example-only heifio helper discovers static libtiff, whose exported
# CMake target omits its Deflate target definition. Disable TIFF only in that
# helper; ImageMagick keeps its own TIFF delegate and libheif codecs.
# Stock x265 deletes every static archive after building them, so libheif sees
# its headers but cannot enable HEIC encoding. The shared x265 correction
# preserves ImageMagick multibit archives and FFmpeg's separate 8-bit profile.
# Static fontconfig on Darwin includes locale.h but not xlocale.h, leaving
# locale_t and LC_*_MASK undefined. Add the missing include and inject the
# patched package through Cairo, Pango, librsvg, and ImageMagick so the stock
# fontconfig does not remain in the dependency graph.
# Static libraw builds its C examples with the C linker even though libraw is
# C++, leaving libc++ symbols unresolved. ImageMagick consumes only the library,
# so disable examples without removing RAW format support.
# ImageMagick's static librsvg link omits the Apple iconv archive needed by
# GLib, libxml2, and gettext. Add the archive and its final link flag without
# changing SVG support.
# Fontconfig and its minimal DejaVu font otherwise remain at build-time store
# paths. Bundle both and use a relative wrapper so text rendering survives
# relocation.
# The stock frozen paths are absolute store paths, so ImageMagick's embedded
# zero-configuration mode keeps runtime configuration after relocation. Remove
# each dependency workaround once its stock package builds; keep
# zero-configuration until stock paths are relocatable.
{
  buildPackages,
  cairo,
  dav1d,
  dejavu_fonts,
  djvulibre,
  fetchurl,
  fontconfig,
  gdk-pixbuf,
  glib,
  harfbuzz,
  imagemagick,
  libheif,
  libiconv,
  libjxl,
  liblqr1,
  libraw,
  libraqm,
  librsvg,
  makeFontsConf,
  pango,
  shared-mime-info,
  stdenv,
  writeText,
  callPackage,
}:
let
  wrapperScript = writeText "imagemagick-wrapper.sh" ''
    #!/usr/bin/env sh

    command=''${0##*/}
    script_path=$0
    case "$script_path" in
      /*) ;;
      *) script_path=$PWD/$script_path ;;
    esac
    bin_dir=''${script_path%/*}
    root=$(CDPATH= cd "$bin_dir/.." && pwd -P)

    export FONTCONFIG_FILE="$root/etc/fonts/fonts.conf"
    if [ "$command" = magick ]; then
      exec "$root/bin/_magick" "$@"
    else
      exec "$root/bin/_magick" "$command" "$@"
    fi
  '';
  replaceInput =
    pname: replacement:
    builtins.map (input: if (input.pname or null) == pname then replacement else input);
  sharedMimeInfoSource = fetchurl {
    url = "https://gitlab.freedesktop.org/api/v4/projects/xdg%2Fshared-mime-info/repository/archive.tar.gz?sha=refs%2Ftags%2F2.5.1";
    name = "shared-mime-info-2.5.1.tar.gz";
    hash = "sha256-wCXuYyFwDwsv1o/DwJZvo99k9luJDQ/K3abGSoa10xM=";
  };
  nativeSharedMimeInfo = buildPackages.shared-mime-info.overrideAttrs {
    src = sharedMimeInfoSource;
  };
  nativeLibrsvgWithArchiveSource = buildPackages.librsvg.override {
    shared-mime-info = nativeSharedMimeInfo;
  };
  staticSharedMimeInfo =
    (shared-mime-info.override {
      glib = glibWithMesonCpuFamily;
      shared-mime-info = nativeSharedMimeInfo;
    }).overrideAttrs
      {
        src = sharedMimeInfoSource;
      };
  fontconfigWithXlocale = callPackage ../regression/fontconfig { };
  cairoWithFontconfig = cairo.override {
    fontconfig = fontconfigWithXlocale;
    glib = glibWithMesonCpuFamily;
  };
  gdkPixbufWithGlib =
    (gdk-pixbuf.override {
      glib = glibWithMesonCpuFamily;
    }).overrideAttrs
      (oldAttrs: {
        nativeBuildInputs = replaceInput "glib" buildPackages.glib (oldAttrs.nativeBuildInputs or [ ]);
      });
  harfbuzzWithGlib =
    (harfbuzz.override {
      glib = glibWithMesonCpuFamily;
    }).overrideAttrs
      (oldAttrs: {
        nativeBuildInputs = replaceInput "glib" buildPackages.glib (oldAttrs.nativeBuildInputs or [ ]);
        postPatch = (oldAttrs.postPatch or "") + ''
          substituteInPlace test/shape/data/in-house/tests/harfbust.tests \
            --replace-fail '@shapers=ot,coretext' '@shapers=ot'
        '';
      });
  makeFontsConfWithFontconfig =
    args:
    makeFontsConf (
      args
      // {
        fontconfig = fontconfigWithXlocale;
      }
    );
  pangoWithFontconfig =
    (pango.override {
      cairo = cairoWithFontconfig;
      glib = glibWithMesonCpuFamily;
      harfbuzz = harfbuzzWithGlib;
      makeFontsConf = makeFontsConfWithFontconfig;
    }).overrideAttrs
      (oldAttrs: {
        mesonFlags = (oldAttrs.mesonFlags or [ ]) ++ [ "--cross-file=${aarch64MesonCpuFamily}" ];
        nativeBuildInputs = replaceInput "glib" buildPackages.glib (oldAttrs.nativeBuildInputs or [ ]);
      });
  librsvgWithArchiveSource = librsvg.override {
    cairo = cairoWithFontconfig;
    dav1d = dav1dWithMesonCpuFamily;
    gdk-pixbuf = gdkPixbufWithGlib;
    glib = glibWithMesonCpuFamily;
    pango = pangoWithFontconfig;
    shared-mime-info = staticSharedMimeInfo;
  };
  djvulibreWithArchiveSource = djvulibre.override {
    librsvg = nativeLibrsvgWithArchiveSource;
  };
  aarch64MesonCpuFamily = writeText "aarch64-cross-file.conf" ''
    [host_machine]
    cpu_family = 'aarch64'
    subsystem = 'macos'

    [binaries]
    objc = '${stdenv.cc.targetPrefix}clang'
  '';
  dav1dWithMesonCpuFamily = dav1d.overrideAttrs (oldAttrs: {
    mesonFlags = (oldAttrs.mesonFlags or [ ]) ++ [ "--cross-file=${aarch64MesonCpuFamily}" ];
  });
  glibWithMesonCpuFamily = glib.overrideAttrs (oldAttrs: {
    mesonFlags = (oldAttrs.mesonFlags or [ ]) ++ [ "--cross-file=${aarch64MesonCpuFamily}" ];
  });
  libjxlWithGdkPixbuf =
    (libjxl.override {
      gdk-pixbuf = gdkPixbufWithGlib;
    }).overrideAttrs
      (oldAttrs: {
        nativeBuildInputs = replaceInput "gdk-pixbuf" buildPackages.gdk-pixbuf (
          oldAttrs.nativeBuildInputs or [ ]
        );
      });
  libheifWithDav1d =
    (libheif.override {
      dav1d = dav1dWithMesonCpuFamily;
      gdk-pixbuf = gdkPixbufWithGlib;
      x265 = x265WithStaticLibrary;
    }).overrideAttrs
      (oldAttrs: {
        cmakeFlags = (oldAttrs.cmakeFlags or [ ]) ++ [ "-DCMAKE_DISABLE_FIND_PACKAGE_TIFF=ON" ];
        postPatch = (oldAttrs.postPatch or "") + ''
          substituteInPlace cmake/modules/FindX265.cmake \
            --replace-fail 'set(X265_PROCESS_LIBS X265_LIBRARY)' \
            'find_library(X265_LIBRARY_10BIT NAMES x265-10 HINTS ''${X265_PKGCONF_LIBRARY_DIRS})
          find_library(X265_LIBRARY_12BIT NAMES x265-12 HINTS ''${X265_PKGCONF_LIBRARY_DIRS})
          set(X265_PROCESS_LIBS X265_LIBRARY X265_LIBRARY_10BIT X265_LIBRARY_12BIT)'
        '';
      });
  x265WithStaticLibrary = callPackage ../regression/x265 { };
  liblqrWithGlib = liblqr1.override {
    glib = glibWithMesonCpuFamily;
  };
  librawWithoutExamples = libraw.overrideAttrs (oldAttrs: {
    configureFlags = (oldAttrs.configureFlags or [ ]) ++ [ "--disable-examples" ];
  });
  libraqmWithHarfbuzz = libraqm.override {
    harfbuzz = harfbuzzWithGlib;
  };
in
(imagemagick.override {
  djvulibre = djvulibreWithArchiveSource;
  fftwSupport = false;
  fontconfig = fontconfigWithXlocale;
  libheif = libheifWithDav1d;
  libjxl = libjxlWithGdkPixbuf;
  liblqr1 = liblqrWithGlib;
  libraw = librawWithoutExamples;
  libraqm = libraqmWithHarfbuzz;
  librsvg = librsvgWithArchiveSource;
  pango = pangoWithFontconfig;
}).overrideAttrs
  (oldAttrs: {
    buildInputs = (oldAttrs.buildInputs or [ ]) ++ [ libiconv ];
    configureFlags = (oldAttrs.configureFlags or [ ]) ++ [ "--enable-zero-configuration" ];
    env = (oldAttrs.env or { }) // {
      NIX_LDFLAGS = (oldAttrs.env.NIX_LDFLAGS or "") + " -liconv";
    };
    postInstall = (oldAttrs.postInstall or "") + ''
      mkdir -p "$out/etc/fonts" "$out/share/fonts"
      cp -R ${fontconfigWithXlocale.out}/etc/fonts/. "$out/etc/fonts/"
      cp -R ${fontconfigWithXlocale.out}/share/fontconfig "$out/share/"
      cp -R ${dejavu_fonts.minimal}/share/fonts/. "$out/share/fonts/"
      chmod -R u+w "$out/etc/fonts" "$out/share"
      substituteInPlace "$out/etc/fonts/fonts.conf" \
        --replace-fail '<include ignore_missing="yes">/etc/fonts/conf.d</include>' \
                       '<include ignore_missing="yes">conf.d</include>' \
        --replace-fail '<dir>${dejavu_fonts.minimal}</dir>' \
                       '<dir prefix="relative">../../share/fonts</dir>'

      mv "$out/bin/magick" "$out/bin/_magick"
      cp ${wrapperScript} "$out/bin/magick"
      chmod +x "$out/bin/magick"
    '';
  })
