# s6-linux-init — relocatable generated init tree.
#
# Why local:
# 1. Its binaries inherit s6's compiled executable prefix, so the local
#    prefix-free s6 must be wired in explicitly.
# 2. `s6-linux-init-maker` copies execline's prefix into every generated init
#    and handler script, so it must also use the local prefix-free execline.
# 3. The package's own skaware flags compile absolute paths such as
#    `s6-linux-init-telinit`; disable those as well.
# 4. Nixpkgs splits the required payload between `out` and `bin`; `symlinkJoin`
#    intentionally publishes both as one standalone package. The maker's
#    wrapper supplies the sibling skeleton directory, preserving explicit -f.
#
# The prefix changes are regression candidates. Keep the joined output and
# wrapper until upstream can locate its skeleton in a relocated package.
{
  lib,
  s6,
  execline,
  symlinkJoin,
  s6-linux-init,
}:

let
  patched = (s6-linux-init.override { inherit s6 execline; }).overrideAttrs (oldAttrs: {
    configureFlags = lib.filter (f: f != "--enable-absolute-paths") oldAttrs.configureFlags;
    postConfigure = (oldAttrs.postConfigure or "") + ''
      sed -i 's|^#define S6_LINUX_INIT_SKELDIR .*|#define S6_LINUX_INIT_SKELDIR "/etc/s6-linux-init/skel"|' \
        src/include/s6-linux-init/config.h
    '';
  });
in
symlinkJoin {
  name = "s6-linux-init";
  paths = [
    (lib.getOutput "out" patched)
    (lib.getOutput "bin" patched)
  ];
  postBuild = ''
    mv "$out/bin/s6-linux-init-maker" "$out/bin/_s6-linux-init-maker"
    cat > "$out/bin/s6-linux-init-maker" <<'EOF'
    #!/bin/sh
    wrapper=$(readlink -f "$0") || exit 1
    bin_dir=''${wrapper%/*}
    exec "$bin_dir/_s6-linux-init-maker" -f "$bin_dir/../etc/s6-linux-init/skel" "$@"
    EOF
    chmod +x "$out/bin/s6-linux-init-maker"
  '';
}
