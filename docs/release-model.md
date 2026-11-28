# Release and cache

[build.yaml](../.github/workflows/build.yaml) 调用
[build-platform.yaml](../.github/workflows/build-platform.yaml)，各平台独立发现缺失包、
构建并发布。平台、runner、tag suffix 和排除项统一来自
[release-platforms.json](../.github/release-platforms.json)。
每个平台使用独立 package matrix，避免单个 matrix 超过 GitHub 的 256 job 限制。

## Artifacts

每个包的 `packages.<system>.<name>` 和 `tarballs.<system>.<name>` 是同一 derivation 的
`out` 与 `archive`：

| 输出 | 去向 |
| --- | --- |
| out、archive、source 的完整 closure | `ghcr.io/curoky/standalone-binaries-cache` |
| 选定中间输出的完整 closure | 同一 Nix cache，无发布归档 |
| tar.gz | `ghcr.io/curoky/standalone-binaries:<name>-<architecture>` |

归档在 Nix build 内由 `lib/make-artifacts.nix` 生成，workflow 不修改内容或重新打包。
工具 manifest 包含单个 tar.gz layer，以及 `dev.curoky.standalone.system`、
`dev.curoky.standalone.out-path`、`dev.curoky.standalone.archive-path` annotations。
安装契约见 [Binman](../cmd/binman/AGENTS.md)，cache 协议见 [Nixcache](../cmd/nixcache/AGENTS.md)。

## Command builds

[`build-cmd.yaml`](../.github/workflows/build-cmd.yaml) 按平台原生测试 `cmd/`，共用 Go 环境
构建并发布 `bm`、`nixcache`。发布 run 通过 `cmd-release` 串行，避免并发覆盖同一 tag。
`artifact` 的正式构建仍属于 Nix derivation。

消费方用 [`install-nixcache`](../.github/actions/install-nixcache/action.yaml) 在 runner 临时
prefix bootstrap `bm`，再执行 `bm install nixcache`；client 来自 GHCR 已发布 tag，
不绑定 checkout，也不本地编译。[`setup-nix-cache`](../.github/actions/setup-nix-cache/action.yaml)
为构建 job 安装 Nix 与 client，启动 live 或冻结 index 的 substituter。

改变 CLI 或 cache 协议时先完成 `build-cmd` 发布，再运行消费者；不回退到本地编译或旧命令。

## Discovery and build

1. 各平台 `discover` 均运行在 Ubuntu，通过显式 `--system` 从 GHCR 生成目标平台冻结的
   cache index，作为保留一天的 Actions artifact 交给该平台 build jobs。Index 只含已验证的
   metadata，NAR 按需下载；macOS runner 只承担原生构建和验证。
2. 普通模式在 Linux eval 目标平台 `cacheRoots`，eval 前应用候选排除项。
   `nixcache discover` 直接读取冻结 index 检查 out、archive、source roots，并在单进程内
   有限并发检查工具 artifact 身份，复用 registry 连接与认证缓存，不启动本地 HTTP 服务。
3. 只有缓存与发布状态都匹配才跳过。任一缺失则进入 build matrix；远端查询错误使
   discovery 失败，不当作缓存缺失。
4. Build job 使用同一冻结 index，构建两项输出、上传 closure，再发布工具 artifact。
   Segment 的 `NIXCACHE_PACKAGE_KEY` 使用 matrix 包名；不能用 run ID 代替。
5. 平台与候选选择、matrix 和 summary 保留为 workflow 内的脚本。

## Intermediate cache

[`cache-intermediates.yaml`](../.github/workflows/cache-intermediates.yaml) 独立运行，支持手动、
Nix 定义与缓存 workflow/platform 配置变化的 push，以及每周六 UTC 18:00 的定时触发。
定时预热比普通包的周日 UTC 00:00 构建提前六小时，但 cron 与 concurrency 不保证执行顺序。
从 `intermediates` 和发布平台配置生成 matrix，每个中间输出单独一个 job。
Job 直接启动 live cache，不生成或共享冻结 index。
命中时跳过；缺失时构建对应 output，用 `intermediate/<name>` 作为 package key
上传到现有 Nix cache。所有触发都检查缓存，不强制重建、不重复上传已命中的输出，
也不更新 lock。查询错误终止，不当作 miss；不发布工具归档。

普通包 workflow 不准备或上传中间输出。需要预热时先运行此 workflow，完成后再运行
包构建；包 jobs 从自己的冻结 index 复用已经上传的输出。新增缓存目标只修改
[`packages/intermediates.nix`](../packages/intermediates.nix)，不修改具体包或 workflow。

缓存按确切 store path 跨 snapshot 复用。Lock 改变后未变的输出仍可命中；包名或版本相同
不能代替 path 相同。缓存就绪而工具发布失败时，下次用缓存补发。
冻结 index 不包含同一 run 后续上传的 segment，生命周期内由 build/prune 互斥保护。

Cache 不自行签名。CI 仅把固定 loopback URL
`http://127.0.0.1:37515?trusted=true` 设为 trusted substituter，不全局关闭签名校验。
`NIXCACHE_STORE` 的无 query URL 用于 readiness；`NIXCACHE_SUBSTITUTER` 用于 Nix 命令。

## Triggers

`push` 和 `schedule` 运行三个平台。手动触发可选择平台和包名；`*` 或空包名表示全部。

| 触发 | 候选范围 | 缓存与发布检查 |
| --- | --- | --- |
| push | 去掉 `exclude_pkgs` 和 `push_exclude_pkgs` 的包 | 检查 |
| schedule | 去掉 `exclude_pkgs` 的包 | 跳过，强制进入构建 |
| dispatch 全部 | 去掉 `exclude_pkgs` 的包 | 默认检查；`skip_discover=true` 时跳过 |
| dispatch 单包 | 所选平台中实际暴露该包的平台 | 只生成 index，直接构建 |

跳过探测时 summary 显示 `not-checked`。指定包在某平台不存在时跳过该平台，全部平台
都不存在则失败。`push_exclude_pkgs` 只控制普通 push 的慢包，不改变定时或手动支持。
单包 dispatch 不应用排除列表；不因此改变默认发布范围或 artifact 清理的保留集合。
包名单只维护在发布配置，[支持表](packages.md)展示其结果。
`clang-tools-*` 的 build job 另做磁盘释放与 swap 准备；发布流程与其他包一致。
磁盘清理只删除未使用的预装 SDK，保留 runner/action cache 与系统包，避免破坏 Actions
自带的 Node runtime。平台选择前运行隔离文件系统回归测试；清理脚本变更也触发构建。
`biome` 的 Linux build job 同样准备 swap；各平台在 Nix 命令层限制并发，避免 fat-LTO
目标耗尽 runner 内存，保留 stock derivation 与上游检查配置。

## Cache cleanup

[prune-nix-cache.yaml](../.github/workflows/prune-nix-cache.yaml) 只允许手动触发，固定
checkout master，完整 eval 全平台 `gcRoots`。每个平台是去重的 store path 列表，
包含发布包的 out、archive、source（包括慢包、排除聚合输出）和选定中间输出。
Eval 失败不删除。当前 roots 可达 closure 优先保留，其他候选经过至少 24 小时宽限期
并再次核对后删除；具体 retention 与 GC schema 见 Nixcache 文档。

Build、中间输出缓存与 prune 共用 `nix-cache-lifecycle` concurrency group，`cancel-in-progress: false`，
整次运行互斥，matrix 内并行。GitHub 不保证 pending run 按 FIFO 执行；本地上传或清理
也须遵守单写者边界。

## Tool artifact cleanup

[过期产物清理](../.github/workflows/prune-obsolete-images.yaml) 固定读取 master，
按 `cacheRoots`、发布配置和独立工具名单生成当前 tag 集合。仅删除所有 tag 都有受管
平台 suffix、且全部不在当前集合中的 package version。
无 tag、非标准 tag、混有有效 tag 的 version 不属于候选。

包定义、发布配置或 artifact 实现变化的 push、每周定时和手动触发都会执行删除，结果
写入 summary。Eval、tag 集合生成或远端查询失败时停止；无 tag 版本由
[无 tag 清理 workflow](../.github/workflows/delete-untagged-images.yaml) 清理。
