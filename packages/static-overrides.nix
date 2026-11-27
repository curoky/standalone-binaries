# 静态 package set 的公共修正入口；包选择与实现由 packages 维护。
# 构建工具选择在 static-build-tools，包级修正及删除条件在 regression。
# 各项限制为对应 static target，避免修改 buildPackages。
{
  goBuildPkgs,
  lib,
  nativePkgs,
}:
final: prev:
(import ./static-build-tools.nix {
  inherit goBuildPkgs lib nativePkgs;
} final prev)
// lib.optionalAttrs (prev.stdenv.hostPlatform.isDarwin && prev.stdenv.hostPlatform.isStatic) {
  haskellPackages = import ./regression/haskell-static-compiler {
    haskellPackages = prev.haskellPackages;
  };
  tzdata = import ./regression/tzdata { tzdata = prev.tzdata; };
}
