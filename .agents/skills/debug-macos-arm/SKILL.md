---
name: debug-macos-arm
description: 使用 GitHub Actions 的 macos-26 Upterm SSH 会话在 macOS ARM64 (aarch64-darwin) 上复现、调试或验证包和组件问题。仅用于 macOS CI 失败后的真机排查、macOS 专属故障或 Mach-O/签名/entitlement 调试（常规新增或修改包默认提交等 CI 验证）；不用于 Linux ARM64。
---

# Debug on macOS ARM64

通过 [connect.sh](scripts/connect.sh) 启动
[debug-macos-arm.yaml](../../../.github/workflows/debug-macos-arm.yaml) 的 `macos-26` runner 并连接短期
SSH 会话。仅用于 `aarch64-darwin` 真机排查与调试（常规跨平台新增或修改包默认先提交等待 CI
结果，失败后再按需介入），不用于 Linux ARM64。

## 1. 准备

- 检查 `gh auth status` 与 workflow 权限（权限不足时按 `use-github` skill 切换 token），
  确认 `debug-macos-arm.yaml` 已存在于默认分支。
- 选择存在于 `origin` 的待测 ref；runner 不会自动获得本地未提交改动。测试本地改动时在
  SSH 连接后传入 patch 并记录基线和 diff；推送分支按已有授权处理。
- 默认私钥为 `/workspace/.secrets/github-actions-debug`；只将派生的公钥传入 workflow。
  不把私钥放进仓库、workflow input 或日志。

## 2. 启动

从仓库根目录执行，首次使用先加 `--dry-run` 检查参数与远程 ref：

```bash
.agents/skills/debug-macos-arm/scripts/connect.sh \
  --ref <remote-ref> \
  --key /workspace/.secrets/github-actions-debug
```

脚本固定调度 `macos-26`，生成唯一 session、触发 workflow、下载连接信息，再通过
`IdentitiesOnly=yes` 连接；Upterm 只接受本次传入的公钥。

## 3. 验证

连接后核对环境与待测代码：

```bash
uname -m
git rev-parse HEAD
git status --short
```

架构必须为 `arm64`。应用本地 patch 后再次核对 diff。
包构建、Mach-O 依赖/rpath 检查、`codesign --verify --strict`、搬迁与功能 smoke test 按
[最终产物验证](../../../docs/package-strategies/AGENTS.md#verification)执行；组件测试按对应
`AGENTS.md`。Cross-build 不能替代 macOS 真机运行与签名验证。

## 4. 回收与报告

保存 run URL、ref、commit、额外 diff、命令和结果，然后在远端执行：

```bash
touch "$GITHUB_WORKSPACE/continue"
exit
```

连接丢失时用 `gh run cancel <run-id>` 回收 runner。报告实际执行结果及未验证项；
可重复的检查应进入普通测试。Debug job 保持最小权限，不引入发布凭据或
`pull_request_target`。
