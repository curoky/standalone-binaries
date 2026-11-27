# 仅缓存选定的中间输出，不生成 standalone 目录或发布归档。
# 每项是一个 derivation output；复用消费方的 package set，确保 store path 相同。
{ system, envs }:
if
  builtins.elem system [
    "x86_64-linux"
    "aarch64-linux"
  ]
then
  {
    ghc = envs.unstable.pkgsStatic.haskellPackages.ghc.out;
  }
else
  { }
