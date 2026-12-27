# libavif — static CLI build without gdk-pixbuf loader.
#
# Why local:
# 1. Stock pkgsStatic.libyuv unconditionally builds and installs libyuv.so /
#    libyuv.dylib, failing under Linux musl static linking and exposing a
#    shared library to CMake on Darwin.
# 2. Stock libavif hardcodes -DBUILD_SHARED_LIBS=ON and enables the
#    gdk-pixbuf dynamic loader plugin (plus a Nix-store thumbnailer wrapper),
#    and its postFixup patches libavif-config.cmake which is not installed when
#    BUILD_SHARED_LIBS=OFF.
# 3. On Darwin, CMake's FindLibXml2 links static libxml2.a without propagating
#    its private -liconv dependency, leaving _iconv* symbols unresolved.
#
# Remove when stock pkgsStatic.libyuv builds statically without a shared target
# and stock pkgsStatic.libavif builds static standalone CLI apps without
# gdk-pixbuf, Nix-store wrappers, or missing static libxml2 iconv linkage.
{
  lib,
  stdenv,
  libavif,
  libyuv,
}:
let
  staticLibyuv = libyuv.overrideAttrs (old: {
    postPatch = (old.postPatch or "") + ''
            substituteInPlace CMakeLists.txt \
              --replace-fail 'add_library( ''${ly_lib_shared} SHARED ''${ly_lib_parts})' 'if(BUILD_SHARED_LIBS)
      add_library( ''${ly_lib_shared} SHARED ''${ly_lib_parts})' \
              --replace-fail 'if(WIN32)
        set_target_properties( ''${ly_lib_shared} PROPERTIES IMPORT_PREFIX "lib" )
      endif()' 'if(WIN32)
        set_target_properties( ''${ly_lib_shared} PROPERTIES IMPORT_PREFIX "lib" )
      endif()
      endif()' \
              --replace-fail 'target_link_libraries( ''${ly_lib_shared} ''${JPEG_LIBRARY} )' 'if(TARGET ''${ly_lib_shared})
        target_link_libraries( ''${ly_lib_shared} ''${JPEG_LIBRARY} )
      endif()' \
              --replace-fail 'install ( TARGETS ''${ly_lib_shared} LIBRARY DESTINATION lib RUNTIME DESTINATION bin ARCHIVE DESTINATION lib )' 'if(TARGET ''${ly_lib_shared})
        install ( TARGETS ''${ly_lib_shared} LIBRARY DESTINATION lib RUNTIME DESTINATION bin ARCHIVE DESTINATION lib )
      endif()'
    '';

    cmakeFlags = (old.cmakeFlags or [ ]) ++ [
      (lib.cmakeBool "BUILD_SHARED_LIBS" false)
    ];
  });

  dropGdkPixbuf = builtins.filter (p: (p.pname or "") != "gdk-pixbuf");
in
(libavif.override {
  libyuv = staticLibyuv;
}).overrideAttrs
  (old: {
    cmakeFlags =
      builtins.filter (
        flag:
        !builtins.elem flag [
          "-DBUILD_SHARED_LIBS=ON"
          "-DAVIF_BUILD_GDK_PIXBUF=ON"
        ]
      ) (old.cmakeFlags or [ ])
      ++ [
        (lib.cmakeBool "BUILD_SHARED_LIBS" false)
        (lib.cmakeBool "AVIF_BUILD_GDK_PIXBUF" false)
      ];

    nativeBuildInputs = dropGdkPixbuf (old.nativeBuildInputs or [ ]);
    buildInputs = dropGdkPixbuf (old.buildInputs or [ ]);
    propagatedBuildInputs = dropGdkPixbuf (old.propagatedBuildInputs or [ ]);
    env =
      builtins.removeAttrs (old.env or { }) [
        "PKG_CONFIG_GDK_PIXBUF_2_0_GDK_PIXBUF_MODULEDIR"
      ]
      // lib.optionalAttrs stdenv.hostPlatform.isDarwin {
        NIX_LDFLAGS = lib.concatStringsSep " " (
          lib.filter (s: s != "") [
            (old.env.NIX_LDFLAGS or "")
            "-liconv"
          ]
        );
      };

    postInstall = "";
    postFixup = "";
  })
