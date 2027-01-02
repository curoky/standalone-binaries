# Linux 回归表

<!-- markdownlint-disable MD013 -->

记录 x86_64-linux 的本地定制，以及两个 Linux 平台共用的 upstream manifest 选择。
`aarch64-linux` 可复用已有修正，实际接入范围与停用原因见[专表](linux-aarch64.md)。表格约定、
状态/定制图例与批量回归命令见 [`AGENTS.md`](AGENTS.md)。

Podman 的 rootful systemd 与 rootless s6 packaging 产品边界分别见
[`packages/podman/DESIGN.md`](../../packages/podman/DESIGN.md) 和
[`packages/podman-rootless/DESIGN.md`](../../packages/podman-rootless/DESIGN.md)。

| 包 | 定制 | 回归 | 原因与保留边界 | 回归判据 | 已测 unstable | 来源 |
| --- | --- | --- | --- | --- | --- | --- |
| `7zz` | 📌 `26.05` | ✅ | unstable 7zip 26.06 + GCC 16 链接 `7z.so` 时，x86_64 的静态 CRT 与 ARM64 的静态 libstdc++ 都有非 PIC 重定位；`26.05` 提供 GCC 15.3.0 与 7zip 26.04 | 两个 Linux 架构用 unstable 构建并满足 musl-static portability | c4761e97a7a1 | `packages/upstream.nix` |
| `autoconf` | 📦 本地 | ❌ | 相对路径 wrappers 定位配套脚本 | 上游入口无需 Nix store 路径时再评估 | — | `packages/autoconf/` |
| `aria2` | 📦 `bin` output | ❌ | 从独立 `bin` output 发布 `aria2c` | 保留 CLI 输出选择 | — | `packages/upstream.nix` |
| `atop` | 🩹 + 📦 本地 | 🟡 | 显式启用 ncurses 宽字符声明；避开不支持静态构建的 systemd，服务由外部管理 | 上游正确启用宽字符声明后删除编译参数；保留无服务集成的输出 | cdaea047fcab | `packages/atop/` |
| `atuin` | 🩹 本地 | ✅ | Luau/`smolqlite` 在 musl 下链接静态 libstdc++ 需要 `relocation-model=static`，并通过 `-lgcc` 解析 `__extendbfsf2` | stock 无需这两项参数即可通过完整 artifact 校验和搬迁后的 history 操作时删除 override | c4761e97a7a1 | `packages/regression/atuin/` |
| `automake` | 📦 本地 | ❌ | 相对路径 wrappers 定位配套脚本 | 上游入口无需 Nix store 路径时再评估 | — | `packages/automake/` |
| `buildah` | 🩹 本地 | ✅ | 纯 Go OpenPGP 避开完整 GnuPG 静态失败（master 经 nixpkgs#569524 已修复 OpenLDAP Cyrus SASL，但完整 GnuPG 仍受阻于 `pcsclite` 2.5.4 缺失 `doc` output 与 `gnutls` 3.8.14 的 `disallowedReferences`） | stock `buildah-unwrapped` 使用静态兼容的签名 backend 通过完整 artifact 流程 | cdaea047fcab | `packages/regression/buildah/` |
| `graphite2-build-python` | 🩹 共享 producer scope | ✅ | FFmpeg、ImageMagick、Poppler、Tesseract 的组合 build-only Python 环境丢失 splice metadata，显式使用 native Python；native-input 门禁保留 | stock 正确选择 build-platform Python 后删除 override | cdaea047fcab | `packages/regression/graphite2/`, `packages/default.nix` |
| `eza` | 📌 `26.11` | ✅ | unstable 的 `llhttp` 9.5.0 在 x86_64 启用 SSE4.2 调度并引用 `libgcc` 的 `__cpu_model`，导致 Rust musl `-nodefaultlibs` 静态链接失败；`26.11` 提供同版本 0.23.5 与 `llhttp` 9.4.4 | unstable `pkgsStatic.eza` 静态链接并通过完整 artifact 验证后删除 pin | c4761e97a7a1 | `packages/upstream.nix` |
| `libbsd` | 🩹 共享 producer scope | ✅ | `explicit_bzero` 单测按 musl 静态 `SIGSTKSZ`（2048）分配 `sigaltstack`，在 AVX-512 宿主内核上小于最小信号栈；仅放大测试栈并保留全部 checks，供 `shadow`、`su`、`util-linux` 使用 | 上游按足够信号栈运行 `explicit_bzero` 且消费方完整 artifact 通过后删除 | c4761e97a7a1 | `packages/regression/libbsd/`, `packages/default.nix` |
| `libressl` | 🩹 共享 producer scope | ✅ | `explicit_bzero` 单测按 musl 静态 `SIGSTKSZ`（2048）分配 `sigaltstack`，在 AVX-512 宿主内核上中止；仅放大测试栈并保留全部 CTest，供 `netcat`、`s6-networking` 使用 | 上游按足够信号栈运行 `explicit_bzero` 且消费方完整 artifact 通过后删除 | c4761e97a7a1 | `packages/regression/libressl/`, `packages/default.nix` |
| `gdu` | 🩹 本地 | ✅ | 输出错误测试改用确定失败路径（6.0.0 已重构顶层分析器，移除 WaitGroup patch）；保留全部 checks | stock 错误路径测试不依赖根目录权限且完整 artifact 通过后删除 | c4761e97a7a1 | `packages/regression/gdu/` |
| `git-absorb` | 📌 `26.11` | ✅ | unstable 的 `llhttp` 9.5.0 在 x86_64 启用 SSE4.2 调度并引用 `libgcc` 的 `__cpu_model`，导致 Rust musl `-nodefaultlibs` 静态链接失败；`26.11` 提供同版本 0.9.0 与 `llhttp` 9.4.4 | unstable `pkgsStatic.git-absorb` 静态链接并通过完整 artifact 验证后删除 pin | c4761e97a7a1 | `packages/upstream.nix` |
| `git-lfs` | 🩹 本地 | ✅ | preBuild 与 goModules 的 man-page generator 需 native Go/CGO=0；仅关闭 CGO 仍继承 cross Go 外链默认值并缺 runtime/cgo 与 gcc；target 保持上游链接与 checks | stock generator 正确区分 host/target Go 配置后删除 | c4761e97a7a1 | `packages/regression/git-lfs/`, `packages/default.nix` |
| `go-build-tool` | 🩹 公共 package-set patch | ✅ | 默认及版本化 `buildGoModule` 的 native Go 移除三个资源路径 patch；未移除时 Age 最终二进制仍嵌入失效的 tzdata/IANA store 路径 | stock native Go 不再向 consumer 嵌入 store 资源路径 | cdaea047fcab | `packages/regression/go-build-tool/`, `packages/static-build-tools.nix` |
| `busybox` | 🩹 + 📦 本地 | 🟡 | udhcpc 与配套脚本改为 sibling 相对定位 | 上游支持可搬运资源定位后删 patch；保留脚本 packaging | cdaea047fcab | `packages/busybox/` |
| `clang-tools-23` | 📌 `26.11` + 📦 本地 | 🟡 | unstable 的 LLVM 23.1.7 静态链接 `libedit.a` 时缺少 termcap 符号，`26.11` 提供 23.1.6；只发布瘦身的 `clang-format-23`、`clang-tidy-23` 与 builtin headers；移除 nixpkgs 的绝对 CLANG_RESOURCE_DIR，让 clang-tidy 相对定位 headers | unstable 通过静态源码构建与完整 artifact 验证后删除 pin；nixpkgs 不再写入绝对资源路径后删除 flag 过滤；保留版本化工具产物 | c4761e97a7a1 | `packages/default.nix`, `packages/clang-tools/` |
| `clang18` | 📌 `26.05` + 📦 output 选择 | ❌ | unstable 已移除 `llvmPackages_18`，固定到 `26.05`；x86_64 合并上游 out/lib 定位 builtin headers | 多版本发布与完整输出是产品边界，不属去 pin 回归 | 23bf3288d87f | `packages/upstream.nix` |
| `clang19–20` | 📦 output 选择 | ❌ | x86_64 合并上游 out/lib，让 compiler 能在搬迁后定位 builtin headers | CLI 与 builtin headers 的完整输出是产品边界 | — | `packages/upstream.nix` |
| `clang21–22` | 🩹 + 📦 本地 | 🟡 | 移除 nixpkgs 的绝对 CLANG_RESOURCE_DIR，恢复 LLVM 相对资源定位；合并 out/lib 资源 | stock compiler 与 helpers 在搬迁后能编译包含 builtin headers 的源码后删除 override；保留完整输出 | — | `packages/clang/` |
| `cloc` | 📦 本地 | ❌ | sibling Perl wrapper 使 install check 在无 sibling runtime 的沙箱中不可运行 | runtime packaging 与对应的 check 边界必须保留 | — | `packages/perlPackages/cloc.nix` |
| `cmake_3_27_9` | 📌 源码版本 + 🩹 | 🟡 | 保留 cstdint patch 与 BUILD_TESTING=false；版本化 output 和禁用 OpenSSL/curses 是产品选择 | 上游支持该源码版本的编译和静态 shared-module tests 后删除构建修正 | cdaea047fcab | `packages/cmake/3_27_9/` |
| `cmake_4_1_2` | 📌 源码版本 + 🩹 | 🟡 | BUILD_TESTING=false 避开静态 CRT 的 shared-module 重定位失败；版本化 output、--no-system-libs 与禁用 OpenSSL/curses 是产品选择 | 上游支持静态 shared-module tests 后删除检查修正 | cdaea047fcab | `packages/cmake/4_1_2/` |
| `copyparty` | 📦 本地 | ❌ | 纯 Python + sibling runtime + 功能裁剪 | sibling runtime、依赖裁剪和功能边界属 packaging | — | `packages/pythonPackages/copyparty.nix` |
| `crun` | 🩹 Podman 内部依赖 | 🟡 | 静态依赖裁剪避开 elfutils/systemd，namespace/cgroup checks 在 cross sandbox 中仍失败；Python bindings 使用上游默认值 | 逐项恢复 features/checks，保持 musl-static | cdaea047fcab | `packages/regression/crun/` |
| `curl` | 📦 本地 | ❌ | 编译期通过 `--with-ca-embed` 内嵌 CA bundle 并关闭默认宿主 CA 路径，无需 wrapper | 自包含证书定位是 packaging | — | `packages/curl/` |
| `dool` | 📦 本地 | ❌ | Python sibling runtime wrapper，默认追加 `--bytes` | runtime 与产品默认行为必须保留 | — | `packages/pythonPackages/dool.nix` |
| `execline` | 🩹 本地 | 🟡 | 去 baked prefix patch | 输出无 store 路径 | cdaea047fcab | `packages/s6Packages/execline.nix` |
| `exiftool` | 📦 本地 | ❌ | sibling Perl wrapper 与模块 bundling 使 install check 在构建沙箱中不可运行 | runtime packaging 与对应的 check 边界必须保留 | — | `packages/perlPackages/` |
| `file` | 🩹 + 📦 本地 | 🟡 | version check 直指真实二进制；wrapper 相对定位 `magic.mgc` | 上游检查可兼容 wrapper 后删除检查修正；资源定位必须保留 | cdaea047fcab | `packages/file/` |
| `ffmpeg` | 🩹 本地 | 🟡 | 裁剪 static-unsupported 依赖链、libbluray、LAME decoder、x265 multibit；修正 libdvdread musl `off64_t` 与 SoXR/libssh/SVT-AV1/x265 静态产物；Rubber Band 仅构建滤镜所需的库，Boost.Test 用静态测试入口 | 逐 feature 恢复并去掉依赖 override，保持 musl-static、无 store 引用 | cdaea047fcab | `packages/regression/ffmpeg/linux.nix` |
| `gdb` | 📌 `25.11` | ✅ | unstable 的 Expect 错选 target Tcl，正式 native-input 门禁失败，raw probe 仍链接失败于 `tclStubsPtr` | unstable 的 dejagnu/expect 可构建并通过最终 artifact 验证后删除 pin | c4761e97a7a1 | `packages/upstream.nix` |
| `gh` | 🩹 本地 | ✅ | token refresh 测试加载 America/New_York；仅在 checks 提供 tzdata 和 ZONEINFO，避免依赖 compiler 内置 store 数据路径 | stock 显式提供测试时区数据且全部 checks/artifact 通过后删除 | c4761e97a7a1 | `packages/regression/gh/` |
| `git` | 🩹 本地 | 🟡 | musl install checks、error 符号与静态传递链接修正；去链接 flags 虽构建通过却丢失 HTTP helpers；保留相对资源 wrapper | 逐项删构建 workaround，保留 wrapper | cdaea047fcab | `packages/git/` |
| `git-annex` | ⏸️ 未接入 x86_64 | 🟡 | 静态 bup 无法求值；移除该探测后，GHC 外部解释器加载第二份 musl 分配器，在 `wai-app-static` 的 Template Haskell splice 中崩溃；最小 `file-embed` 用例可复现 | 通过 musl 静态 Haskell 依赖构建、完整 artifact 与搬迁后的 Git annex 测试 | cdaea047fcab | `packages/default.nix` |
| `git-filter-repo` | 📦 本地 | ❌ | Python sibling runtime | runtime packaging 不会因上游构建修复消失 | — | `packages/pythonPackages/git-filter-repo.nix` |
| `ghostscript` | 🩹 本地 | ✅ | 改用静态 `gs` target，跳过不存在的 `gsx` check | `pkgsStatic.ghostscript_headless` 直接生成可搬运静态 `gs` 后删除 override | c4761e97a7a1 | `packages/regression/ghostscript/` |
| `graphviz` | 🩹 + 📦 本地 | 🟡 | 关闭 LTDL/GIF/TIFF/WebP 等 + 相对字体入口 | stock 直接 musl-static 后删编译 workaround；入口/字体/CLI packaging 保留 | cdaea047fcab | `packages/graphviz/` |
| `gnutar` | 📌 `25.11` | ✅ | `26.05+` 的静态 `libacl` 2.4.0 导出 `xattrat` 符号，与 `gnutar` 1.35 内置 gnulib 在静态链接时冲突；`25.11` 提供同版本 1.35 与 `acl` 2.3.2 | unstable `pkgsStatic.gnutar` 无符号冲突且保留 ACL/xattr 并通过完整 artifact 验证后删除 pin | c4761e97a7a1 | `packages/upstream.nix` |
| `go` | 🩹 + 📦 本地 | 🟡 | musl-static compiler；stock bootstrap 仍生成失效 compiler 路径，race 不外链仍报 hole in findfunctab；保留默认配置和 race 修正，移除测试专用 dynamic ELF fixtures | 上游 race link mode 正确后删 linker 修正；SDK 默认值、资源布局与严格 ELF 门禁保留 | 2786a2a72088 | `packages/go/` |
| `gocryptfs` | 🩹 本地 | ✅ | 仅去掉可选的 libfido2，避开其 pcsclite 依赖（2.5.4 静态构建未生成 `doc` output）；OpenSSL 用上游输入和正常 pkg-config hook | 上游 pcsclite 可构建，且完整 artifact 通过 OpenSSL FUSE 挂载和读写后删除 | c4761e97a7a1 | `packages/regression/gocryptfs/` |
| `gpgme` | 🩹 Podman 内部依赖 | 🟡 | `gnupgMinimal` + `doCheck=false`（master 经 nixpkgs#569524 已修复 OpenLDAP，但完整 GnuPG 仍受阻于 `pcsclite` 2.5.4 缺失 `doc` output 与 `gnutls` 3.8.14 的 `disallowedReferences`；`gnupgMinimal` 缺 `gpg-agent` 导致 checks 失败） | 恢复完整 GnuPG 与 checks，保持 musl-static | cdaea047fcab | `packages/regression/gpgme/` |
| `hurl` | 📦 本地 | ❌ | 随包携带 CA bundle，wrapper 相对定位并保留显式证书选项 | 保留搬迁后的默认 HTTPS 证书验证 | — | `packages/hurl/` |
| `imagemagick` | 🩹 + 📦 本地 | 🟡 | 修正 Potrace cross getopt 误判，关闭静态构建失败的四项 delegate，并嵌入 zero-configuration 资源 | 逐项恢复 stock 依赖；保留可搬运配置，ImageMagick 完整 artifact 通过 | cdaea047fcab | `packages/imagemagick/linux.nix` |
| `jbig2enc` | 🩹 本地 | ✅ | stock `pkgsStatic.jbig2enc` 为辅助脚本 `jbig2topdf.py` 在 `buildInputs` 中引入目标 `python3`，触发完整静态 Python 构建并在 `bin/` 残留 Python 脚本；且 `configure.ac` 在 `PKG_CHECK_MODULES` 之前用 `AC_CHECK_LIB` 探测 `leptonica` 且未传入静态传递库，导致静态探测和链接失败；局部置空 `python3`、删除 `jbig2topdf.py`，并经 `pkg-config --static --libs lept` 补齐静态依赖 | stock `pkgsStatic.jbig2enc` 无需本地修正即构建不含 Python 脚本的纯静态 `jbig2` 并通过完整 artifact 校验后删除 | c4761e97a7a1 | `packages/regression/jbig2enc/`, `packages/default.nix` |
| `libavif` | 🩹 本地 | ✅ | stock `pkgsStatic.libyuv` 无条件构建并安装 `libyuv.so` 导致 musl 静态链接失败；stock `libavif` 硬编码 `-DBUILD_SHARED_LIBS=ON` 并启用 `gdk-pixbuf` 动态插件和 store thumbnailer wrapper，且 `postFixup` 依赖仅在共享库安装的 `libavif-config.cmake`；局部关闭 `libyuv` 共享目标并构建纯静态 CLI（`avifenc`/`avifdec`/`avifgainmaputil`） | stock `pkgsStatic.libyuv` 与 `pkgsStatic.libavif` 无需本地修正即通过全部 checks 与静态 artifact 校验后删除 | c4761e97a7a1 | `packages/regression/libavif/` |
| `libheif` | 🩹 本地 | ✅ | stock `pkgsStatic.rav1e` 在 `cargo cinstall` 尝试安装不存在的 `librav1e.so`（且上游 `libheif` 默认 `WITH_RAV1E=OFF`）；stock `pkgsStatic.x265` 在 `postInstall` 删除静态 `.a`；上游构建共享库、启用含 Nix store `PLUGIN_DIRECTORY` 的插件加载并构建 `gdk-pixbuf` 动态插件；局部置空 `rav1e`、复用 `x265` 多位深静态归档并修补 `FindX265.cmake`，关闭共享库、插件加载与 `gdk-pixbuf`，导出纯静态 `bin` CLI（`heif-enc`/`heif-dec`/`heif-info`/`heif-thumbnailer`） | stock `pkgsStatic.rav1e`、`pkgsStatic.x265` 与 `pkgsStatic.libheif` 无需本地修正即构建含 HEIC/AVIF 编解码且无 store 路径与动态插件的静态 CLI 后删除 | c4761e97a7a1 | `packages/regression/libheif/`, `packages/default.nix` |
| `libjxl` | 🩹 本地 | ✅ | stock `pkgsStatic.libjxl` 默认 `enablePlugins = true`，会构建无法在 musl 静态链接的共享模块 `libpixbufloader-jxl.so`（且 `enablePlugins = false` 时仍保留 `gdk-pixbuf` 输入）；`lib/jxl.cmake` 把 `brotlienc` 排在含 `brotlicommon` 的 `JPEGXL_DEC_INTERNAL_LIBS` 之后，导致静态链接 `encode_oneshot` 时缺少 `libbrotlicommon.a` 符号；局部关闭 `enablePlugins` 并移除 `gdk-pixbuf`，调整 `JPEGXL_INTERNAL_LIBS` 中 `brotlienc` 顺序，导出纯静态 `bin` CLI（`cjxl`/`djxl`/`jxlinfo`/`jxltran`） | stock `pkgsStatic.libjxl` 无需本地修正即通过全部 checks 并构建无共享插件与 store 路径的静态 CLI 后删除 | c4761e97a7a1 | `packages/regression/libjxl/`, `packages/default.nix` |
| `libtool` | 📦 本地 | ❌ | 改写 `libtoolize` 的 baked data paths | 相对资源定位必须保留 | — | `packages/libtool/` |
| `lld_18` | 📌 `26.05` | ❌ | unstable 已移除 `llvmPackages_18`/`lld_18`，固定到 `26.05` | 多版本发布是产品决策，不属去 pin 回归 | 23bf3288d87f | `packages/upstream.nix` |
| `makeself` | 📦 本地 | ❌ | wrapper 相对定位 header 资源 | 可搬运资源定位必须保留 | — | `packages/makeself/` |
| `mise` | 🩹 本地 | 🟡 | rustup 测试用不同 target，FHS 测试用 native tools，nextest 在 musl 构造器内通过 procfs 识别列表命令，避免并发重置 fixture；helper 从 PATH 查找 | 上游测试正确隔离 fixture 和构建工具、兼容 musl target 后逐项删 test workaround；保留 PATH portability patch | c555305170f8（nextest） | `packages/mise/` |
| `monit` | 🩹 + 📦 本地 | 🟡 | 静态构建关闭 PAM，显式启用 IPv6 并接入拆分的静态 OpenSSL 输出；包内 CA 证书随二进制搬迁 | 上游静态构建保留 TLS 和 IPv6 后逐项删除修正；保留可搬迁的 CA | cdaea047fcab | `packages/monit/` |
| `ncdu` | 🩹 本地 | ✅ | nixpkgs 的 `zig` setup hook 未向跨 musl 静态构建传递 `-Dtarget=<cpu>-linux-musl`，导致 `zig build` 回落到宿主机 glibc `native-native` target，生成 musl 缺失的 `*64`/`arc4random_buf` 符号链接失败；显式追加 `-Dtarget` | stock `pkgsStatic.ncdu` 在两套 Linux musl 跨编译静态集上无需追加 `-Dtarget` 即通过完整构建与 artifact 校验后删除 | c4761e97a7a1 | `packages/regression/ncdu/`, `packages/default.nix` |
| `netron` | 📦 本地 | ❌ | wheel 重打包并绑定 sibling/宿主 Python | runtime packaging 必须保留 | — | `packages/pythonPackages/netron.nix` |
| `nil` | 🩹 formatter 路径 | ✅ | nixpkgs 在编译期嵌入 nixfmt store 路径；清除该变量以恢复上游 PATH 默认值，nixfmt 仍需分别安装 | stock 默认 formatter 不依赖 store 路径，搬迁后的默认与显式配置格式化均通过后删除 | c4761e97a7a1 | `packages/regression/nil/`, `packages/default.nix` |
| `openssh_gssapi` | 🩹 + 📦 本地 | ❌ | 相对定位 helpers + 关预认证 sandbox（QEMU 拒 seccomp） | 可搬运 helper 定位与跨架构 SSH 必须保留 | — | `packages/openssh_gssapi/` |
| `openssl` | 🩹 + 📦 本地 | 🟡 | c_rehash 的 binary wrapper 动态链接并硬编码 store 入口；打包 etc 配置，独立 shell 脚本以相对入口运行 openssl/rehash | stock wrapper 静态链接且能搬迁定位 openssl 与默认配置后删除包装 | cdaea047fcab | `packages/openssl/` |
| `oxfmt` / `oxlint` | 📦 本地 | ❌ | nixpkgs 构建 npm 版（Node.js wrapper + N-API addon）；改为编译上游 GitHub release 同款纯 Rust CLI，版本、源码和 vendor 依赖沿用 nixpkgs | 不依赖 Node.js 的单文件 CLI 是产品边界 | — | `packages/oxc/` |
| `pkgconf` | 📦 本地 | ❌ | 使用 unwrapped 入口避开 Nix cross wrapper；Linux 使用 Meson 参数设置 /usr、/usr/local 搜索目录与 personality 路径 | unwrapped 入口与 FHS 搜索目录是 standalone 产品配置 | — | `packages/pkgconf/` |
| `poppler` | 🩹 + 📦 本地 | 🟡 | minimal CLI 避开 NSS/p11-kit，并补齐私有静态链接库；保留相对字体/数据包装，Linux 已恢复 OpenJPEG 与完整 checks | 静态链接修正逐项回归；minimal CLI profile 保留；可搬运资源打包保留 | cdaea047fcab | `packages/poppler/` |
| `parallel` | 📦 本地 | ❌ | 多入口 sibling Perl wrappers | runtime packaging 必须保留 | — | `packages/perlPackages/parallel.nix` |
| `patchelf` | 📌 `25.05` | ✅ | unstable check `__TMC_END__` relocation 失败 | Linux 用 unstable 并满足 musl-static portability | c4761e97a7a1 | `packages/upstream.nix` |
| `perl` | 🩹 + 📦 本地 | 🟡 | 注入 Compress::Raw::Lzma + IO::Compress::Brotli 静态 XS + wrapper | 只删 stock 已覆盖的依赖/link patch | 2786a2a72088 | `packages/perlPackages/` |
| `pnpm` | 🩹 本地 | ✅ | Rust 依赖的 host C helper 错误继承全局 `-static`，仅对该 helper 禁用此 flag | stock `pkgsStatic.pnpm` 的完整 artifact 流程通过 | c4761e97a7a1 | `packages/regression/pnpm/linux.nix` |
| `podman5` | 📌 源码版本 + 🩹 + 📦 本地 | 🟡 | 固定最新 5.x 维护版 5.8.9；去 systemd outputs、恢复静态 runc；packaging 见 Podman DESIGN.md | 分别回归编译修正；5.x 版本边界与 packaging 保留 | cdaea047fcab | `packages/podman/DESIGN.md`、`packages/podman/podman5.nix` |
| `podman5-rootless` | 📦 本地 | ❌ | per-user wrapper、宿主 ID-map 接口、状态与 s6 packaging | 独立 rootless 产品边界必须保留 | — | `packages/podman-rootless/` |
| `podman6` | 📌 + 🩹 + 📦 本地 | 🟡 | 固定 6.1.0、去 systemd outputs、恢复静态 runc；packaging 与产品边界见 podman DESIGN.md | 分别回归编译修正；6.1.0 版本与 packaging 保留 | cdaea047fcab | `packages/podman/DESIGN.md`、`packages/podman/podman6.nix` |
| `podman6-rootless` | 📦 本地 | ❌ | per-user wrapper、宿主 ID-map 接口、状态与 s6 packaging | 独立 rootless 产品边界必须保留 | — | `packages/podman-rootless/` |
| `postgresql` | 🩹 + 📦 本地 | 🟡 | `gccAsClang`、关 curl/gss、psql-only 边界 | 逐项删 workaround，保留 psql-only 输出 | cdaea047fcab | `packages/postgresql/` |
| `protobuf3_20` | 📌 `24.05` | ❌ | unstable 已删除该版本，去 pin 静默产出空包 | 只能改指现存别名（改变版本语义），不属去 pin 回归 | 624af665418d | `packages/upstream.nix` |
| `protobuf3_21` | 📌 `24.05` | ❌ | unstable 已改 throwing alias，去 pin eval 报错 | 只能改指现存别名（改变版本语义），不属去 pin 回归 | 624af665418d | `packages/upstream.nix` |
| `protobuf_23` | 📌 `24.05` | ❌ | unstable 已删除该版本，去 pin 静默产出空包 | 只能改指现存别名（改变版本语义），不属去 pin 回归 | 624af665418d | `packages/upstream.nix` |
| `protobuf_24` | 📌 `25.05` | ❌ | unstable 已 removed（throwing alias），去 pin eval 报错 | 只能改指现存别名（改变版本语义），不属去 pin 回归 | 624af665418d | `packages/upstream.nix` |
| `protobuf_26` | 📌 `25.05` | ❌ | unstable 已 removed（throwing alias），去 pin eval 报错 | 只能改指现存别名（改变版本语义），不属去 pin 回归 | 624af665418d | `packages/upstream.nix` |
| `protobuf_28` | 📌 `25.05` | ❌ | unstable 已 removed（throwing alias），去 pin eval 报错 | 只能改指现存别名（改变版本语义），不属去 pin 回归 | 624af665418d | `packages/upstream.nix` |
| `protobuf_3_8_0` | 📌 `22.11` | ❌ | 发布 protobuf 3.8.0；使用仍提供该版本的最新 channel | 仅在更新 channel 仍提供 3.8.0 且构建 portable 时前移 | — | `packages/upstream.nix` |
| `protobuf_3_9_2` | 📌 源码版本 | ❌ | 发布 protobuf 3.9.2；含该精确版本的 channel 均无法 musl-static 链接 | 新 channel 提供 3.9.2 且构建 portable 时切回 manifest | — | `packages/protobuf/3_9_2/` |
| `python311` | 📦 本地 | ❌ | 静态 CPython 与内建扩展模块 | 多版本静态 runtime 是产品决策 | — | `packages/pythonPackages/python/` |
| `python312` | 📦 本地 | ❌ | 静态 CPython 与内建扩展模块 | 多版本静态 runtime 是产品决策 | — | `packages/pythonPackages/python/` |
| `python313` | 📦 本地 | ❌ | 静态 CPython 与内建扩展模块 | 多版本静态 runtime 是产品决策 | — | `packages/pythonPackages/python/` |
| `python314` | 📦 本地 | ❌ | 静态 CPython 与内建扩展模块 | 多版本静态 runtime 是产品决策 | — | `packages/pythonPackages/python/` |
| `python315` | 📦 本地 | ❌ | 静态 CPython 与内建扩展模块 | 多版本静态 runtime 是产品决策 | — | `packages/pythonPackages/python/` |
| `radare2` | 📦 本地 | ❌ | stock 编译通过，但 baked prefix 使搬迁后类型库缺失；相对 wrapper 设置原生 `R2_PREFIX` | 上游按 executable 相对定位 SDB 数据后再评估包装 | — | `packages/radare2/` |
| `rime-plugins` | 📦 本地 | ❌ | 聚合多个 Rime 词库与转换结果 | 数据 bundle 是产品 | — | `packages/rime-plugins/` |
| `restic` | 📦 本地 | ❌ | 去除硬编码 Nix store 路径的 wrapper，恢复 SFTP、Rclone、FUSE helper 的 PATH 查找 | nixpkgs 提供保留 PATH 查找的 unwrapped output 后直接选用 | — | `packages/restic/` |
| `rizin` | 🩹 + 📦 本地 | 🟡 | native Python/Perl/CC、wrap 与 libdemangle 静态构建修正；恢复上游 portable 路径和相对 Meson 目录，x86.as 使用包内静态 GNU assembler | 上游逐项补齐后删除构建修正；保留资源和 helper portability | cdaea047fcab | `packages/rizin/` |
| `rumdl` | 🩹 本地 | ✅ | LSP code-block 测试调用 host `rustc` 编译临时 fixture 时找不到无前缀 `cc`；仅在 `preCheck` 追加 `buildPackages.stdenv.cc/bin` 到 `PATH`（避免 `nativeCheckInputs` 的 setup hook 污染 proc-macro 静态链接） | stock `pkgsCross` musl `pkgsStatic.rumdl` 无需额外 PATH 修正即通过全部 checks 与 artifact 校验后删除 | c4761e97a7a1 | `packages/regression/rumdl/`, `packages/default.nix` |
| `s6` | 🩹 本地 | 🟡 | 去 baked prefix patch | 输出无 store 路径 | cdaea047fcab | `packages/s6Packages/s6.nix` |
| `s6-dns`, `s6-linux-utils`, `s6-portable-utils` | 🩹 本地 | 🟡 | DNS helper、fstab 生成服务和 portable helper 从 PATH 找命令 | stock 搬迁后可调用对应 helper，生成的服务无 store 路径 | — | `packages/default.nix` |
| `s6-linux-init` | 🩹 + 📦 本地 | 🟡 | 移除硬编码 prefix，合并输出并从包内相对路径查找模板 | 产物与生成脚本无 store 路径，搬迁后 maker 能默认找到模板 | cdaea047fcab | `packages/s6Packages/s6-linux-init.nix` |
| `s6-networking` | 🩹 本地 | 🟡 | TCP/TLS helpers 从 PATH 查找，LibreSSL 使用宿主 `/etc/ssl` | 搬迁后可启动 TCP/TLS helpers 且保持宿主证书查找 | — | `packages/s6Packages/s6-networking.nix` |
| `s6-rc` | 🩹 本地 | 🟡 | 移除硬编码 helper prefix，默认 boot database 使用 `/etc/s6-rc/compiled/current` | 产物与生成服务无 store 路径 | cdaea047fcab | `packages/s6Packages/s6-rc.nix` |
| `su` | 🩹 + 📦 本地 | 🟡 | x86_64 经由局部 `libbsd` scope 避开 AVX-512 下 `explicit_bzero` 信号栈中止；与 `shadow` 分别发布 `su` output 是产品边界 | `libbsd` scope 移除后切回 `packages/upstream.nix`；保留独立 output | cdaea047fcab | `packages/regression/libbsd/`, `packages/default.nix` |
| `skaware-build-pkg-config` | 🩹 共享 producer scope | 🟡 | 整组 Skaware/s6 工具在局部 scope 注入无前缀 build-platform `pkg-config`（上游 `--with-pkgconfig=pkg-config` 找不到 cross 带前缀 wrapper）；保持原有各包输出与资源修正 | 上游改用带前缀 `PKG_CONFIG` 或无前缀 build-platform `pkg-config` 后删除 builder override | cdaea047fcab | `packages/regression/skaware-build-tools/`, `packages/default.nix` |
| `sudo` | 🩹 本地 | 🟡 | 去 pam（`--disable-pam`）纯静态；setuid 外部设置 | 上游 pam 可静态化后删 override；setuid 边界保留 | b4fd65b198c5 | `packages/regression/sudo/` |
| `tesseract` | 🩹 + 📦 本地 | 🟡 | Graphite2 使用共享 native Python scope；真实二进制与中英文最高精度 tessdata_best 使用相对 wrapper，其他模型由外部 TESSDATA_PREFIX 提供 | Graphite2 producer 可回归；可搬运 tessdata 定位和默认模型必须保留 | cdaea047fcab | `packages/tesseract/`, `packages/regression/graphite2/` |
| `tetragon` | 🩹 + 📦 本地 | 🟡 | Go 和 LLVM 仅在构建机运行；agent 从包内相对路径定位 BPF 对象 | 上游区分 native 构建工具后删除依赖修正；保留可搬迁的 BPF 对象定位 | c555305170f8 | `packages/tetragon/` |
| `tmux-plugins` | 📦 本地 | ❌ | 独立发布 `.tmux.conf` 数据 | 数据 bundle 是产品 | — | `packages/tmux-plugins/` |
| `util-linux` | 🩹 + 📦 本地 | 🟡 | x86_64 经由局部 `libbsd` scope 避开 AVX-512 下 `explicit_bzero` 信号栈中止；选择 bin 保留命令与 helpers 是产品边界 | `libbsd` scope 移除后切回 `packages/upstream.nix`；保留 bin output | cdaea047fcab | `packages/regression/libbsd/`, `packages/default.nix` |
| `vim` | 📦 本地 | ❌ | wrapper 相对设置 `VIMRUNTIME` | 可搬运 runtime 定位必须保留 | — | `packages/vim/` |
| `vim-plugins` | 📦 本地 | ❌ | 聚合固定 Vim plugins | plugin bundle 是产品 | — | `packages/vim-plugins/` |
| `wget` | 🩹 + 📦 本地 | 🟡 | `doCheck=false`（fuzzer segfault）+ CA wrapper packaging | 恢复 checks/build tool 后保留 CA packaging | c4761e97a7a1 | `packages/wget/` |
| `zsh` | 🩹 + 📦 本地 | 🟡 | 常用 optional modules 改为 `link=either`，支持 PTY、文件访问、PCRE、FD 等待与 profiling；FPATH wrapper/zshenv packaging | 上游静态包提供所选 modules 并通过功能验证后删 patch，保留 packaging | cdaea047fcab | `packages/zsh/` |
| `zsh-plugins` | 📦 本地 | ❌ | 聚合 oh-my-zsh、plugins，并预生成 atuin/starship plugin | plugin bundle 与预生成 shell integration 是产品 | — | `packages/zsh-plugins/` |
| `gd` (graphviz 内部) | 🩹 内部依赖 | ✅ | 关闭无法静态构建的 Xorg/image/fontconfig features（stock `libavif` → `libyuv` 静态构建失败） | stock 对应 static features 构建和链接通过后逐项恢复 | c4761e97a7a1 | `packages/graphviz/` |
| `lame` (ffmpeg 内部) | 🩹 内部依赖 | ✅ | decoder 向 archive 添加未声明的 mpg123 依赖；保留 MP3 encoder | stock decoder 正确声明 static 依赖且 FFmpeg artifact 通过后恢复 | cdaea047fcab | `packages/regression/lame/` |
| `libdvdread` (ffmpeg 内部) | 🩹 内部依赖 | ✅ | 7.1.1 公开头文件 `dvd_filesystem.h` 漏掉 musl 的 `off64_t` typedef，导致 `libdvdnav` 编译失败 | stock `libdvdread` 兼容 musl 且 `libdvdnav`/FFmpeg artifact 通过后删除 | cdaea047fcab | `packages/regression/ffmpeg/linux.nix` |
| `libssh` (ffmpeg 内部) | 🩹 内部依赖 | ✅ | libssh.pc 遗漏 crypto/zlib/libsodium 私有依赖 | stock static pkg-config 完整且 FFmpeg artifact 通过后删除 | cdaea047fcab | `packages/regression/ffmpeg/linux.nix` |
| `potrace` (imagemagick 内部) | 🩹 内部依赖 | ✅ | cross getopt probe 误用不兼容 GCC 16 的 bundled getopt | stock 正确使用 musl getopt_long 且 ImageMagick artifact 通过后删除 | c4761e97a7a1 | `packages/imagemagick/linux.nix` |
| `soxr` (ffmpeg 内部) | 🩹 内部依赖 | ✅ | OpenMP 静态 metadata 遗漏 libgomp；暂禁 OpenMP | stock 私有链接依赖完整且 FFmpeg artifact 通过后恢复 | cdaea047fcab | `packages/regression/ffmpeg/linux.nix` |
| `svt-av1` (ffmpeg 内部) | 🩹 内部依赖 | ✅ | LTO archive 无法通过 FFmpeg static link probe | stock LTO archive 可正确链接且 FFmpeg artifact 通过后恢复 | cdaea047fcab | `packages/regression/ffmpeg/linux.nix` |
| `tsgolint` | 📌 源码版本 + 🩹 | ✅ | unstable 仍为 7.0.2006，而同一 channel 的 `oxlint` 1.99.0 要求 >= 7.0.2008，旧版遇到新增规则和选项会 panic；改用 `oxlint` 锁定的 7.0.2008 并补上其新增的上游 patch | stock `tsgolint` 满足所接入 `oxlint` 的版本要求且其 type-aware 测试通过后删除 | c4761e97a7a1 | `packages/regression/tsgolint/` |
| `x265` (ffmpeg/libheif 内部) | 🩹 内部依赖 | ✅ | stock postInstall 删除 static archive；共享 producer 按消费方保留 8-bit（FFmpeg）或 10/12-bit（libheif）archives | stock 安装 static archive 且 FFmpeg/libheif artifact 通过后删除 | c4761e97a7a1 | `packages/regression/x265/` |
