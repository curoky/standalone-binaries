# 上游包选择。Key 为 nixpkgs attr，可用点访问嵌套属性。
# 省略字段使用默认值；平台配置覆盖包级配置。
#
#   <pkg> = {
#     # 省略 platforms 时启用全部支持平台。
#     platforms = [ "x86_64-linux" "aarch64-darwin" ];
#     version  = "unstable";   # flake.nix 中锁定的 channel 或 pin
#     isStatic = true;         # true 选择静态 target package set，false 选择非静态 target package set
#     output   = [ "out" ];    # 要发布的 derivation outputs
#     alias    = "name";       # 导出名，默认与 key 相同
#     "aarch64-darwin" = { version = "24.11"; };
#   };
{
  ## ---- common (all platforms) -------------------------------------------

  _7zz = {
    alias = "7zz";
    "x86_64-linux" = {
      version = "26.05";
    };
    "aarch64-linux" = {
      version = "26.05";
    };
  };
  bash = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
  };
  "bats.unresholved" = {
    alias = "bats";
  };
  binutils-unwrapped = {
    alias = "binutils";
  };
  bison = { };
  bzip2 = {
    output = [ "bin" ];
  };
  cacert = { };
  connect = { };
  coreutils = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
  };
  diffutils = { };
  findutils = { };
  flac = {
    output = [ "bin" ];
  };
  flex = { };
  gawk = { };
  gdb = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "25.11";
  };
  gettext = { };
  git-extras = { };
  gnupgMinimal = {
    alias = "gnupg";
  };
  gnugrep = { };
  gnumake = { };
  gnupatch = { };
  gnused = { };
  gnutar = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
    "x86_64-linux" = {
      version = "25.11";
    };
  };
  gzip = { };
  inetutils = { };
  jq = {
    output = [ "bin" ];
  };
  less = { };
  libarchive = { };
  libjpeg = {
    output = [ "bin" ];
  };
  libtiff = {
    output = [ "bin" ];
  };
  libwebp = { };
  lsof = { };
  m4 = { };
  ncdu_1 = { };
  netcat = {
    platforms = [
      "aarch64-linux"
      "aarch64-darwin"
    ];
  };
  ninja = { };
  openssl = {
    output = [ "bin" ];
    platforms = [
      "aarch64-linux"
      "aarch64-darwin"
    ];
  };
  patchelf = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
    "x86_64-linux" = {
      version = "25.05";
    };
  };
  qpdf = {
    output = [ "bin" ];
  };
  rsync = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  sqlite = {
    output = [ "bin" ];
  };
  tree = { };
  tzdata = {
    output = [ "out" ];
  };
  unzip = { };
  util-linux = {
    platforms = [
      "aarch64-linux"
      "aarch64-darwin"
    ];
  };
  xxd = { };
  xz = {
    output = [ "bin" ];
  };
  zip = { };
  zstd = {
    output = [ "bin" ];
  };

  # fonts
  dejavu_fonts = {
    isStatic = false;
    alias = "dejavu-fonts";
  };
  fira-code = { };
  lxgw-wenkai = { };
  "nerd-fonts.fira-code" = {
    alias = "nerd-fonts-fira-code";
  };
  "nerd-fonts.ubuntu-mono" = {
    alias = "nerd-fonts-ubuntu-mono";
  };

  # rust pkgs
  b3sum = { };
  bat = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
  };
  biome = {
    platforms = [ "x86_64-linux" ];
  };
  cargo-deny = { };
  cargo-nextest = { };
  dprint = { };
  eza = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
    "x86_64-linux" = {
      version = "26.11";
    };
  };
  fd = { };
  git-absorb = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
    "x86_64-linux" = {
      version = "26.11";
    };
  };
  maturin = { };
  mcfly = { };
  miniserve = { };
  pixi = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
  };
  pnpm = {
    platforms = [ "aarch64-darwin" ];
  };
  procs = { };
  ripgrep = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
  };
  ruff = { };
  starship = { };
  tokei = { };
  ty = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
  };
  uv = { };
  watchexec = { };
  yazi-unwrapped = {
    alias = "yazi";
  };
  zellij-unwrapped = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    alias = "zellij";
  };

  ## ---- linux only -------------------------------------------------------

  cronie = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  ethtool = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  fuse3 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    output = [ "bin" ];
  };
  glibcLocalesUtf8 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    isStatic = false;
    alias = "glibcLocales";
  };
  indent = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  iproute2 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  iptables = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  iputils = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  krb5 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  libcap = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  lsb-release = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  lua5_5 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  man = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  nettools = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  nixfmt = { };
  numactl = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  procps = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  qemu-user = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  strace = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  tmux = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };

  # Versioned Protobuf.
  protobuf3_8 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "22.11";
    alias = "protobuf_3_8_0";
  };
  protobuf_23 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "24.05";
  };
  protobuf_24 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "25.05";
  };
  protobuf_25 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  protobuf_26 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "25.05";
  };
  protobuf_27 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  protobuf_28 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "25.05";
  };
  protobuf_29 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  protobuf3_20 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "24.05";
  };
  protobuf3_21 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    version = "24.05";
  };

  # go pkgs
  age = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  sops = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  bazelisk = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  buildifier = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  colima = {
    platforms = [ "aarch64-darwin" ];
    version = "26.11";
    isStatic = false;
  };
  cloudflared = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  croc = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  docker-compose = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  docker-buildx = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  cmakeMinimal = {
    alias = "cmake";
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  delve = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  dive = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  fzf = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gdu = {
    platforms = [ "aarch64-darwin" ];
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gh = {
    platforms = [
      "aarch64-linux"
      "aarch64-darwin"
    ];
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  git-lfs = {
    platforms = [ "aarch64-darwin" ];
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  glab = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  go-task = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  go-tools = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gofumpt = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  golangci-lint = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gomodifytags = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gopls = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  goreleaser = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gost = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gotests = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  gotools = {
    platforms = [
      "x86_64-linux"
      "aarch64-darwin"
    ];
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  govulncheck = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  impl = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  kopia = { };
  lefthook = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  lima = {
    platforms = [ "aarch64-darwin" ];
    isStatic = false;
  };
  oras = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  osv-scanner = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  rclone = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  revive = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  scc = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  shfmt = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  supercronic = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  typescript_7 = {
    alias = "typescript";
    "aarch64-darwin" = {
      isStatic = false;
    };
  };
  yq-go = {
    alias = "yq";
  };
  lark-cli = {
    "aarch64-darwin" = {
      isStatic = false;
    };
  };

  # swift pkgs
  swiftlint = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };

  # llvm pkgs
  lld_18 = {
    version = "26.05";
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  lld_19 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  lld_20 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  lld_21 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  lld_22 = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
  "llvmPackages_18.clang-unwrapped" = {
    version = "26.05";
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    alias = "clang18";
    "x86_64-linux" = {
      output = [
        "out"
        "lib"
      ];
    };
  };
  "llvmPackages_19.clang-unwrapped" = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    alias = "clang19";
    "x86_64-linux" = {
      output = [
        "out"
        "lib"
      ];
    };
  };
  "llvmPackages_20.clang-unwrapped" = {
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    alias = "clang20";
    "x86_64-linux" = {
      output = [
        "out"
        "lib"
      ];
    };
  };
  "llvmPackages_21.clang-unwrapped" = {
    platforms = [ "aarch64-linux" ];
    alias = "clang21";
  };
  "llvmPackages_22.clang-unwrapped" = {
    platforms = [ "aarch64-linux" ];
    alias = "clang22";
  };

  ## ---- cross-platform with per-platform overrides -----------------------
  aria2 = {
    output = [ "bin" ];
    "aarch64-darwin" = {
      version = "24.11";
    };
  };
  shellcheck = {
    output = [ "bin" ];
  };
}
