# The nixpkgs service substitutions pull in unsupported static systemd.
# Use the generic installer for external supervision; drop this override
# once nixpkgs offers a portable, service-free output.
{ atop }:
atop.overrideAttrs (old: {
  patches = [ ];
  preConfigure = "";

  installTargets = [ "genericinstall" ];
  makeFlags = old.makeFlags ++ [
    # Remove when upstream exposes ncurses wide-character declarations itself.
    "CFLAGS=-DNCURSES_WIDECHAR=1"
    "VERS=${old.version}"
  ];
  postInstall = ''
    rm -r "$out"/{etc,var}
    rm "$out"/bin/{atop,atopsar}-${old.version} "$out/bin/atopgpud" "$out/share/man/man8/atopgpud.8"
  '';
})
