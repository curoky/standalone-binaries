# Package support

本表按软件自身支持范围和仓库明确的产品族平台边界分组，并列出当前的平台接线。单纯构建
失败或尚未接入只在对应平台标为 `—`，不改变分组，也不表示最新 CI 或远端发布状态。
macOS 仅支持 Apple Silicon；具体发布策略见[发布模型](release-model.md)。

- ✅：直接使用上游包；`binman`、`nixcache` 是本仓库独立构建的工具。
- 🩹：有包级本地定制，包括 patch、override、wrapper、资源打包或裁剪。
- 📌：选择非默认 nixpkgs channel。
- —：未接入该平台。

通用 builder 和 artifact 处理不逐包标记；包专属 producer scope 按消费方标记。
同级 runtime 需要分别安装，见
[安装说明](../cmd/binman/USAGE.md)。Darwin Rclone 有已知资源路径缺口，
详见[产物边界](package-strategies/special-cases.md)。
`biome` 的普通 format/lint/check 和 daemon 不需要 Node.js 或 Git；`--changed` / `--staged`
需要另装 Git，并确保 `git` 在 `PATH` 中。
`gnupg` 使用上游 `gnupgMinimal`，仅附带 `gpg`，不附带 `gpg-agent`、`pinentry` 或
`dirmngr`；可独立执行公钥导入、加密和验签，不提供自包含的私钥签名与解密能力。
`nil` 的两个 Linux 版本默认从 `PATH` 查找另行安装的 `nixfmt`，无需额外 LSP formatter 配置。
`oxlint` 和 `oxfmt` 是纯 Rust CLI，不需要 Node.js；`oxlint` 会静默忽略 JS plugin 配置，
`oxfmt` 不处理 MDX、Svelte、Astro 等仍由 Prettier 格式化的语言。
`oxlint --type-aware` 需另装 `tsgolint`，并确保其在 `PATH` 中。
`pixi` 使用解包后的上游二进制，默认采用 `rustls` 内置 `webpki` 根证书（如需系统或自定义 CA，
可设置 `PIXI_TLS_ROOT_CERTS=system` 或 `SSL_CERT_FILE`）；静态 musl 版本通过外部命令回退探测 `__glibc` 与 GPU 虚拟包。
`restic` 的 SFTP、Rclone 后端和 Linux FUSE 挂载分别从 `PATH` 查找 `ssh`、`rclone` 和 `fusermount3`。
`swiftlint` 的 Linux 版本是上游预编译的 musl 静态二进制，不含 SourceKit，
会跳过依赖它的规则。
`typescript` 是 Go 实现的 TypeScript 7，提供 `tsc`。
`yq` 是 mikefarah/yq 的 Go 版，对应 nixpkgs `yq-go`，不是 Python/jq wrapper 版。
`zsh` 提供 PTY、文件属性与内容读取、PCRE、FD 等待和函数性能分析模块；Linux 版本
将这些模块静态内建，支持 `zsh-autosuggestions` 的 `completion` 策略、Oh My Zsh 的
`dotenv` 等插件及 `RE_MATCH_PCRE`。

## Cross-platform

| Package | Linux x86_64 | Linux ARM64 | macOS ARM64 |
| --- | :---: | :---: | :---: |
| `7zz` | ✅ 📌 | ✅ 📌 | ✅ |
| `age` | ✅ | ✅ | ✅ |
| `aria2` | ✅ | ✅ | ✅ 📌 |
| `atuin` | 🩹 | — | 🩹 |
| `autoconf` | 🩹 | — | 🩹 |
| `automake` | 🩹 | — | 🩹 |
| `bash` | ✅ | — | ✅ |
| `b3sum` | ✅ | ✅ | ✅ |
| `bat` | ✅ | — | ✅ |
| `bats` | ✅ | ✅ | ✅ |
| `bazelisk` | ✅ | ✅ | ✅ |
| `binman` | ✅ | ✅ | ✅ |
| `binutils` | ✅ | ✅ | ✅ |
| `biome` | ✅ | — | — |
| `bison` | ✅ | ✅ | ✅ |
| `buildifier` | ✅ | ✅ | ✅ |
| `bzip2` | ✅ | ✅ | ✅ |
| `cacert` | ✅ | ✅ | ✅ |
| `cargo-deny` | ✅ | ✅ | ✅ |
| `cargo-nextest` | ✅ | ✅ | ✅ |
| `cloc` | 🩹 | — | 🩹 |
| `cloudflared` | ✅ | ✅ | ✅ |
| `cmake` | ✅ | ✅ | — |
| `cmake_3_27_9` | 🩹 | — | — |
| `cmake_4_1_2` | 🩹 | — | — |
| `connect` | ✅ | ✅ | ✅ |
| `coreutils` | ✅ | — | ✅ |
| `croc` | ✅ | ✅ | ✅ |
| `curl` | 🩹 | — | 🩹 |
| `dejavu-fonts` | ✅ | ✅ | ✅ |
| `delve` | ✅ | ✅ | ✅ |
| `diffutils` | ✅ | ✅ | ✅ |
| `dive` | ✅ | ✅ | ✅ |
| `docker-buildx` | ✅ | ✅ | ✅ |
| `docker-compose` | ✅ | ✅ | ✅ |
| `dprint` | ✅ | ✅ | ✅ |
| `exiftool` | 🩹 | — | 🩹 |
| `eza` | ✅ 📌 | — | ✅ |
| `fd` | ✅ | ✅ | ✅ |
| `ffmpeg` | 🩹 | — | 🩹 |
| `file` | 🩹 | — | 🩹 |
| `findutils` | ✅ | ✅ | ✅ |
| `fira-code` | ✅ | ✅ | ✅ |
| `flac` | ✅ | ✅ | ✅ |
| `flex` | ✅ | ✅ | ✅ |
| `fzf` | ✅ | ✅ | ✅ |
| `gawk` | ✅ | ✅ | ✅ |
| `gdb` | ✅ 📌 | ✅ 📌 | — |
| `gdu` | 🩹 | — | ✅ |
| `gettext` | ✅ | ✅ | ✅ |
| `gh` | 🩹 | ✅ | ✅ |
| `ghostscript` | 🩹 | — | 🩹 |
| `git` | 🩹 | — | — |
| `git-absorb` | ✅ 📌 | — | ✅ |
| `git-extras` | ✅ | ✅ | ✅ |
| `git-filter-repo` | 🩹 | — | 🩹 |
| `git-lfs` | 🩹 | — | ✅ |
| `glab` | ✅ | ✅ | ✅ |
| `gnugrep` | ✅ | ✅ | ✅ |
| `gnumake` | ✅ | ✅ | ✅ |
| `gnupatch` | ✅ | ✅ | ✅ |
| `gnupg` | ✅ | ✅ | ✅ |
| `gnused` | ✅ | ✅ | ✅ |
| `gnutar` | ✅ 📌 | — | ✅ |
| `go` | 🩹 | — | — |
| `go-task` | ✅ | ✅ | ✅ |
| `go-tools` | ✅ | ✅ | ✅ |
| `gocryptfs` | 🩹 | — | — |
| `gofumpt` | ✅ | ✅ | ✅ |
| `golangci-lint` | ✅ | ✅ | ✅ |
| `gomodifytags` | ✅ | ✅ | ✅ |
| `gopls` | ✅ | ✅ | ✅ |
| `goreleaser` | ✅ | ✅ | ✅ |
| `gost` | ✅ | ✅ | ✅ |
| `gotests` | ✅ | ✅ | ✅ |
| `gotools` | ✅ | — | ✅ |
| `govulncheck` | ✅ | ✅ | ✅ |
| `graphviz` | 🩹 | — | — |
| `gzip` | ✅ | ✅ | ✅ |
| `hurl` | 🩹 | 🩹 | 🩹 |
| `imagemagick` | 🩹 | — | 🩹 |
| `impl` | ✅ | ✅ | ✅ |
| `indent` | ✅ | ✅ | — |
| `inetutils` | ✅ | ✅ | ✅ |
| `jbig2enc` | 🩹 | 🩹 | 🩹 |
| `jq` | ✅ | ✅ | ✅ |
| `kopia` | ✅ | ✅ | ✅ |
| `krb5` | ✅ | ✅ | 🩹 |
| `lark-cli` | ✅ | ✅ | ✅ |
| `lefthook` | ✅ | ✅ | ✅ |
| `less` | ✅ | ✅ | ✅ |
| `libarchive` | ✅ | ✅ | ✅ |
| `libavif` | 🩹 | 🩹 | 🩹 |
| `libheif` | 🩹 | 🩹 | 🩹 |
| `libjpeg` | ✅ | ✅ | ✅ |
| `libjxl` | 🩹 | — | 🩹 |
| `libtiff` | ✅ | ✅ | ✅ |
| `libtool` | 🩹 | — | 🩹 |
| `libwebp` | ✅ | ✅ | ✅ |
| `lsof` | ✅ | ✅ | ✅ |
| `lua5_5` | ✅ | ✅ | — |
| `lxgw-wenkai` | ✅ | ✅ | ✅ |
| `m4` | ✅ | ✅ | ✅ |
| `makeself` | 🩹 | — | 🩹 |
| `man` | ✅ | ✅ | — |
| `maturin` | ✅ | ✅ | ✅ |
| `mcfly` | ✅ | ✅ | ✅ |
| `miniserve` | ✅ | ✅ | ✅ |
| `mise` | 🩹 | — | — |
| `ncdu` | 🩹 | 🩹 | 🩹 |
| `ncdu_1` | ✅ | ✅ | ✅ |
| `nerd-fonts-fira-code` | ✅ | ✅ | ✅ |
| `nerd-fonts-ubuntu-mono` | ✅ | ✅ | ✅ |
| `netcat` | 🩹 | ✅ | ✅ |
| `netron` | 🩹 | — | 🩹 |
| `nil` | 🩹 | 🩹 | — |
| `ninja` | ✅ | ✅ | ✅ |
| `nixcache` | ✅ | ✅ | ✅ |
| `nixfmt` | ✅ | ✅ | ✅ |
| `openssh_gssapi` | 🩹 | — | — |
| `openssl` | 🩹 | ✅ | ✅ |
| `oras` | ✅ | ✅ | ✅ |
| `osv-scanner` | ✅ | ✅ | ✅ |
| `oxfmt` | 🩹 | 🩹 | 🩹 |
| `oxlint` | 🩹 | 🩹 | 🩹 |
| `parallel` | 🩹 | — | 🩹 |
| `patchelf` | ✅ 📌 | — | ✅ |
| `perl` | 🩹 | — | 🩹 |
| `pixi` | ✅ | — | ✅ |
| `pkgconf` | 🩹 | — | 🩹 |
| `pnpm` | 🩹 | — | ✅ |
| `poppler` | 🩹 | — | 🩹 |
| `postgresql` | 🩹 | — | 🩹 |
| `procs` | ✅ | ✅ | ✅ |
| `qpdf` | ✅ | ✅ | ✅ |
| `radare2` | 🩹 | — | — |
| `rclone` | ✅ | ✅ | ✅ |
| `restic` | 🩹 | 🩹 | 🩹 |
| `revive` | ✅ | ✅ | ✅ |
| `rime-plugins` | 🩹 | — | 🩹 |
| `ripgrep` | ✅ | — | ✅ |
| `rizin` | 🩹 | — | — |
| `rsync` | ✅ | ✅ | 🩹 |
| `ruff` | ✅ | ✅ | ✅ |
| `rumdl` | 🩹 | 🩹 | 🩹 |
| `scc` | ✅ | ✅ | ✅ |
| `shellcheck` | ✅ | ✅ | ✅ |
| `shfmt` | ✅ | ✅ | ✅ |
| `smartmontools` | — | — | 🩹 |
| `sops` | ✅ | ✅ | ✅ |
| `sqlite` | ✅ | ✅ | ✅ |
| `starship` | ✅ | ✅ | ✅ |
| `sudo` | 🩹 | — | — |
| `supercronic` | ✅ | ✅ | ✅ |
| `swiftlint` | ✅ | ✅ | 🩹 |
| `tesseract` | 🩹 | — | 🩹 |
| `tmux` | ✅ | ✅ | — |
| `tmux-plugins` | 🩹 | — | 🩹 |
| `tokei` | ✅ | ✅ | ✅ |
| `tree` | ✅ | ✅ | ✅ |
| `tsgolint` | 🩹 | 🩹 | 🩹 |
| `ty` | ✅ | — | ✅ |
| `typescript` | ✅ | ✅ | ✅ |
| `tzdata` | ✅ | ✅ | ✅ |
| `unzip` | ✅ | ✅ | ✅ |
| `util-linux` | 🩹 | ✅ | ✅ |
| `uv` | ✅ | ✅ | ✅ |
| `vim` | 🩹 | — | 🩹 |
| `vim-plugins` | 🩹 | — | 🩹 |
| `watchexec` | ✅ | ✅ | ✅ |
| `wget` | 🩹 | — | 🩹 |
| `xxd` | ✅ | ✅ | ✅ |
| `xz` | ✅ | ✅ | ✅ |
| `yazi` | ✅ | ✅ | ✅ |
| `yq` | ✅ | ✅ | ✅ |
| `zellij` | ✅ | ✅ | — |
| `zip` | ✅ | ✅ | ✅ |
| `zsh` | 🩹 | — | 🩹 |
| `zsh-plugins` | 🩹 | — | 🩹 |
| `zstd` | ✅ | ✅ | ✅ |

## Linux only

`clang-tools-<major>` 提供 `clang-format-<major>` 和 `clang-tidy-<major>`，
可同时安装多个版本。
`clang-tidy` 随包携带 Clang builtin headers，标准库和系统头文件仍由项目的
compiler 配置提供。

`monit` 保留 TLS 和 IPv6，不启用 PAM。在配置里设置 `set daemon <seconds>` 后，
可用 `monit -I -c <monitrc>` 前台运行，由 s6 等外部服务管理器监督。
`tetragon` 提供 agent、`tetra` 和配套 BPF 对象，运行需要宿主内核的 eBPF 支持和相应权限。
两者均不安装服务单元。

| Package | Linux x86_64 | Linux ARM64 |
| --- | :---: | :---: |
| `atop` | 🩹 | — |
| `buildah` | 🩹 | — |
| `busybox` | 🩹 | — |
| `clang-tools-23` | 🩹 📌 | — |
| `clang18` | ✅ 📌 | ✅ 📌 |
| `clang19` | ✅ | ✅ |
| `clang20` | ✅ | ✅ |
| `clang21` | 🩹 | ✅ |
| `clang22` | 🩹 | ✅ |
| `copyparty` | 🩹 | — |
| `cronie` | ✅ | ✅ |
| `dool` | 🩹 | — |
| `ethtool` | ✅ | ✅ |
| `execline` | 🩹 | 🩹 |
| `fuse3` | ✅ | ✅ |
| `glibcLocales` | ✅ | ✅ |
| `iproute2` | ✅ | ✅ |
| `iptables` | ✅ | ✅ |
| `iputils` | ✅ | ✅ |
| `libcap` | ✅ | ✅ |
| `lld_18` | ✅ 📌 | ✅ 📌 |
| `lld_19` | ✅ | ✅ |
| `lld_20` | ✅ | ✅ |
| `lld_21` | ✅ | ✅ |
| `lld_22` | ✅ | ✅ |
| `lsb-release` | ✅ | ✅ |
| `monit` | 🩹 | — |
| `nettools` | ✅ | ✅ |
| `numactl` | ✅ | ✅ |
| `podman5` | 🩹 | — |
| `podman5-rootless` | 🩹 | — |
| `podman6` | 🩹 | — |
| `podman6-rootless` | 🩹 | — |
| `procps` | ✅ | ✅ |
| `protobuf_23` | ✅ 📌 | ✅ 📌 |
| `protobuf_24` | ✅ 📌 | ✅ 📌 |
| `protobuf_25` | ✅ | ✅ |
| `protobuf_26` | ✅ 📌 | ✅ 📌 |
| `protobuf_27` | ✅ | ✅ |
| `protobuf_28` | ✅ 📌 | ✅ 📌 |
| `protobuf_29` | ✅ | ✅ |
| `protobuf_3_8_0` | ✅ 📌 | ✅ 📌 |
| `protobuf_3_9_2` | 🩹 | — |
| `protobuf3_20` | ✅ 📌 | ✅ 📌 |
| `protobuf3_21` | ✅ 📌 | ✅ 📌 |
| `python311` | 🩹 | — |
| `python312` | 🩹 | — |
| `python313` | 🩹 | — |
| `python314` | 🩹 | — |
| `python315` | 🩹 | — |
| `qemu-user` | ✅ | ✅ |
| `s6` | 🩹 | 🩹 |
| `s6-dns` | 🩹 | 🩹 |
| `s6-linux-init` | 🩹 | 🩹 |
| `s6-linux-utils` | 🩹 | 🩹 |
| `s6-networking` | 🩹 | 🩹 |
| `s6-portable-utils` | 🩹 | 🩹 |
| `s6-rc` | 🩹 | 🩹 |
| `shadow` | 🩹 | — |
| `strace` | ✅ | ✅ |
| `su` | 🩹 | — |
| `tetragon` | 🩹 | — |

## macOS only

| Package | macOS ARM64 |
| --- | :---: |
| `colima` | ✅ 📌 |
| `lima` | ✅ |

平台接线数据来源：[上游选择](../packages/upstream.nix)、[本地接线](../packages/default.nix)及
独立工具 workflow。修改包、平台接线或产品族平台边界时同步本表。
