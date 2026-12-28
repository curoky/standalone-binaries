---
name: regress-customizations
description: 按 docs/regression/ 定向或批量验证并移除过时的本地 patch、override、channel pin、公共修正，或恢复因构建失败停用的平台。不用于更新 flake.lock 或接入全新包。
---

# Regress customizations

先读根 [AGENTS.md](../../../AGENTS.md)、[包构建](../../../docs/package-strategies/AGENTS.md)
和[定制记录](../../../docs/regression/AGENTS.md)。本 skill 在当前锁定 lock 下验证历史定制
是否仍必需，结合本地验证与 CI 结果决定移除或保留修正。

## 1. 选定候选与保留边界

1. 查看工作区差异，保留已有改动。用户指定包时核对对应回归表行；批量清理先提取候选：

   ```bash
   rg '^\| .+ \| (✅|🟡)' docs/regression/*.md
   ```

2. 区分可删与必留部分：
   - 构建 workaround、依赖修补以及故障/避障用的 channel 或 `flake.nix` `pins` 锁定（`✅` / `🟡`）可尝试移除；
   - wrapper、资源布局、多版本输出和产品配置（`❌`）必须保留。一个包兼有两类定制时，
     只测试移除构建修正。
   - 产品明确不支持的平台不进入恢复队列；仅因构建失败停用的平台可以重试恢复。
3. 相同 unstable rev 且相关代码、配置与测试范围未变时，批量任务可复用已有 `已测 unstable`
   记录；用户要求重测则重测。

## 2. 构造无修正验证

1. 在一次性工作副本中去掉目标 patch、pin 或改回上游接线，用**同一 lock** 构建正式输出
   （`.#packages.<system>.<name>` 与 `.#tarballs.<system>.<name>`）。
   `probe` 可先探路，但外部 `nixpkgs#pkgsStatic.<attr>` 不等于本仓库构建环境，二者都不能
   替代正式输出验证。
2. **公共修正与共享 producer scope**（`packages/static-overrides.nix`、
   `packages/regression/<producer>/` 等）：必须在禁用该项修正的条件下保留其余处理与校验，
   验证**全部受影响消费方**。任一明确失败即可证明仍需保留；删除需要全部通过。不要添加永久
   bypass 参数。
3. **Darwin CGO resolver**（`artifact-darwin-cgo-resolv`）：严格按
   [cmd/artifact/AGENTS.md](../../../cmd/artifact/AGENTS.md#removing-the-resolver-fix)
   扫描未规范化产物确定完整受影响集合后再评估移除。

## 3. 目标平台验证

- 按[最终产物验证](../../../docs/package-strategies/AGENTS.md#verification)在本地可用平台
  对正式输出执行归档解压搬迁、链接/签名检查与功能 smoke test，并运行全平台 eval 与
  `package-selection`、`package-scopes`。
- 本地缺少 `aarch64-linux` 或 `aarch64-darwin` 环境时，无需在提交前上远程 runner 预验证；
  全平台 eval（及涉及的本地目标）通过后，默认假设对应平台的移除或恢复可以编译通过，提交后
  等待 CI（[operate-release-ci](../operate-release-ci/SKILL.md)）验证，并在报告中注明
  待 CI 验证的平台。
- 若 CI 失败，恢复失败平台的修正或停用状态并按 CI 日志更新回归记录；macOS 需要真机复现或
  签名排查时再使用 [debug-macos-arm](../debug-macos-arm/SKILL.md)。

## 4. 清理代码与更新记录

- **通过**：整包恢复上游时删除本地接线与孤立文件，改由 `packages/upstream.nix` 接入；
  部分恢复时缩小 override 或恢复对应平台；若移除的是某个 `flake.nix` `pins` 的最后一个
  消费方，一并清理 `flake.nix` 与 `flake.lock` 中的孤立 input。回归表整项删行，仅剩产品
  包装时改为 `❌`。
- **失败**：保留代码与回归候选，按新证据纠正失败原因与回归判据。
- **刷新 `已测 unstable`**：仅在获得实际移除构建结果（本地构建或 CI 构建）后更新；eval、
  经过 patch 的普通构建或公共修正的部分通过均不算移除验证。
- 按[同步记录与发布配置](../../../docs/package-strategies/AGENTS.md#syncing-docs-and-metadata)
  同步 derivation 注释、[支持表](../../../docs/packages.md)、`.github/release-platforms.json`
  及 `lib/` 选择测试。
