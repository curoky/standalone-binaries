# 仅缓存选定的中间输出，不生成 standalone 目录或发布归档。
# 每项是一个 derivation output；复用消费方的 package set，确保 store path 相同。
{ envs, system }:
let
  pkgsStatic = envs.unstable.pkgsStatic;
  nativeGo = pkgsStatic.buildPackages.go;
  go =
    if system == "x86_64-linux" then
      import ./regression/go-build-tool {
        inherit (envs.unstable.pkgs) lib;
        go = nativeGo;
      }
    else
      nativeGo;
in
{
  ghc = pkgsStatic.haskellPackages.ghc.out;
  go = go.out;
}
