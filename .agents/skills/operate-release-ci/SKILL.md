---
name: operate-release-ci
description: 触发、排查或维护 standalone-binaries 的 GitHub Actions 发布、中间缓存预热与 GHCR 清理流程（build、cache-intermediates、build-cmd、prune-nix-cache、prune-obsolete-images）。不用于单包源码修复（使用 fix-package）或 macOS 交互式 SSH 调试（使用 debug-macos-arm）。
---

# Operate release and CI

先读根 [AGENTS.md](../../../AGENTS.md) 和[发布模型](../../../docs/release-model.md)；涉及
`nixcache` 命令语义或 OCI schema 时再读 [Nixcache](../../../cmd/nixcache/AGENTS.md)。

## 1. 认证与安全边界

- 默认 `gh` 仅具公开只读权限；触发 workflow、取消 run、下载 artifact 或操作 GHCR/Packages
  API 前，先按 `use-github` skill 切换具备对应权限的 token。
- 确认操作目标是否涉及远端写副作用（触发发布、手动 `compact`/`prune`、修改 workflow）。
  只读排查与本地检查直接执行；需要外部写操作且尚未获得本会话授权时先给出具体命令与影响再
  确认，已有明确授权覆盖的操作不重复询问。
- `prune-nix-cache.yaml` 与 `prune-obsolete-images.yaml` 固定 checkout `master`；未合并到
  `master` 的本地分支改动不会改变它们的清理集合。

## 2. 并发组与发布顺序

| Workflow | Concurrency group | 关键约束 |
| --- | --- | --- |
| `build-cmd.yaml` | `cmd-release` | 改变 `bm` / `nixcache` CLI 或 cache 协议后，**必须先运行并发布完成**，再触发消费者 workflow |
| `cache-intermediates.yaml` | `nix-cache-lifecycle` | `ghc`、`go` 等中间输出变更后先运行预热，再跑大批量 `build.yaml` |
| `build.yaml` | `nix-cache-lifecycle` | `discover` 检查缓存与发布状态，缺一即建；尾部自动 `nixcache compact` |
| `prune-nix-cache.yaml` | `nix-cache-lifecycle` | 评估全平台 `gcRoots`，7 天宽限期后清理不可达条目并重写变更平台的 `base-<system>` |
| `prune-obsolete-images.yaml` | `prune-obsolete-images` | 独立并发组，不读写 Nix cache；仅删全部 tag 均受管且均不在当前集合的镜像版本 |

- `nix-cache-lifecycle` 下的三个 workflow 互斥运行（`cancel-in-progress: false`），GitHub
  不保证 pending run 按 FIFO 执行。
- 本地执行写入类 `nixcache` 命令（`push`、`compact`、`prune`）前，先检查是否有正在运行或
  排队的 `nix-cache-lifecycle` run，遵守单写者边界；只读检查（`probe`、`size`、`prune --dry-run`）
  可随时执行。

## 3. 手动触发常用操作

```bash
# 1) 先发布更新后的 bm / nixcache 工具
gh workflow run build-cmd.yaml --ref master

# 2) 预热缺失的中间输出（仅对 cache miss 启动目标 runner）
gh workflow run cache-intermediates.yaml --ref master

# 3) 触发单包构建（单包 dispatch 不受 exclude_pkgs / push_exclude_pkgs 限制，且总是跳过 discover 直接构建）
gh workflow run build.yaml --ref master \
  -f platform=x86_64-linux -f name=<pkg>

# 4) 全量构建某平台（name 为空或 '*' 时 skip_discover 才生效：false 检查缓存与发布，true 强制重建；不走 push_exclude_pkgs，仍遵守 exclude_pkgs）
gh workflow run build.yaml --ref master \
  -f platform=aarch64-darwin -f name='*' -f skip_discover=true

# 5) 手动触发缓存或过期产物清理（固定读 master）
gh workflow run prune-nix-cache.yaml --ref master
gh workflow run prune-obsolete-images.yaml --ref master
```

触发后通过 `gh run list` / `gh run view <run-id>` 跟踪 run URL、job 状态与 summary，
不盲目假设上一条 `nix-cache-lifecycle` run 已结束。

## 4. 排查 CI 与缓存故障

先读取失败 run 的 job 列表、step summary 与失败日志，按阶段分流：

1. **`platforms` / `select` / `discover` 失败**：
   - 检查 `nix eval` 是否出错、单包是否在所选平台均不存在，或 `nixcache discover`/`probe`
     是否因 GHCR 认证、429 限流或 catalog 校验失败退出（远端查询错误会 fail-closed，不会当作
     cache miss）。
   - 检查 `install-nixcache` 拉取的 GHCR `bm`/`nixcache` tag 是否与当前 workflow 参数一致。
2. **包 `build` job 失败**：
   - 先区分基础设施问题（runner 磁盘不足、OOM、macOS 并发排队超时、`nixcache serve` 或
     `push` 日志异常）与包本身编译/校验失败。
   - 查看 `discover` / `summary` 的 `complete cache roots` 与 `matching publications`，并
     分别核对 `build` job 内 `Push Nix closure to GHCR`、`Push artifact to GHCR` 步骤结果
     及末尾的 `[nixcache]` `serve` 传输日志（缓存就绪但发布失败时，重跑可复用缓存补发）。
   - 若为包源码、依赖或产物校验问题，转入 [fix-package](../fix-package/SKILL.md)；需在
     macOS ARM64 真机复现时转入 [debug-macos-arm](../debug-macos-arm/SKILL.md)。
3. **`compact` / `prune` 失败**：
   - 检查是否存在并发写者或 GHCR packages 写/删权限问题；`prune` 在 eval 失败或已缓存 root
     传递引用缺失时会停止且不删除任何数据。

## 5. 修改发布配置与 workflow

- 调整平台、runner、排除列表或 `max_parallel` 时编辑
  [`.github/release-platforms.json`](../../../.github/release-platforms.json)（`aarch64-darwin`
  的 `max_parallel` 保持在托管配额内避免排队取消），同步核对 [支持表](../../../docs/packages.md)。
- 修改磁盘清理脚本后运行 `bash tools/free-disk-space-test.sh`；修改归档格式、OCI annotations、
  cache 协议或触发语义时同步消费方、[发布模型](../../../docs/release-model.md)和对应组件
  `AGENTS.md`。
- 报告最终执行的 workflow run URL、状态、缓存/发布结论及剩余未处理项。
