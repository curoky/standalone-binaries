# Skaware scope 在正常 splicing 前解析 pkg-config，cross-static 构建误用 target 工具。
# 在 producer scope 注入 build-platform pkg-config；上游正确 splice 后删除。
{ skawarePackages, nativePkgs }:
skawarePackages.overrideScope (
  final: prev: {
    # Upstream packages access the builder through this scope argument.
    skawarePackages = final;
    buildPackage = prev.buildPackage.override { pkg-config = nativePkgs.pkg-config; };
  }
)
