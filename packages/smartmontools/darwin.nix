# Darwin Smartmontools 的 CLI/config profile；不安装外部 drive DB。
# autoreconf/hostname 需要 build-platform 工具，避免构建 broken static Perl。
# 上游正确选择 native tools 后删除工具修正；产品 profile 独立保留。
{
  smartmontools,
  nativePkgs,
}:

(smartmontools.override {
  inherit (nativePkgs) autoreconfHook hostname;
}).overrideAttrs
  (old: {
    configureFlags = (old.configureFlags or [ ]) ++ [
      "--sysconfdir=/etc"
      "--with-drivedbdir=no"
    ];

    installFlags = (old.installFlags or [ ]) ++ [
      "sysconfdir=$(out)/etc"
      "smartdscriptdir=$(out)/etc"
    ];
  })
