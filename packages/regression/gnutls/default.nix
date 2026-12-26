# GnuTLS 3.8.14 为动态构建设置了 disallowedReferences = [ leancrypto ]，但在
# pkgsStatic 下静态归档无法吸收 libleancrypto.a，gnutls-dev 的 pkg-config 静态
# 依赖信息必然引用 leancrypto 导致输出检查失败。
# 同时 leancrypto 1.9.1 在 meson.build 中硬编码启用 -flto=auto 与
# -ffat-lto-objects，GnuTLS 以 -fanalyzer 并行链接多个静态工具时，每个
# lto1-wpa 进程会占用约 8.6 GiB 内存，4 并发峰值超 33 GiB 导致 16 GiB CI
# runner OOM。
# 在局部 producer scope 对静态目标禁用 leancrypto LTO 并清空 GnuTLS 的
# disallowedReferences，保留 withLeancrypto；上游对静态目标移除 leancrypto
# LTO 并放宽 disallowedReferences 后删除。
{ pkgsStatic, lib }:
pkgsStatic.extend (
  _: prev:
  lib.optionalAttrs prev.stdenv.hostPlatform.isStatic {
    leancrypto = prev.leancrypto.overrideAttrs (old: {
      postPatch = (old.postPatch or "") + ''
        substituteInPlace meson.build \
          --replace-fail "if (cc.has_argument('-flto') and" "if (false and" \
          --replace-fail "if (cc.has_argument('-ffat-lto-objects') and" "if (false and"
      '';
    });
    gnutls = prev.gnutls.overrideAttrs (_: {
      disallowedReferences = [ ];
    });
  }
)
