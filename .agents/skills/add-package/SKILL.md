---
name: add-package
description: 为 standalone-binaries 接入新包、扩展已有包的平台支持，或恢复已归档包。覆盖锁定 unstable 探测、manifest 或本地包装选型、全平台接入与本地验证（其余平台提交后交由 CI 验证）及文档同步；不用于排查已有包的构建回归或批量移除旧 patch。
---

# Add package

先读根 [AGENTS.md](../../../AGENTS.md) 和[包构建](../../../docs/package-strategies/AGENTS.md)，
再按包所属生态读取 `docs/package-strategies/` 对应专题；不要一次加载所有生态文档。

## 1. 明确目标与平台范围

1. 检查工作区差异，保留已有改动。确认包名、预期导出名、目标平台和产品行为。
2. 在 `packages/upstream.nix`、`packages/default.nix` 和 `packages/archived/` 检查是否已有
   接线或归档实现。恢复已归档包时先移回 `packages/` 再重新接线。确保同一平台的最终导出名
   只出现一次。
3. 按软件自身支持范围和明确的产品族边界界定目标平台（`x86_64-linux`、`aarch64-linux`、
   `aarch64-darwin`）；默认同时接入所有适用平台，不因本地缺少 `aarch64-linux` 或
   `aarch64-darwin` 环境而暂不接入。只有需求含义不清且影响产品边界时才询问。

## 2. 探测锁定 unstable

先探测未修改的上游静态包：

```bash
nix build .#probe.<system>.unstable.<attr>
```

带点的嵌套 attr 不支持 probe，改用一次性 Nix 表达式或临时正式接线验证。
`probe` 绕过 manifest、本地包、`static-overrides.nix` 和 native-input 检查，因此
probe 通过后仍须验证正式输出。

## 3. 选择接线方式

- **直接上游可用**：在 `packages/upstream.nix` 接入，省略默认字段（`unstable`、
  `isStatic = true`、`output = [ "out" ]`、与 key 相同的 `alias`、全平台 `platforms`）。
- **未本地验证平台默认一并接入**：本地在 `x86_64-linux` 验证通过且全平台 eval 无误后，
  假设 `aarch64-linux` 和 `aarch64-darwin` 也能正常构建并同步完成接线（`aarch64-linux`
  优先使用 stock nixpkgs，若 x86_64 需要共享修正且同样适用则直接显式复用，不新增 ARM64
  专属 patch、override 或 wrapper），提交后以 CI 结果为准。
- **CI 暴露其他平台失败时**：`aarch64-linux` 优先换用 stock nixpkgs（允许选择 channel、
  output 和 alias）或显式复用已有 x86_64 Linux 修正，均不可用时停用该平台并在
  [ARM64 定制记录](../../../docs/regression/linux-aarch64.md)写明原因与恢复判据；
  `aarch64-darwin` 按 [fix-package](../fix-package/SKILL.md) 修复或按需停用，需真机复现时
  再使用 [debug-macos-arm](../debug-macos-arm/SKILL.md)。
- **需要本地定制**：保留原始错误，优先通过依赖角色与构建参数解决，其次替换静态依赖、
  关闭无法静态构建的可选 feature，最后处理相对路径资源和同级 runtime。
  - 可由 nixpkgs 修复替代的构建或依赖 workaround 放 `packages/regression/<name>/`。
  - 长期的 wrapper、资源布局、多版本输出和产品配置放 `packages/<name>/`。
  - 混合定制保留单文件实现，在文件头注释区分删除条件与保留理由，不为分类拆文件。
  - 仅供其他包使用的内部依赖留在 `packages/default.nix` 的 `let`，不加入导出包集合。
  - 纯脚本无需静态链接，但解释器与资源必须可定位；Linux 保持 musl-static，macOS 动态库
    遵循[产物边界](../../../docs/package-strategies/special-cases.md)。

## 4. 评估慢包与中间缓存

- 冷构建显著耗时或受 runner 内存限制的包，核对是否需加入
  [`.github/release-platforms.json`](../../../.github/release-platforms.json) 的
  `push_exclude_pkgs`（不改变定时或手动构建支持）。
- 若多个包依赖同一重型中间输出需独立缓存，只在 `packages/intermediates.nix` 注册，
  不修改消费包本身。

## 5. 验证与同步

- 按[最终产物验证](../../../docs/package-strategies/AGENTS.md#verification)在本地可用平台
  （通常为 `x86_64-linux`）构建 `packages` 与 `tarballs`，解压到不同目录做链接、签名与
  功能 smoke test，并运行 `package-selection`、`package-scopes` 和
  `nix flake check --all-systems --no-build`。
- 本地缺少 `aarch64-linux` 或 `aarch64-darwin` 环境时，无需在提交前单独启动远程 runner
  预验证；默认假设其余适用平台可通过构建，一并完成接线、测试与文档同步后提交，交由 CI
  （[operate-release-ci](../operate-release-ci/SKILL.md)）验证，并在报告中注明待 CI
  验证的平台。
- 仅当 CI 失败时再定向处理：`aarch64-linux` 依据 CI 日志调整或停用，不走交互式 SSH；
  `aarch64-darwin` 需要真机复现、签名或运行排查时再使用 [debug-macos-arm](../debug-macos-arm/SKILL.md)。
- 按[同步记录与发布配置](../../../docs/package-strategies/AGENTS.md#syncing-docs-and-metadata)
  更新注释、[支持表](../../../docs/packages.md)、[定制记录](../../../docs/regression/AGENTS.md)
  及 `lib/` 选择测试。
- 若定位出 nixpkgs 通用构建缺陷需要向上游贡献，转入
  [submit-nixpkgs-fix](../submit-nixpkgs-fix/SKILL.md)。
