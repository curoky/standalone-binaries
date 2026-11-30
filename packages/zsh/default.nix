# Zsh — static modules with relocatable runtime data.
#
# Why local:
# 1. Stock static Zsh leaves useful optional modules as loadable modules.
#    A static executable cannot load them, so `zmodload` fails. Mark the
#    selected modules `link=either` to embed system helpers, regular
#    expressions, math functions, PTYs, file access, FD waiting and profiling.
#    These support common plugins and scripts, including zsh-autosuggestions'
#    completion strategy, Oh My Zsh's dotenv and RE_MATCH_PCRE.
# 2. Nixpkgs configures the global zshenv under the immutable output. Point it
#    at `/etc/zsh/zshenv`, the host-controlled system configuration path.
# 3. Shell functions live inside the moved package. The wrapper derives FPATH
#    from its own location instead of retaining an output path.
# 4. Darwin keeps `link=either` modules as bundles under lib/zsh. Compile the
#    default module_path relative to the executable so it survives relocation.
#
# Regress only the module change when stock static Zsh embeds them; retain the
# zshenv, FPATH and module_path packaging policy.
{
  lib,
  stdenv,
  fetchurl,
  zsh,
  writeText,
}:

let
  wrapperScript = writeText "wrapper.sh" ''
    #!/usr/bin/env bash

    script_path="$(readlink -f "$0")"
    root=$(cd "$(dirname "$script_path")" && pwd)/..
    export FPATH=$FPATH:$root/share/zsh/${zsh.version}/functions

    exec -a "$0" "$root/bin/_zsh" "$@"
  '';
in

zsh.overrideAttrs (oldAttrs: rec {
  configureFlags =
    (lib.filter (f: !(lib.hasPrefix "--enable-zshenv=" f)) (oldAttrs.configureFlags or [ ]))
    ++ [ "--enable-zshenv=/etc/zsh/zshenv" ];

  postPatch =
    (oldAttrs.postPatch or "")
    + ''
      for module in system regex mathfunc zpty stat pcre mapfile zselect zprof; do
        echo "link=either" >> "Src/Modules/$module.mdd"
      done
    ''
    + lib.optionalString stdenv.hostPlatform.isDarwin ''
      substituteInPlace Src/zsh.mdd \
        --replace-fail \
          "@echo '#define MODULE_DIR \"'\$(MODDIR)'\"' > zshpaths.h.tmp" \
          "@echo '#define MODULE_DIR \"@executable_path/../lib/zsh/${zsh.version}\"' > zshpaths.h.tmp"
    '';

  outputs = [
    "out"
    "man"
  ];

  postInstall = ''
    mv $out/bin/zsh $out/bin/_zsh
    cp ${wrapperScript} $out/bin/zsh
    chmod +x $out/bin/zsh
  '';
})
