# The static Darwin configure tools pull in broken static Python. Run the
# configure probes with native tools and omit optional bup and pairing tools.
# Remove the build override once nixpkgs selects native configure tools.
# Keep Git and remote helpers on PATH, use portable cp options, and ship
# the MIME database beside the executable so it works after relocation.
{
  buildPackages,
  file,
  git-annex,
  haskell,
}:
haskell.lib.compose.overrideCabal (old: {
  patches = old.patches ++ [ ./relative-magic-database.patch ];
  executableSystemDepends = with buildPackages; [
    curl
    git
    gnupg
    lsof
    openssh
    perl
    rsync
    wget
    which
  ];
  postConfigure = (old.postConfigure or "") + ''
    # The GNU cp used in the build may differ from the target machine's cp.
    sed -i -E 's/^(cp_(reflink_supported|no_preserve_xattr_supported|preserve_timestamps)) = True$/\1 = False/' Build/SysConfig
  '';
  postBuild = (old.postBuild or "") + ''
    # The upstream MIME test runs git-annex from dist/build/git-annex.
    install -Dm644 ${file}/share/misc/magic.mgc dist/build/share/misc/magic.mgc
  '';
  preInstall = old.preInstall + ''
    installTargets="install-bins install-docs install-completions"
  '';
  postInstall = (old.postInstall or "") + ''
    install -Dm644 dist/build/share/misc/magic.mgc "$out/share/misc/magic.mgc"
  '';
  postFixup = "";
}) git-annex
