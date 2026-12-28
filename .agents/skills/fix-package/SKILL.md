---
name: fix-package
description: 排查并修复 standalone-binaries 已有包的构建、测试、链接、搬迁运行或 CI 资源故障，或在无法维持时停用平台、归档下线包。不用于升级 flake.lock 或按回归表批量移除旧修正。
---

# Fix package

先读根 [AGENTS.md](../../../AGENTS.md) 和[包构建](../../../docs/package-strategies/AGENTS.md)，
再按问题读取 `docs/package-strategies/` 对应生态专题；不要一次加载所有生态文档。

## 1. 定位上下文与故障阶段

1. 查看工作区差异，保留已有改动。从 `packages/upstream.nix`、`packages/default.nix`、
   derivation 文件头注释和[定制记录](../../../docs/regression/AGENTS.md)确认当前接线与既有修正。
2. 复现并明确失败阶段：eval、编译或链接、checkPhase、artifact binary validation、
   搬迁后的运行路径（资源/CA/helper/同级 runtime），或 CI runner 资源限制（OOM/磁盘）。
   现有代码与记录冲突时，以代码和当前验证为准。

## 2. 实施最小修复

1. 先评估是否应以版本锁定替代新增 patch：若故障由更新 nixpkgs lock 引发且需新增本地
   patch，先核对该包版本与变更内容；版本未变，或虽升级但无核心功能提升与关键 bugfix 时，
   优先复用可正常构建的已有稳定 channel，仅在已有 channel 均不可用时再新增 `flake.nix`
   `pins` 暂不升级，不新增本地 patch，并在回归表记录 `📌` 与恢复判据。
2. 需要本地修复时，按优先级收敛改动：
   - 修正依赖角色与 build/host splicing（构建期工具问题见
     [Build tools](../../../docs/package-strategies/build-tools.md)，避免改变 target runtime）；
   - 调整构建参数、替换静态依赖或关闭无法静态构建的可选 feature；
   - 修复相对路径资源、wrapper 或同级 runtime 定位。
3. 保持修改克制：
   - 复用上游 derivation，不复制完整上游实现；
   - 不为使构建通过无依据地关闭 checks；
   - 不通过放宽 `cmd/artifact` 全局校验绕过单包问题；新增动态库或宿主依赖例外前须确认，
     并遵循[产物边界](../../../docs/package-strategies/special-cases.md)。
4. 组织代码归属：
   - 多个消费方共用的依赖修正按 producer 维护局部 scope（`packages/regression/<producer>/`），
     由 `packages/default.nix` 显式接入消费方，不随意扩张公共 overlay；
   - 单包可上游的 workaround 放 `packages/regression/<name>/`；长期产品包装留在
     `packages/<name>/`；混合定制保持单文件并在注释中区分删除条件。
   - `aarch64-linux` 仅复用已有 x86_64 修正，不新增 ARM64 专属修正。
   - 修复涉及 `aarch64-linux` 或 `aarch64-darwin` 且本地缺少对应环境时，在本地验证与全平台
     eval 通过后默认假设目标平台可编译通过，提交后等待 CI 结果；仅在 CI 失败且需要 macOS
     真机复现或签名/运行排查时，再使用 [debug-macos-arm](../debug-macos-arm/SKILL.md)。

## 3. 停用平台或归档下线

当某平台无法在仓库约束下维持，或明确决定下线旧版本/废弃包时：

- **停用单个平台**：从该平台移除接线，在对应回归表标明原因——因构建失败临时停用标 `🟡`
  并写恢复判据，产品明确退出标 `❌`。
- **整包归档**：将本地目录移入 `packages/archived/<name>/`，断开 `packages/default.nix`
  或 `packages/upstream.nix` 接线，清理 [`.github/release-platforms.json`](../../../.github/release-platforms.json)
  失效排除项、`lib/` 测试、[支持表](../../../docs/packages.md)和活跃回归记录。远端过期
  镜像与缓存由 `prune-*` workflow 基于 `master` 自动清理。

## 4. 验证与同步

- 按[最终产物验证](../../../docs/package-strategies/AGENTS.md#verification)在本地可用平台
  验证受影响包并执行全平台 eval；修改共享 producer scope 或公共 builder 时，验证全部受影响
  消费方。本地缺少 `aarch64-linux` 或 `aarch64-darwin` 环境时，提交后等待 CI
  （[operate-release-ci](../operate-release-ci/SKILL.md)）验证，并在报告中注明待 CI 验证项。
- 按[同步记录与发布配置](../../../docs/package-strategies/AGENTS.md#syncing-docs-and-metadata)
  更新注释、[定制记录](../../../docs/regression/AGENTS.md)、[支持表](../../../docs/packages.md)
  及发布排除项。
- 根因属于 nixpkgs 通用缺陷且需向上游提交时，转入
  [submit-nixpkgs-fix](../submit-nixpkgs-fix/SKILL.md)。
