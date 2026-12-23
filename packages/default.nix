{
  system,
  pkgs,
  pkgsStatic,
  envs ? { },
}:
let
  inherit (pkgs) lib;
  mergePackageSets = import ../lib/merge-package-sets.nix { inherit lib; };
  mkClangTools = pkgsStatic.callPackage ./clang-tools { };
  mkPython = pkgsStatic.callPackage ./pythonPackages/python { };
  conmon = pkgsStatic.conmon;
  crun = pkgsStatic.callPackage ./regression/crun { };
  gpgme = pkgsStatic.callPackage ./regression/gpgme { };
  aardvark-dns = pkgsStatic.callPackage ./regression/aardvark-dns { };
  nil = pkgsStatic.callPackage ./regression/nil { };
  fixRsync = pkgsStatic.callPackage ./regression/rsync { };
  rsync = fixRsync pkgsStatic.rsync;
  pkgsWithGraphite2 = import ./regression/graphite2 {
    inherit pkgsStatic;
    nativePkgs = pkgs;
  };
  skawarePackages = pkgsStatic.callPackage ./regression/skaware-build-tools { nativePkgs = pkgs; };

  common = {
    # Resource bundles.
    rime-plugins = pkgsStatic.callPackage ./rime-plugins { };
    tmux-plugins = pkgsStatic.callPackage ./tmux-plugins { };
    vim-plugins = pkgs.callPackage ./vim-plugins { };
    zsh-plugins = pkgsStatic.callPackage ./zsh-plugins {
      nativeAtuin = pkgs.atuin;
      nativeStarship = pkgs.starship;
      nativeZsh = pkgs.zsh;
    };

    # C / autotools.
    autoconf = pkgsStatic.callPackage ./autoconf { };
    automake = pkgsStatic.callPackage ./automake { };
    curl = pkgsStatic.callPackage ./curl { };
    eza-ls = pkgsStatic.callPackage ./eza-ls { };
    file = pkgsStatic.callPackage ./file { };
    ghostscript = pkgsStatic.callPackage ./regression/ghostscript { };
    libtool = pkgsStatic.callPackage ./libtool { };
    makeself = pkgsStatic.callPackage ./makeself { };
    vim = pkgsStatic.callPackage ./vim { };
    zsh = pkgsStatic.callPackage ./zsh { };

    # Sibling-runtime wrappers.
    git-filter-repo = pkgs.callPackage ./pythonPackages/git-filter-repo.nix { };
    netron = pkgs.callPackage ./pythonPackages/netron.nix { };
    cloc = pkgs.callPackage ./perlPackages/cloc.nix { };
    parallel = pkgs.callPackage ./perlPackages/parallel.nix { };
  };

  linux = rec {
    # Prebuilt glibc-dynamic exception.
    nsight-systems = pkgsStatic.callPackage ./nsight-systems { };

    # C / autotools.
    atop = pkgsStatic.callPackage ./atop { };
    busybox = pkgsStatic.callPackage ./busybox { };
    cmake_3_27_9 = pkgsStatic.callPackage ./cmake/3_27_9 { };
    cmake_4_1_2 = pkgsStatic.callPackage ./cmake/4_1_2 { };
    ffmpeg = pkgsWithGraphite2.callPackage ./regression/ffmpeg/linux.nix { };
    graphviz = pkgsStatic.callPackage ./graphviz { };
    gnutar = pkgsStatic.callPackage ./regression/gnutar { };
    go = pkgsStatic.callPackage ./go { go = pkgsStatic.go_latest; };
    gh = pkgsStatic.callPackage ./regression/gh { tzdata = pkgs.tzdata; };
    git-lfs = pkgsStatic.callPackage ./regression/git-lfs { nativeGo = pkgs.go; };
    gocryptfs = pkgsStatic.callPackage ./regression/gocryptfs { };
    imagemagick = pkgsWithGraphite2.callPackage ./imagemagick/linux.nix { };
    gdu = pkgsStatic.callPackage ./regression/gdu { };
    monit = pkgsStatic.callPackage ./monit { inherit (pkgs) symlinkJoin; };
    openssl = pkgsStatic.callPackage ./openssl { inherit (pkgs) symlinkJoin; };
    openssh_gssapi = pkgsStatic.callPackage ./openssh_gssapi { };
    poppler = pkgsWithGraphite2.callPackage ./poppler { };
    pkgconf = pkgsStatic.callPackage ./pkgconf { };
    postgresql = pkgsStatic.callPackage ./postgresql { };
    inherit rsync;
    protobuf_3_9_2 = pkgsStatic.callPackage ./protobuf/3_9_2 { };
    radare2 = pkgsStatic.callPackage ./radare2 { };
    rizin = pkgsStatic.callPackage ./rizin {
      inherit (pkgs) symlinkJoin;
      nativePkgs = pkgs;
    };
    sudo = pkgsStatic.callPackage ./regression/sudo { };
    tetragon = pkgsStatic.callPackage ./tetragon { nativePkgs = pkgs; };
    tesseract = pkgsWithGraphite2.callPackage ./tesseract { };
    wget = pkgsStatic.callPackage ./wget/linux.nix { };

    # Rust.
    atuin = pkgsStatic.callPackage ./regression/atuin { nativePkgs = pkgs; };
    codex = pkgsStatic.callPackage ./codex { };
    mise = pkgsStatic.callPackage ./mise { };
    pnpm = pkgsStatic.callPackage ./regression/pnpm/linux.nix { };

    # Perl.
    perl = pkgsStatic.callPackage ./perlPackages/perl/linux.nix { };
    exiftool = pkgs.callPackage ./perlPackages/exiftool/linux.nix { };

    # LLVM / clang tooling.
    clang21 = pkgsStatic.callPackage ./clang {
      llvmPackages = pkgsStatic.llvmPackages_21;
      inherit (pkgs) symlinkJoin;
    };
    clang22 = pkgsStatic.callPackage ./clang {
      llvmPackages = pkgsStatic.llvmPackages_22;
      inherit (pkgs) symlinkJoin;
    };
    clang-tools-18 = (envs."26.05".pkgsStatic.callPackage ./clang-tools { }) {
      llvmPackages = envs."26.05".pkgsStatic.llvmPackages_18;
      version = "18.0.0";
    };
    clang-tools-19 = mkClangTools {
      llvmPackages = pkgsStatic.llvmPackages_19;
      version = "19.0.0";
    };
    clang-tools-20 = mkClangTools {
      llvmPackages = pkgsStatic.llvmPackages_20;
      version = "20.0.0";
    };
    clang-tools-21 = mkClangTools {
      llvmPackages = pkgsStatic.llvmPackages_21;
      version = "21.0.0";
    };
    clang-tools-22 = mkClangTools {
      llvmPackages = pkgsStatic.llvmPackages_22;
      version = "22.0.0";
    };
    clang-tools-23 = mkClangTools {
      llvmPackages = pkgsStatic.llvmPackages_23;
      version = "23.0.0";
    };

    # Python.
    python312 = mkPython {
      python = pkgsStatic.python312;
      setupLocal = ./pythonPackages/python/312/Setup.local;
    };
    python313 = mkPython {
      python = pkgsStatic.python313;
      setupLocal = ./pythonPackages/python/313/Setup.local;
    };
    python314 = mkPython {
      python = pkgsStatic.python314;
      setupLocal = ./pythonPackages/python/314/Setup.local;
    };
    python315 = mkPython {
      python = pkgsStatic.python315;
      setupLocal = ./pythonPackages/python/315/Setup.local;
    };
    copyparty = pkgs.callPackage ./pythonPackages/copyparty.nix {
      inherit python314;
    };
    dool = pkgs.callPackage ./pythonPackages/dool.nix { };

    # s6 stack.
    execline = pkgsStatic.callPackage ./s6Packages/execline.nix {
      execline = skawarePackages.execline;
    };
    s6 = pkgsStatic.callPackage ./s6Packages/s6.nix {
      inherit execline;
      s6 = skawarePackages.s6;
    };
    s6-linux-init = pkgsStatic.callPackage ./s6Packages/s6-linux-init.nix {
      inherit s6 execline;
      s6-linux-init = skawarePackages.s6-linux-init;
    };
    s6-rc = pkgsStatic.callPackage ./s6Packages/s6-rc.nix {
      inherit s6 execline;
      s6-rc = skawarePackages.s6-rc;
    };
    s6-dns = lib.getOutput "bin" skawarePackages.s6-dns;
    s6-linux-utils = lib.getOutput "bin" skawarePackages.s6-linux-utils;
    s6-networking = lib.getOutput "bin" skawarePackages.s6-networking;
    s6-portable-utils = lib.getOutput "bin" skawarePackages.s6-portable-utils;

    # Podman / container stack.
    buildah = pkgsStatic.callPackage ./regression/buildah { };
    podman5 = pkgsStatic.callPackage ./podman/podman5.nix {
      inherit
        conmon
        crun
        gpgme
        aardvark-dns
        ;
    };
    podman6 = pkgsStatic.callPackage ./podman/podman6.nix {
      inherit
        conmon
        crun
        gpgme
        aardvark-dns
        ;
    };
    podman5-rootless = pkgsStatic.callPackage ./podman-rootless { podman = podman5; };
    podman6-rootless = pkgsStatic.callPackage ./podman-rootless { podman = podman6; };

    # Node.js runtime and sibling-runtime tools.
    nodejs-slim24 = pkgsStatic.callPackage ./nodejsPackages/nodejs/24.nix { };
    nodejs-slim26 = pkgsStatic.callPackage ./nodejsPackages/nodejs/26.nix { };
    prettier = pkgsStatic.callPackage ./nodejsPackages/prettier.nix {
      inherit nodejs-slim26;
      inherit (pkgs) prettier;
    };
    markdownlint-cli2 = pkgsStatic.callPackage ./nodejsPackages/markdownlint-cli2.nix {
      inherit nodejs-slim26;
      inherit (pkgs) markdownlint-cli2;
    };
    opencommit = pkgsStatic.callPackage ./nodejsPackages/opencommit.nix {
      inherit nodejs-slim26;
      inherit (pkgs) opencommit;
    };

  };

  darwin = {
    # Partial-static C packages.
    ffmpeg = pkgsStatic.callPackage ./ffmpeg/darwin.nix { };
    imagemagick = pkgsWithGraphite2.callPackage ./imagemagick/darwin.nix { };
    krb5 = pkgsStatic.callPackage ./regression/krb5/darwin.nix { };
    poppler = pkgsWithGraphite2.callPackage ./poppler { };
    postgresql = pkgsStatic.callPackage ./postgresql/darwin.nix { };
    pkgconf = pkgsStatic.callPackage ./pkgconf { };
    rsync = fixRsync (
      pkgsStatic.callPackage ./rsync/darwin.nix {
        inherit (pkgs) libiconv;
        nativePkgs = pkgs;
      }
    );
    smartmontools = pkgsStatic.callPackage ./smartmontools/darwin.nix { nativePkgs = pkgs; };
    tesseract = pkgsStatic.callPackage ./tesseract/darwin.nix {
      darwinLibiconv = pkgsStatic.darwin.libiconv.dev;
      nmedit = "${pkgs.cctools}/bin/nmedit";
    };
    wget = pkgsStatic.callPackage ./wget/darwin-static.nix { nativePkgs = pkgs; };

    # Perl.
    perl = pkgs.callPackage ./perlPackages/perl/darwin.nix {
      libxcryptStatic = pkgsStatic.libxcrypt;
    };
    exiftool = pkgs.callPackage ./perlPackages/exiftool/darwin.nix {
      inherit pkgsStatic;
    };
  };

  x86_64-linux = {
    git = pkgsStatic.callPackage ./git { };
    inherit nil;
    python311 = mkPython {
      python = pkgsStatic.python311;
      setupLocal = ./pythonPackages/python/311/Setup.local;
    };
  };
in
if system == "aarch64-linux" then
  { inherit nil rsync; }
else
  mergePackageSets system {
    inherit common;
    linux = lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux linux;
    darwin = lib.optionalAttrs pkgs.stdenv.hostPlatform.isDarwin darwin;
    x86_64-linux = lib.optionalAttrs (system == "x86_64-linux") x86_64-linux;
  }
