# GnuTLS 3.8.14 为动态构建设置了 disallowedReferences = [ leancrypto ]，但在
# pkgsStatic 下静态归档无法吸收 libleancrypto.a，gnutls-dev 的 pkg-config 静态
# 依赖信息必然引用 leancrypto 导致输出检查失败。
# 在局部 producer scope 对静态目标清空 disallowedReferences，保留 withLeancrypto；
# 上游对静态目标放宽 disallowedReferences 后删除。
{ pkgsStatic, lib }:
pkgsStatic.extend (
  _: prev:
  lib.optionalAttrs prev.stdenv.hostPlatform.isStatic {
    gnutls = prev.gnutls.overrideAttrs (_: {
      disallowedReferences = [ ];
    });
  }
)
