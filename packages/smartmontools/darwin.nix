# Darwin Smartmontools 的 CLI/config profile；不安装外部 drive DB。
# native autoreconf/hostname 由 static-build-tools 注入，产品 profile 独立保留。
{
  smartmontools,
}:

smartmontools.overrideAttrs (old: {
  configureFlags = (old.configureFlags or [ ]) ++ [
    "--sysconfdir=/etc"
    "--with-drivedbdir=no"
  ];

  installFlags = (old.installFlags or [ ]) ++ [
    "sysconfdir=$(out)/etc"
    "smartdscriptdir=$(out)/etc"
  ];
})
