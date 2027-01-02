# ARM64 Linux customizations

<!-- markdownlint-disable MD013 -->

本表记录 ARM64 Linux 的停用原因与已接入的共享修正。维护边界见根 [AGENTS.md](../../AGENTS.md)。
已有 x86_64 修正可直接复用并提交后交由 CI 验证；下表记录已确认失败或尚未提交恢复验证的历史停用项。
两个 Linux 平台共用的 pin 见 [linux.md](linux.md)。字段含义见 [AGENTS.md](AGENTS.md)。

## Shared fixes

`hurl` 与 x86_64 共用 [`packages/hurl/`](../../packages/hurl/) 的 CA bundle 和相对路径
wrapper。Hurl 二进制来自 stock nixpkgs 静态包。

`jbig2enc` 与 x86_64 共用 [`packages/regression/jbig2enc/`](../../packages/regression/jbig2enc/)：
置空 `python3`、移除辅助脚本 `jbig2topdf.py`，并通过 `pkg-config --static --libs lept`
补齐 `leptonica` 静态传递库。不启用公共 producer overlay；删除条件见 [Linux 回归表](linux.md)。

`libavif` 与 x86_64 共用 [`packages/regression/libavif/`](../../packages/regression/libavif/)：
在静态构建下屏蔽 `libyuv` 共享目标，关闭 `libavif` 的 `BUILD_SHARED_LIBS` 与
`gdk-pixbuf` 插件及相应 `postInstall`/`postFixup`。不启用公共 producer overlay；
删除条件见 [Linux 回归表](linux.md)。

`libheif` 与 x86_64 共用 [`packages/regression/libheif/`](../../packages/regression/libheif/)：
置空静态安装失败且默认未启用的 `rav1e`，复用 [`packages/regression/x265/`](../../packages/regression/x265/)
多位深静态归档并修补 `FindX265.cmake`，关闭 `BUILD_SHARED_LIBS`、`ENABLE_PLUGIN_LOADING`
与 `gdk-pixbuf` 插件并导出 `bin` output。不启用公共 producer overlay；删除条件见
[Linux 回归表](linux.md)。

`ncdu` 与 x86_64 共用 [`packages/regression/ncdu/`](../../packages/regression/ncdu/)：
在 Linux musl 跨编译静态集显式向 `zigBuildFlags` 追加 `-Dtarget=aarch64-linux-musl`，
避免 `zig build` 回落到宿主机 glibc target。不启用公共 producer overlay；删除条件见
[Linux 回归表](linux.md)。

`nil` 与 x86_64 共用 [`packages/regression/nil/`](../../packages/regression/nil/)：
清除编译期 formatter store 路径，恢复默认从 PATH 查找另行安装的 nixfmt，并执行同一
LSP 回归测试。不启用公共 producer overlay；删除条件见 [Linux 回归表](linux.md)。

`oxfmt` 与 `oxlint` 和 x86_64 共用 [`packages/oxc/`](../../packages/oxc/)：
编译上游纯 Rust CLI，不使用 stock 的 Node.js wrapper。保留理由见 [Linux 回归表](linux.md)。

`restic` 与 x86_64 共用 [`packages/restic/`](../../packages/restic/)：
保留 CLI 从 PATH 查找 SFTP、Rclone 与 FUSE helper 的行为。删除条件见 [Linux 回归表](linux.md)。

`rumdl` 与 x86_64 共用 [`packages/regression/rumdl/`](../../packages/regression/rumdl/)：
仅在 `preCheck` 追加 `buildPackages.stdenv.cc/bin` 到 `PATH`，避免 LSP code-block 测试调用
host `rustc` 时找不到无前缀 `cc`。不启用公共 producer overlay；删除条件见 [Linux 回归表](linux.md)。

`tsgolint` 与 x86_64 共用
[`packages/regression/tsgolint/`](../../packages/regression/tsgolint/) 的版本升级，
以满足 `oxlint` 的版本要求。删除条件见 [Linux 回归表](linux.md)。

`execline` 和 `s6` 全套工具与 x86_64 共用 [`packages/s6Packages/`](../../packages/s6Packages/)
的路径修正、`s6-linux-init` 模板包装和 [Skaware scope](../../packages/regression/skaware-build-tools/)
的 build-platform `pkg-config` 修正。`s6-networking` 同样复用
[LibreSSL 的静态构建修正](../../packages/regression/libressl/)。删除条件见 [Linux 回归表](linux.md)。

## Platform exclusions

| 包 | 定制 | 回归 | 原因与保留边界 | 回归判据 | 已测 unstable | 来源 |
| --- | --- | --- | --- | --- | --- | --- |
| `atuin` | ⏸️ 停用 aarch64 | 🟡 | stock SQLx proc macro 错用 target SQLite/OpenSSL，链接时找不到 `-lz` | stock 包正确区分 host/target 库并通过完整构建与 artifact 验证后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `bash` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 带动态 ELF `lib/bash/accept`，不满足 Linux 纯静态产物约束 | stock artifact 不再包含动态 ELF 后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `bat` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 的 PCRE2 JIT 静态归档缺少 `__clear_cache`，ARM64 链接失败 | stock 包无需本地修正即可完成 artifact 构建后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `biome` | ⏸️ 未接入 aarch64 | 🟡 | stock 冷构建仍在 fat-LTO 链接，尚未完成 checks 与 artifact 验证；未确认上游构建失败 | 在目标机完成 stock 构建、上游 checks 与搬迁运行验证后接入 | — | `packages/upstream.nix` |
| `coreutils` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 带动态 ELF `libexec/coreutils/libstdbuf.so`，不满足 Linux 纯静态产物约束 | stock artifact 不再包含动态 ELF 后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `eza` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 的 PCRE2 JIT 静态归档缺少 `__clear_cache`，ARM64 链接失败 | stock 包无需本地修正即可完成 artifact 构建后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `gdu` | ⏸️ 停用 aarch64 | 🟡 | stock `TestTopDirAnalyzerUsageParity/filtering_files` 的磁盘占用统计断言失败 | stock 全部 checks 与静态 artifact 验证通过后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `git` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 的 Rust `libgitcore.a` 引用 musl 不提供的 `*64` 符号；`26.05`、`25.11`、`25.05` stock 均失败于 `t2082` | 任一受支持 channel 的 stock 包完整构建及 artifact 校验通过后恢复 | b4fd65b198c5 | `packages/upstream.nix` |
| `git-absorb` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 的 PCRE2 JIT 静态归档缺少 `__clear_cache`，ARM64 链接失败 | stock 包无需本地修正即可完成 artifact 构建后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `git-annex` | ⏸️ 未接入 aarch64 | 🟡 | stock 静态 bup 无法求值；x86_64 的共享 musl 构建受 GHC 外部解释器阻塞 | stock 或共享 Linux 修正通过完整 artifact 构建与搬迁测试后接入 | — | `packages/default.nix` |
| `gotools` | ⏸️ 停用 aarch64 | 🟡 | stock asmdecl 测试混用 target CC，ARM GCC 收到不支持的 `-m64` | stock 使用正确的测试编译环境且完整 checks/artifact 通过后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `imagemagick` | ⏸️ 停用 aarch64 | 🟡 | stock Potrace cross configure 误用 bundled getopt，且四项可选 delegate 静态构建失败；共享 x86_64 修正尚未在 ARM64 验证 | stock 或共享修正完成构建及 artifact 校验后恢复 | — | `packages/default.nix`, `packages/imagemagick/` |
| `libjxl` | ⏸️ 停用 aarch64 | 🟡 | 依赖 `libhwy` 1.4.0 在 ARM64 musl 静态构建期的 CTest 失败（`HwyReductionTestGroup/HwyReductionTest.TestAllMaskedReduceSum/SVE2_128` 与 `TestAllMaskedReduceMax/SVE2_128` 子进程中止） | stock 或共享 `libjxl`（含 `libhwy` checks）在 ARM64 完成完整构建与 artifact 校验后恢复 | cdaea047fcab | `packages/default.nix`, `packages/regression/libjxl/` |
| `patchelf` | 📌 `25.05` + ⏸️ 停用 aarch64 | 🟡 | unstable checks 构建测试共享库时找不到 `-lbar` 与 `-lbar-scoped`；x86_64 仍走 `25.05` pin | unstable 完整构建及 artifact 校验通过后恢复 | f4a03c008967 | `packages/upstream.nix` |
| `pixi` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 在 ARM64 musl 构建期，cc-rs 找不到 `aarch64-linux-gnu-gcc`（exit 101） | stock 包无需本地修正完成构建及 artifact 校验后恢复 | cdaea047fcab | `packages/upstream.nix` |
| `pnpm` | ⏸️ 停用 aarch64 | ❌ | ARM64 Linux 不再作为 pnpm 的发布目标 | 重新纳入产品范围且 stock 包完整构建及 artifact 校验通过后恢复 | — | `packages/upstream.nix` |
| `python311` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 带动态 ELF `lib-dynload/*.so`，不满足 Linux 纯静态产物约束 | stock artifact 不再包含动态 ELF 后恢复 | b4fd65b198c5 | `packages/upstream.nix` |
| `tesseract` | ⏸️ 停用 aarch64 | 🟡 | stock wrapper 归档后递归调用自身且 tessdata 路径失效；共享 x86_64 包装尚未在 ARM64 验证 | stock 或共享包装能以相对路径找到真实二进制和 tessdata 并完成 OCR 后恢复 | b4fd65b198c5 | `packages/default.nix`, `packages/tesseract/` |
| `ty` | ⏸️ 停用 aarch64 | 🟡 | stock unstable 在 `ubuntu-24.04-arm` runner 连续两次构建约 16.5 分钟时被 shutdown signal（exit 143）终止 | stock 包无需本地修正完成 ARM64 CI 构建及 artifact 校验后恢复 | cdaea047fcab | `packages/upstream.nix` |
| `git-lfs` | ⏸️ 停用 aarch64 | 🟡 | man-page generator 继承 cross Go 的外链默认值却缺 native CC；stock ARM 同样使用 cross builder | stock generator 正确区分 host/target，完整 checks/artifact 通过后恢复 | — | `packages/upstream.nix`, `packages/regression/git-lfs/` |
| `ripgrep` | ⏸️ 停用 aarch64 | 🟡 | stock Rust target 直接链接 PCRE2 static archive，与 Bat/Eza 的 ARM JIT `__clear_cache` 链接故障同类；按构建风险停用，未在当前 ARM 目标实测 | stock Rust/PCRE2 链接和完整 artifact 验证通过后恢复 | — | `packages/upstream.nix` |
