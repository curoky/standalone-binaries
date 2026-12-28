---
name: update-nixpkgs
description: 更新 standalone-binaries 的 flake.lock 中指定 nixpkgs channel，评估中间缓存影响并修复升级引入的 eval 或构建破坏。不用于定向清理历史 patch/pin（使用 regress-customizations）。
---

# Update nixpkgs

先读根 [AGENTS.md](../../../AGENTS.md) 和[包构建](../../../docs/package-strategies/AGENTS.md)。
本 skill 负责刷新 channel lock 并让当前包集恢复可构建；历史定制的移除评估交给
[regress-customizations](../regress-customizations/SKILL.md)。

## 1. 更新目标 channel

1. 查看工作区差异，保留已有改动。确认本次要更新的 flake input（默认通常为
   `nixpkgs-unstable`）。
2. 只更新本次目标 channel：

   ```bash
   nix flake update nixpkgs-unstable
   ```

   `flake.nix` `pins` 中的精确版本 pin 按其用途保留，不随 channel 更新一并替换。
   记录更新前后的 short rev，供报告与后续回归表使用。

## 2. Eval 与门禁探查

先在全平台跑无构建 eval 与包选择门禁，尽早暴露上游移除的属性、rename 或 scope 冲突：

```bash
nix flake check --all-systems --no-build
nix build .#checks.x86_64-linux.package-selection
nix build .#checks.x86_64-linux.package-scopes
```

同时检查 [`packages/intermediates.nix`](../../../packages/intermediates.nix) 中选定的中间输出
（如 `ghc`、`go`）store path 是否变化；若变化，记入交付说明或按
[operate-release-ci](../operate-release-ci/SKILL.md) 先预热 `cache-intermediates.yaml`。

## 3. 构建验证与恢复破坏

1. 在本地可用环境构建受影响目标（Linux x86_64 可按范围执行 `nix build .#all-fast` 或
   目标包集合）。本地缺少 `aarch64-linux` 和 `aarch64-darwin` 环境时，在全平台 eval 与
   本地构建通过后默认假设其余平台也可正常构建，提交后等待 CI
   （[operate-release-ci](../operate-release-ci/SKILL.md)）结果；仅当 CI 暴露失败后再按
   [fix-package](../fix-package/SKILL.md) 修复，macOS 需真机复现时再使用 [debug-macos-arm](../debug-macos-arm/SKILL.md)。
2. 新 lock 导致已有包 eval、编译、测试或 artifact 校验失败时，先判断处理策略，优先避免
   整次回退 lock：
   - 若修复需要新增本地 patch，先比对更新前后的包版本与变更内容：版本未变，或虽升级但没有
     核心功能提升与关键 bugfix 时，优先复用可正常构建的已有稳定 channel，仅在已有 channel
     均不可用时再新增 `flake.nix` `pins` 暂不升级以减少本地 patch，并在回归表登记 `📌` 与
     恢复判据。
   - 仅当新版本包含核心功能升级或关键 bugfix，或无法通过合适 channel/pin 维持时，再按
     [fix-package](../fix-package/SKILL.md) 定位根因并实施最小本地修复或停用失效平台。
3. 带本地 patch/override 通过的普通构建不构成“可删除定制”的证据；升级完成后若需扫描可删
   定制，再执行 [regress-customizations](../regress-customizations/SKILL.md)。

## 4. 同步与报告

- 按[最终产物验证](../../../docs/package-strategies/AGENTS.md#verification)验证本次修复的包。
- 按[同步记录与发布配置](../../../docs/package-strategies/AGENTS.md#syncing-docs-and-metadata)
  同步注释、[定制记录](../../../docs/regression/AGENTS.md)、[支持表](../../../docs/packages.md)
  和 `.github/release-platforms.json`。
- 报告更新的 channel、新旧 rev、中间缓存变化、eval/缓存/编译/smoke test 状态以及
  尚未验证的平台。
