# PAM is unavailable under pkgsStatic. Remove the SSL layout override once
# upstream can find split static OpenSSL outputs. Keep the relocatable CA bundle.
{
  monit,
  openssl,
  cacert,
  lib,
  symlinkJoin,
}:
let
  ssl = symlinkJoin {
    name = "monit-static-openssl";
    paths = [
      openssl.dev
      (lib.getLib openssl)
    ];
  };
in
(monit.override { usePAM = false; }).overrideAttrs (old: {
  configureFlags = builtins.filter (flag: !(lib.hasPrefix "--with-ssl-" flag)) old.configureFlags ++ [
    "--with-ssl-static=${ssl}"
    "--with-ipv6"
    "--sysconfdir=/etc"
  ];

  postInstall = ''
    install -Dm644 ${cacert}/etc/ssl/certs/ca-bundle.crt "$out/share/monit/ca-bundle.crt"
    mv "$out/bin/monit" "$out/bin/_monit"
    install -m755 ${./monit-wrapper.sh} "$out/bin/monit"
  '';
})
