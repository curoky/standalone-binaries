# SQLx proc macro 使用 build-platform SQLite/OpenSSL，在 Linux 还需 zlib。
# Cargo 的目标 pkg-config 必须显式指向 Nix 的 target wrapper。
# 通过 pkg-config 探测 SQLite 时 libsqlite3-sys 不传递 include 路径，smolqlite 需要
# sqlite3ext.h。musl 上 Luau 的静态 libstdc++ 需 static relocation，
# smolqlite 的 C++23 std::format 需 libgcc 提供 __extendbfsf2。
# 上游区分 Cargo 的两套 pkg-config、传递头文件并支持静态 C++ 链接后逐项删除。
{
  lib,
  atuin,
  sqlite,
  stdenv,
  zlib,
}:
let
  cargoTarget = lib.replaceStrings [ "-" ] [ "_" ] stdenv.hostPlatform.rust.rustcTarget;
in
atuin.overrideAttrs (old: {
  depsBuildBuild = old.depsBuildBuild ++ lib.optional stdenv.hostPlatform.isLinux zlib;
  preBuild = (old.preBuild or "") + ''
    export PKG_CONFIG_${cargoTarget}="$PKG_CONFIG"
  '';
  env =
    (old.env or { })
    // {
      DEP_SQLITE3_INCLUDE = "${lib.getDev sqlite}/include";
    }
    // lib.optionalAttrs stdenv.hostPlatform.isLinux {
      CARGO_TARGET_X86_64_UNKNOWN_LINUX_MUSL_RUSTFLAGS = "-C relocation-model=static -C link-arg=-lgcc";
    };
})
