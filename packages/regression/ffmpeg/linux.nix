# FFmpeg for Linux — headless static codec set.
#
# Why local:
# 1. PulseAudio is unsupported for static targets. OpenMPT also propagates
#    mpg123, which pulls PulseAudio back in, so disable both inputs.
# 2. V4L2 propagates libbpf and elfutils, while VAAPI directly uses libva;
#    those dependency chains are unsupported for static targets.
# 3. ocl-icd's static test executable links duplicate OpenCL entry points and
#    aborts its build, so OpenCL support cannot enter the FFmpeg closure.
# 4. OpenAPV and the Vulkan loader unconditionally build shared libraries with
#    the static toolchain, which fails because its startup objects are not
#    valid in a shared object.
# 5. Xvid builds a shared library even for a static target; FFmpeg retains its
#    native MPEG-4 encoder without this optional external encoder.
# 6. LAME's decoder adds an undeclared mpg123 dependency to `libmp3lame.a`.
#    Disable only the decoder; FFmpeg's MP3 encoder remains available.
# 7. SoXR enables OpenMP without exposing libgomp in its pkg-config metadata,
#    so static consumers fail to link. Build SoXR without optional OpenMP.
# 8. libssh's pkg-config metadata omits its private crypto, compression, and
#    sodium dependencies, so add them for static consumers.
# 9. SVT-AV1's LTO archive does not expose its public symbols to the static
#     linker plugin. Disable LTO while retaining the encoder itself.
# 10. x265 deletes every installed static archive even when no shared library
#     exists on a static target. Its multibit archive also references 10/12-bit
#     side archives that are not installed. Keep a self-contained 8-bit archive.
# 11. libbluray and FFmpeg both export `dec_init`; the duplicate global symbol
#     makes the fully static ffmpeg executable impossible to link.
# 12. Build only the Rubber Band library: Vamp requires a shared SDK. Use
#     header-only Boost.Test so checks don't require a shared Boost library
#     or a musl signal stack that may be smaller than the kernel minimum.
# 13. libdvdread 7.1.1's public `dvd_filesystem.h` defines `off64_t` for glibc,
#     MSVC, Apple and BSD, but omits musl when `<sys/types.h>` was included
#     earlier, breaking libdvdnav compilation. Add the musl `off_t` typedef.
#
# Restore each feature independently when its complete dependency chain builds
# as musl-static and the resulting artifact has no Nix store references.
{
  ffmpeg-headless,
  callPackage,
  lib,
  libdvdnav,
  libdvdread,
  libssh,
  rubberband,
  soxr,
  svt-av1,
}:

let
  fixedLibdvdread = libdvdread.overrideAttrs (old: {
    postPatch = (old.postPatch or "") + ''
      substituteInPlace src/dvdread/dvd_filesystem.h \
        --replace-fail '#elif defined(__APPLE__)' '#elif !defined(__GLIBC__) || defined(__APPLE__)'
    '';
  });
in
ffmpeg-headless.override {
  lame = callPackage ../lame { };
  libdvdread = fixedLibdvdread;
  libdvdnav = libdvdnav.override { libdvdread = fixedLibdvdread; };
  libssh = libssh.overrideAttrs (old: {
    postFixup = old.postFixup + ''
      substituteInPlace $dev/lib/pkgconfig/libssh.pc \
        --replace-fail "Requires.private: " \
        "Requires.private: libcrypto zlib libsodium"
    '';
  });
  rubberband =
    (rubberband.override {
      enableJri = false;
      ladspa-header = null;
      libsndfile = null;
      lv2 = null;
      vamp-plugin-sdk = null;
    }).overrideAttrs
      (old: {
        mesonFlags =
          let
            extras = [
              "ladspa"
              "lv2"
              "vamp"
              "cmdline"
            ];
          in
          lib.subtractLists (map (feature: lib.mesonEnable feature true) extras) old.mesonFlags
          ++ map (feature: lib.mesonEnable feature false) extras;
        postPatch = (old.postPatch or "") + ''
          sed -i '/^#define BOOST_TEST_DYN_LINK$/d' src/test/*.cpp
          substituteInPlace src/test/test.cpp \
            --replace-fail '#include <boost/test/unit_test.hpp>' \
              '#define BOOST_TEST_DISABLE_ALT_STACK
          #include <boost/test/included/unit_test.hpp>'
        '';
      });
  soxr = soxr.overrideAttrs (old: {
    cmakeFlags = old.cmakeFlags ++ [ "-DWITH_OPENMP=OFF" ];
  });
  svt-av1 = svt-av1.overrideAttrs (old: {
    cmakeFlags = map (
      flag: if flag == "-DSVT_AV1_LTO=ON" then "-DSVT_AV1_LTO=OFF" else flag
    ) old.cmakeFlags;
  });
  x265 = callPackage ../x265 { multibitdepthSupport = false; };
  withBluray = false;
  withOpenmpt = false;
  withOpencl = false;
  withOpenapv = false;
  withPulse = false;
  withV4l2 = false;
  withVaapi = false;
  withVulkan = false;
  withXvid = false;
}
