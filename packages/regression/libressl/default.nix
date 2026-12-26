# LibreSSL 的 explicit_bzero 单测按 SIGSTKSZ 分配 sigaltstack；musl 的 SIGSTKSZ
# 为静态常量 2048，在启用 AVX-512 的 x86_64 宿主内核上小于最小信号栈要求导致
# sigaltstack 中止。
# 仅放大测试信号栈，保留全部 CTest 检查；上游按内核最小栈或更大缓冲分配后删除。
{ pkgsStatic, lib }:
pkgsStatic.extend (
  _: prev:
  lib.optionalAttrs (prev.stdenv.hostPlatform.isStatic && prev.stdenv.hostPlatform.isMusl) {
    libressl = prev.libressl.overrideAttrs (old: {
      postPatch = (old.postPatch or "") + ''
        substituteInPlace tests/explicit_bzero.c \
          --replace-fail '#define ALTSTACK_SIZE (SIGSTKSZ + SECRETBYTES)' '#define ALTSTACK_SIZE (SIGSTKSZ + 65536 + SECRETBYTES)'
      '';
    });
  }
)
