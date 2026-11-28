# Graphite2 的组合 Python 环境丢失 splice metadata，误用 target interpreter；
# Darwin static Python 还被标为 broken。仅为 build-only Python 注入 native 包。
# 上游正确选择 build-platform Python 后删除，保留 target 库的静态构建。
# 消费方选择此局部 scope，覆盖 HarfBuzz 等传递依赖；不修改 buildPackages。
{ pkgsStatic, nativePkgs }:
pkgsStatic.extend (
  _: prev:
  nativePkgs.lib.optionalAttrs prev.stdenv.hostPlatform.isStatic {
    graphite2 = prev.graphite2.override { python3 = nativePkgs.python3; };
  }
)
