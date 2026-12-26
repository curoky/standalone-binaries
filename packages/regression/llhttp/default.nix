# llhttp 9.5.0 在 x86_64 上默认启用运行时 SSE4.2 调度，在 api.c 中通过
# __builtin_cpu_supports 引用 libgcc 的 __cpu_model；Rust musl 静态链接采用
# -nodefaultlibs（仅链接 libcompiler_builtins），导致通过 libgit2 静态链接
# libllhttp.a 的 Rust 包报 undefined reference to `__cpu_model`。
# 在局部 producer scope 关闭 SSE4.2 运行时调度，回退到上游 baseline 路径；
# 上游支持无 libgcc 依赖的静态链接后删除。
{ pkgsStatic, lib }:
pkgsStatic.extend (
  _: prev:
  lib.optionalAttrs (prev.stdenv.hostPlatform.isStatic && prev.stdenv.hostPlatform.isx86_64) {
    llhttp = prev.llhttp.overrideAttrs (old: {
      postPatch = (old.postPatch or "") + ''
        substituteInPlace CMakeLists.txt \
          --replace-fail 'if(NOT MSVC AND CMAKE_SYSTEM_PROCESSOR MATCHES "^(x86_64|amd64|AMD64)$")' 'if(FALSE)'
      '';
    });
  }
)
