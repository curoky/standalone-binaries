# Linux static Go builders 的 compiler 会将 tzdata/MIME/IANA store 路径嵌入 consumer。
# 统一选择移除这三项 patch 的 build-platform Go，保留其余 compiler 行为。
# 仅修改 static target scope，避免 extend 同时修改 buildPackages。
# 上游 compiler 恢复标准资源查找路径后删除；包专属工具选择由对应包维护。
{
  goBuildPkgs,
  lib,
}:
_: prev:
let
  withoutNixDataPathPatches = go: import ./regression/go-build-tool { inherit lib go; };
  usePortableGoBuilder =
    builder: compiler:
    lib.optionalAttrs (builtins.hasAttr builder prev && builtins.hasAttr compiler goBuildPkgs) {
      "${builder}" = prev.${builder}.override {
        go = withoutNixDataPathPatches goBuildPkgs.${compiler};
      };
    };
in
lib.optionalAttrs (prev.stdenv.hostPlatform.isStatic && prev.stdenv.hostPlatform.isLinux) (
  usePortableGoBuilder "buildGoModule" "go"
  // usePortableGoBuilder "buildGoLatestModule" "go_latest"
  // usePortableGoBuilder "buildGo123Module" "go_1_23"
  // usePortableGoBuilder "buildGo125Module" "go_1_25"
  // usePortableGoBuilder "buildGo126Module" "go_1_26"
  // usePortableGoBuilder "buildGo127Module" "go_1_27"
)
