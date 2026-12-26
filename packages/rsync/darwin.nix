# Darwin rsync 的 preBuild 引用 broken static Python，partial retry test 调用
# 未加前缀的 cc -dynamiclib；注入 native Python 与 check CC。
# 静态 IDN/t_acl 修复来自 nixpkgs#586590（暂由 packages/default.nix 选择 master）；
# unstable 包含后切回默认 pkgsStatic。
# libidn2 静态依赖的 libunistring 链接 GNU libiconvReal（_libiconv* ABI），而 rsync
# 自身链接 Apple libiconv（支持 UTF-8-MAC）；在 LIBS 中追加 GNU libiconv.a 避免被
# Apple libiconv.dylib 遮蔽。
# 上游正确选择 build-platform 工具后删除；保留 Apple iconv ABI 与相对 runtime。
{
  rsync,
  libiconv,
  libiconvReal,
  nativePkgs,
}:

(rsync.override {
  inherit libiconv;
  python3 = nativePkgs.python3;
}).overrideAttrs
  (oldAttrs: {
    configureFlags = map (
      flag:
      if flag == "LIBS=-lunistring" then
        "LIBS=-lunistring ${libiconvReal}/lib/libiconv.a"
      else
        flag
    ) (oldAttrs.configureFlags or [ ]);
    nativeCheckInputs = (oldAttrs.nativeCheckInputs or [ ]) ++ [ nativePkgs.stdenv.cc ];
    postInstall = (oldAttrs.postInstall or "") + ''
      oldIconv=$(otool -L "$out/bin/rsync" | awk '/\/nix\/store\/.*libiconv/ { print $1 }')
      if [ -n "$oldIconv" ]; then
        install_name_tool \
          -change "$oldIconv" /usr/lib/libiconv.2.dylib \
          "$out/bin/rsync"
      fi
    '';
  })
