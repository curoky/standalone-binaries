# musl 上 Luau/smolqlite 链接静态 libstdc++ 需要 static relocation 与 libgcc
# 的 `__extendbfsf2`；SQLx proc macro 的 native zlib、Cargo target pkg-config
# 导出修正已被上游吸收，18.29.0 + unstable 实测不再需要。
# Darwin pkgsStatic 下 depsBuildBuild 的是非静态 sqlite（SQLx proc macro
# 用），vendored libsqlite3-sys（sqlx-sqlite 0.9 启用 pkg-config 特性、
# bundled 关闭）的探测命中其 dylib 并以 dylib 模式把 libsqlite3.dylib 链入
# 最终二进制，且探测不向 smolqlite 传递 include 路径；显式把静态 target
# sqlite 的 lib/include 目录传给 build script 并请求静态链接。
# 上游区分 Cargo 的两套 pkg-config、向 smolqlite 传递 SQLite 头文件并支持
# 静态 C++ 链接后逐项删除。
{ lib, atuin, sqlite, stdenv }:
atuin.overrideAttrs (old: {
  env =
    (old.env or { })
    // lib.optionalAttrs stdenv.hostPlatform.isDarwin {
      SQLITE3_LIB_DIR = "${sqlite}/lib";
      SQLITE3_INCLUDE_DIR = "${lib.getDev sqlite}/include";
      SQLITE3_STATIC = "1";
      DEP_SQLITE3_INCLUDE = "${lib.getDev sqlite}/include";
    }
    // lib.optionalAttrs stdenv.hostPlatform.isLinux {
      CARGO_TARGET_X86_64_UNKNOWN_LINUX_MUSL_RUSTFLAGS = "-C relocation-model=static -C link-arg=-lgcc";
    };
})
