# Preserve the upstream CLI's PATH lookup for optional helpers instead of
# baking the Nix store paths of ssh, rclone and fusermount3 into a wrapper.
# Use stock directly once nixpkgs offers an unwrapped output.
{
  lib,
  restic,
}:
restic.overrideAttrs {
  postInstall = lib.optionalString (with restic.stdenv; buildPlatform.canExecute hostPlatform) ''
    "$out/bin/restic" generate \
      --bash-completion restic.bash \
      --fish-completion restic.fish \
      --zsh-completion restic.zsh \
      --man .
    installShellCompletion restic.{bash,fish,zsh}
    installManPage *.1
  '';
}
