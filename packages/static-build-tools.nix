# 为静态包选择构建期工具；不替换 target runtime。
#
# 当前问题与修正：
# - Graphite2/Rizin 的组合 Python 环境丢失 splice metadata；rsync preBuild
#   把 target Python 路径写入测试，Darwin static Python 被标为 broken。注入 native Python。
# - Wget、Rizin 将生成工具放进 target 依赖；注入 native Perl。
# - Rizin 缺 native CC；Git LFS generator、rsync checks 与 Smartmontools
#   的 autoreconf/hostname 也需 build-platform 工具。
# - AWS-LC 的 Go symbol generator 继承 cross compiler 默认值；注入原生 Go，
#   对纯 Go 构建工具禁用 CGO，避免 SSL test runner 混用 native runtime 与 target CC。
# - Skaware scope 在正常 splicing 前解析 pkg-config；在 scope 内注入 native 工具。
# - Go compiler 的三项资源 patch 将 tzdata/MIME/IANA store 路径嵌入 consumer；
#   仅移除这些 patch，保留其余 compiler 行为。
#
# 仅在 static target scope 应用，避免 extend 同时修改 buildPackages。
# 上游正确选择 build tools 后逐项删除对应 override；Go override 在资源查找恢复
# 标准路径后删除。保留 target Python/Perl 及其 package set 的静态语义。
{
  goBuildPkgs,
  lib,
  nativePkgs,
}:
_: prev:
let
  useNativeBuildTools = name: tools: {
    "${name}" = prev.${name}.override tools;
  };
  withoutNixDataPathPatches =
    go:
    go.overrideAttrs (oldAttrs: {
      patches = builtins.filter (
        patch:
        let
          name = builtins.baseNameOf (toString patch);
        in
        !(lib.hasInfix "-iana-etc-" name || lib.hasInfix "-mailcap-" name || lib.hasInfix "-tzdata-" name)
      ) oldAttrs.patches;
    });
  usePortableGoBuilder =
    builder: compiler:
    lib.optionalAttrs (builtins.hasAttr builder prev && builtins.hasAttr compiler goBuildPkgs) {
      "${builder}" = prev.${builder}.override {
        go = withoutNixDataPathPatches goBuildPkgs.${compiler};
      };
    };
in
lib.optionalAttrs prev.stdenv.hostPlatform.isStatic (
  lib.optionalAttrs prev.stdenv.hostPlatform.isLinux (
    usePortableGoBuilder "buildGoModule" "go"
    // usePortableGoBuilder "buildGoLatestModule" "go_latest"
    // usePortableGoBuilder "buildGo123Module" "go_1_23"
    // usePortableGoBuilder "buildGo125Module" "go_1_25"
    // usePortableGoBuilder "buildGo126Module" "go_1_26"
    // usePortableGoBuilder "buildGo127Module" "go_1_27"
  )
  // lib.optionalAttrs (prev ? graphite2) (
    useNativeBuildTools "graphite2" { python3 = nativePkgs.python3; }
  )
  // lib.optionalAttrs (prev ? aws-lc) {
    aws-lc = import ./regression/aws-lc {
      aws-lc = prev.aws-lc;
      go = nativePkgs.go;
      buildGoModule =
        if prev.stdenv.hostPlatform.isDarwin then nativePkgs.buildGoModule else prev.buildGoModule;
    };
  }
  // lib.optionalAttrs (prev.stdenv.hostPlatform.isLinux && prev ? rizin) {
    rizin =
      (prev.rizin.override {
        perl = nativePkgs.perl;
        python3 = nativePkgs.python3;
      }).overrideAttrs
        (old: {
          depsBuildBuild = (old.depsBuildBuild or [ ]) ++ [ nativePkgs.stdenv.cc ];
        });
  }
  // lib.optionalAttrs (prev.stdenv.hostPlatform.isLinux && prev ? git-lfs) {
    git-lfs = import ./regression/git-lfs {
      inherit lib;
      git-lfs = prev.git-lfs;
      nativeGo = nativePkgs.go;
    };
  }
  // lib.optionalAttrs (prev.stdenv.hostPlatform.isLinux && prev ? skawarePackages) {
    skawarePackages = prev.skawarePackages.overrideScope (
      _: skawarePrev: {
        buildPackage = skawarePrev.buildPackage.override {
          pkg-config = nativePkgs.pkg-config;
        };
      }
    );
  }
  // lib.optionalAttrs (prev.stdenv.hostPlatform.isDarwin && prev ? rsync) {
    # partial-protected-regular-retry-policy calls unprefixed cc -dynamiclib;
    # the static target compiler does not provide cc in the check PATH.
    # Remove when stock declares its build-platform check compiler.
    rsync = (prev.rsync.override { python3 = nativePkgs.python3; }).overrideAttrs (old: {
      nativeCheckInputs = (old.nativeCheckInputs or [ ]) ++ [ nativePkgs.stdenv.cc ];
    });
  }
  // lib.optionalAttrs (prev.stdenv.hostPlatform.isDarwin && prev ? smartmontools) (
    useNativeBuildTools "smartmontools" {
      inherit (nativePkgs) autoreconfHook hostname;
    }
  )
  // lib.optionalAttrs (prev.stdenv.hostPlatform.isDarwin && prev ? wget) (
    useNativeBuildTools "wget" { perlPackages = nativePkgs.perlPackages; }
  )
)
