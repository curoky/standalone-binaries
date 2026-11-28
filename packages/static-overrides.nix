# 公共 Go/Haskell builder 与 Darwin tzdata 接线；其余 producer 使用消费方局部 scope。
# 各项限制为对应 static target，避免修改 buildPackages。
{
  goBuildPkgs,
  lib,
}:
final: prev:
(import ./static-build-tools.nix {
  inherit goBuildPkgs lib;
} final prev)
// lib.optionalAttrs (prev.stdenv.hostPlatform.isDarwin && prev.stdenv.hostPlatform.isStatic) {
  haskellPackages = import ./regression/haskell-static-compiler {
    haskellPackages = prev.haskellPackages;
  };
  tzdata = import ./regression/tzdata { tzdata = prev.tzdata; };
}
