# Release and cache

[build.yaml](../.github/workflows/build.yaml) 调用
[build-platform.yaml](../.github/workflows/build-platform.yaml)，各平台独立发现缺失包、
构建并发布。平台、runner、tag suffix 和排除项统一来自
[release-platforms.json](../.github/release-platforms.json)，同时声明各平台 matrix 并发上限
`max_parallel`（`aarch64-darwin` 限 5 以匹配托管 macOS 并发配额，避免大批量任务排队超时取消）。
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
为构建 job 安装 Nix 与 client，直接从 GHCR 加载压缩基线与增量 delta 启动本地 substituter。

改变 CLI 或 cache 协议时先完成 `build-cmd` 发布，再运行消费者；不回退到本地编译或旧命令。

## Discovery and build

1. 各平台 `discover` 均运行在 Ubuntu，普通模式在 Linux eval 目标平台 `cacheRoots`（eval 前
   应用候选排除项），由 `nixcache discover --system` 直接从 GHCR 读取 `base-<system>`
   与待合并 delta 检查 out、archive、source roots，并在单进程内有限并发检查工具 artifact
   身份，不启动本地 HTTP 服务，也不生成或传递 Actions index artifact；macOS runner 只承担
   原生构建和验证。
2. 只有缓存与发布状态都匹配才跳过。任一缺失则进入 build matrix；远端查询错误使
   discovery 失败，不当作缓存缺失。
3. Build job 启动 `nixcache serve`（仅数次请求加载压缩基线与增量 delta，不依赖会过期的
   artifact），构建两项输出后用 `nixcache push --cache "$NIXCACHE_STORE"` 复用本机缓存索引
   增量上传缺失 closure path 为小 delta，再发布工具 artifact。
4. 所有平台 build 结束后，顶层 `compact` job 在 Ubuntu 运行 `nixcache compact`，将本次
   新增 delta 折叠回各平台 `base-<system>` 并删除旧版本；稳态下读单平台基线仅需常数次请求
   （index + catalog + 少量 chunk），大批量构建期间随未合并 delta 数量线性增长并在构建结束后收敛。
5. 平台与候选选择、matrix 和 summary 保留为 workflow 内的脚本。

## Intermediate cache

[`cache-intermediates.yaml`](../.github/workflows/cache-intermediates.yaml) 独立运行，支持手动、
Nix 定义与缓存 workflow/platform 配置变化的 push，以及每周六 UTC 18:00 的定时触发。
定时预热比普通包的周日 UTC 00:00 构建提前六小时，但 cron 与 concurrency 不保证执行顺序。
`select` 阶段在 Ubuntu eval 全部平台的 `intermediates` outPath，按平台各调用一次
`nixcache probe --system <system> --missing` 直接查询 GHCR，仅将未命中的目标放入 build matrix；
全部命中时不启动目标平台 runner。缺失目标在目标平台构建后用
`nixcache push --cache "$NIXCACHE_STORE"` 增量上传到现有 Nix cache，最后由 `compact` job
折叠入基线。所有触发都检查缓存，不强制重建、不重复上传已命中的输出，也不更新 lock。
查询错误终止，不当作 miss；不发布工具归档。

普通包 workflow 不准备或上传中间输出。需要预热时先运行此 workflow，完成后再运行
包构建；包 jobs 从缓存复用已经上传的输出。新增缓存目标只修改
[`packages/intermediates.nix`](../packages/intermediates.nix)，不修改具体包或 workflow。

缓存按确切 store path 复用。Lock 改变后未变的输出仍可命中；包名或版本相同不能代替 path
相同。缓存就绪而工具发布失败时，下次用缓存补发。同 run 内前序 job 推送的新 delta 可被
后续启动或定时刷新的 job 直接复用。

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

[prune-nix-cache.yaml](../.github/workflows/prune-nix-cache.yaml) 每周定时触发并支持手动触发，固定
checkout master，完整 eval 全平台 `gcRoots`。每个平台是去重的 store path 列表，
包含发布包的 out、archive、source（包括慢包、排除聚合输出）和选定中间输出。
Eval 失败不删除。当前 roots 可达 closure 清除失联标记并保留，不可达条目自首次失联起经
`--retain-days`（默认 7 天）宽限期后丢弃（宽限期内条目同时保护其传递依赖闭包），重建变更平台
的 `base-<system>` 并统一删除未被引用的旧版本。具体 schema 见 Nixcache 文档。

Build、中间输出缓存与 Nix cache prune 共用 `nix-cache-lifecycle` concurrency group，
`cancel-in-progress: false`，整次运行互斥，matrix 内并行。GitHub 不保证 pending run 按
FIFO 执行；本地上传或清理也须遵守单写者边界。

## Tool artifact cleanup

[过期产物清理](../.github/workflows/prune-obsolete-images.yaml) 固定读取 master，
按 `cacheRoots`、发布配置和独立工具名单生成当前 tag 集合。仅删除所有 tag 都有受管
平台 suffix、且全部不在当前集合中的 package version。
无 tag、非标准 tag、混有有效 tag 的 version 不属于候选。

该 workflow 使用独立的 `prune-obsolete-images` concurrency group（`cancel-in-progress: false`），
不读写 Nix cache，也不与 `build`、`cache intermediates` 竞争 `nix-cache-lifecycle` 排队名额。
包定义、发布配置或 artifact 实现变化的 push、每周定时和手动触发都会执行删除，结果
写入 summary。Eval、tag 集合生成或远端查询失败时停止；无 tag 版本由
[无 tag 清理 workflow](../.github/workflows/_prune-ghcr-untagged-images.yaml) 清理。
