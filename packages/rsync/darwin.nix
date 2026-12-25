# Darwin rsync 的 preBuild 引用 broken static Python，partial retry test 调用
# 未加前缀的 cc -dynamiclib；注入 native Python 与 check CC。
# 静态 IDN/t_acl 修复来自 nixpkgs#586590（暂由 packages/default.nix 选择 master）；
# unstable 包含后切回默认 pkgsStatic。
# 上游正确选择 build-platform 工具后删除；保留 Apple iconv ABI 与相对 runtime。
{
  rsync,
  libiconv,
  nativePkgs,
}:

(rsync.override {
  inherit libiconv;
  python3 = nativePkgs.python3;
}).overrideAttrs
  (oldAttrs: {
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
