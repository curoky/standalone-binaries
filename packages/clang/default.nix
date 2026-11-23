# Clang 21+ 的 nixpkgs derivation 将 CLANG_RESOURCE_DIR 编成 lib output 的
# 绝对 store 路径，搬迁后 compiler 与 clang-tidy 等 helper 找不到 builtin
# headers。移除该参数，恢复 LLVM 按 executable 相对定位资源的默认实现。
# 上游不再写入绝对资源路径后删除 override；out/lib 合并保留完整工具和资源。
{
  lib,
  llvmPackages,
  symlinkJoin,
}:
let
  clang = llvmPackages.clang-unwrapped.overrideAttrs (old: {
    cmakeFlags = builtins.filter (flag: !(lib.hasPrefix "-DCLANG_RESOURCE_DIR" flag)) old.cmakeFlags;
  });
in
symlinkJoin {
  name = "clang-portable-${clang.version}";
  inherit (clang) version;
  paths = [
    clang.out
    clang.lib
  ];
  meta = removeAttrs clang.meta [ "outputsToInstall" ];
}
