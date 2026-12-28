# standalone-binaries

## Core goals

把 nixpkgs 软件构建成可搬运目录和确定性 tar.gz，在没有 Nix 的机器上运行。
优先使用 unstable 上游包，只维护构建和可移植性所必需的本地定制。
用户查包看 [Package support](docs/packages.md)。

## Key conventions

- 不接入使用 Python、Node.js（JavaScript / TypeScript）或 Java 实现的工具。
- Linux ELF 使用 musl 全静态链接。macOS 只加载系统库或包内相对路径 dylib。
  程序、脚本、资源和 helper 不得依赖运行机器的 `/nix/store`。
  已有例外集中在[产物边界](docs/package-strategies/special-cases.md)，新增或改变例外需确认。
- 支持 `x86_64-linux`、`aarch64-linux`、`aarch64-darwin`。ARM64 Linux 优先使用
  stock nixpkgs 包，允许选择 channel、output 和别名；必要时只复用 x86_64 Linux
  已有修正，不新增 ARM64 专属 patch、override 或 wrapper。上游与共享修正均不可用时
  停用该平台。
- `packages/upstream.nix` 选择上游包，默认 unstable、静态、`out`；省略默认字段。
  `packages/default.nix` 显式接入本地包。每个平台的最终导出名只能有一个来源；
  upstream、本地分组和 manifest alias 合并时遇到重名即失败。索引只负责选择和接线。
  仅供其他包使用的依赖放在内部 `let`，不单独生成产物。
  需独立保留的中间输出在 `packages/intermediates.nix` 选择，只进入 Nix cache。
- 本地定制复用上游 derivation。文件头写清当前问题、修正及删除条件；资源包装、同级
  runtime、多版本输出等产品行为另说明保留理由。具体构建规则见[包构建](docs/package-strategies/AGENTS.md)。
- 更新 lock 后若某包需新增本地 patch 才能构建，先核对版本与变更内容：版本未变，或虽升级
  但无核心功能提升与关键 bugfix 时，优先复用可正常构建的已有稳定 channel（均不可用时再
  新增 `flake.nix` `pins`）暂不升级以减少本地 patch，并在回归表记录恢复判据。
- 新增或改变包、平台、pin、patch、wrapper 或例外时，同步[支持表](docs/packages.md)和
  [定制记录](docs/regression/AGENTS.md)，核对 `.github/release-platforms.json` 的发布排除项。
- 先在本地可用环境验证受影响目标并执行全平台 eval。构建成功后检查链接、搬迁和实际运行；
  eval、缓存命中、实际编译、smoke test 与待 CI 验证的平台分别报告。本地缺少
  `aarch64-linux` 或 `aarch64-darwin` 环境时，默认假设其余适用平台可正常构建，一并接入
  或提交后等待 CI 结果；CI 失败时再定向修复、排查或停用对应平台。
- `bm` 安装 tar.gz，不解析包依赖；同级 runtime 需分别安装。Nix cache 与工具发布分别
  判断完成状态。修改归档、OCI 或 cache 协议时同步消费方、workflow 和[发布模型](docs/release-model.md)。
- 沟通默认用中文，先报告结果、证据和剩余问题。已明确的目标与授权继续执行；需要确认时
  给出具体改动、原因和选择，不重复询问。Commit 不添加 `Co-authored-by`。
- 文档只保留当前规则。根文档负责目标和入口，组件 `AGENTS.md` 负责契约，skill 负责流程，
  实现旁注释负责原因；各处使用相对链接，不重复包名单、参数表或测试历史。

## Workflows

| 工作 | 入口与 skill |
| --- | --- |
| 接入新包、扩展平台或恢复已归档包 | [add-package](.agents/skills/add-package/SKILL.md) |
| 排查修复已有包故障、停用平台或归档下线包 | [fix-package](.agents/skills/fix-package/SKILL.md) |
| 更新 nixpkgs channel lock 并修复升级引入的破坏 | [update-nixpkgs](.agents/skills/update-nixpkgs/SKILL.md) |
| 按回归表验证并移除过时 patch、override、pin 或恢复平台 | [regress-customizations](.agents/skills/regress-customizations/SKILL.md) |
| 在 macOS ARM64 上构建、验证或复现问题 | [debug-macos-arm](.agents/skills/debug-macos-arm/SKILL.md) |
| 给 nixpkgs 提交修复、处理已有 PR 的 review 或检查是否已被上游覆盖 | [submit-nixpkgs-fix](.agents/skills/submit-nixpkgs-fix/SKILL.md) |
| 触发、排查或修改 CI 构建、中间缓存、发布与清理 | [operate-release-ci](.agents/skills/operate-release-ci/SKILL.md)、[发布模型](docs/release-model.md) |
| 修改包选择、manifest schema 或 flake outputs | `lib/`、`flake.nix`，先读[包构建](docs/package-strategies/AGENTS.md) |
| 修改产物整理、校验与归档 | [cmd/artifact/AGENTS.md](cmd/artifact/AGENTS.md) |
| 修改安装器 `bm` | [cmd/binman/AGENTS.md](cmd/binman/AGENTS.md) |
| 修改 Nix cache | [cmd/nixcache/AGENTS.md](cmd/nixcache/AGENTS.md) |

组件改动按各目录的验证命令执行；无需为普通组件开发另建 skill。
