# Atuin 的 SQLx proc macro 在 build 平台加载 SQLite/OpenSSL；stock cross
# derivation 将 target musl 库用于 proc macro，且遗漏 native zlib。为 host
# pkg-config 单独选择 build-platform 库，保留 target 静态依赖与全部检查。
# Atuin 的 Luau 依赖还链接非 PIC 的静态 libstdc++，Rust 默认 static-PIE
# 无法链接它；musl target 和 doctest 使用 static relocation。上游正确区分
# SQLx host/target 库并支持静态 C++ 链接后逐项删除。
# Cargo hook 按构建并发设置测试线程，SQLite 并行用例使性能/deadlock 断言
# 超时；显式限制 harness 并发，保留测试内部并发、全部用例和原时间限制。
{
  lib,
  atuin,
  nativePkgs,
}:
atuin.overrideAttrs (old: {
  nativeBuildInputs = old.nativeBuildInputs ++ [
    nativePkgs.pkg-config
    nativePkgs.sqlite
    nativePkgs.openssl
    nativePkgs.zlib
  ];
  env = (old.env or { }) // {
    HOST_PKG_CONFIG = lib.getExe nativePkgs.pkg-config;
    CARGO_TARGET_X86_64_UNKNOWN_LINUX_MUSL_RUSTFLAGS = "-C relocation-model=static";
    RUSTDOCFLAGS = "-C relocation-model=static";
  };
  checkFlags = (old.checkFlags or [ ]) ++ [ "--test-threads=4" ];
})
