# Package builds

本目录说明构建方式和运行边界。常见包工作流分别按
[add-package](../../.agents/skills/add-package/SKILL.md)、
[fix-package](../../.agents/skills/fix-package/SKILL.md)、
[update-nixpkgs](../../.agents/skills/update-nixpkgs/SKILL.md) 和
[regress-customizations](../../.agents/skills/regress-customizations/SKILL.md) 执行；
当前平台支持见[支持表](../packages.md)，待移除的修正见[定制记录](../regression/AGENTS.md)。

## Package sets

[`lib/make-system-outputs.nix`](../../lib/make-system-outputs.nix) 选择构建环境：

| 平台 | 静态 package set | 本地包与 build-tool 修正 |
| --- | --- | --- |
| `x86_64-linux` | `pkgsCross.musl64.pkgsStatic` | 启用 |
| `aarch64-linux` | `pkgsCross.aarch64-multiplatform-musl.pkgsStatic` | 显式复用 x86_64 修正；不自动应用公共 build-tool 修正 |
| `aarch64-darwin` | 原生 `pkgsStatic` | 启用 |

Linux target 使用 musl，build tools 可复用 glibc 工具链。
正式包递归检查 native input 的 host platform 是否等于 consumer 的 build platform。
[`packages/static-overrides.nix`](../../packages/static-overrides.nix) 只接入公共 Go/Haskell
builder 修正；Graphite2 和 Skaware 在各 producer 文件维护
局部 scope，由 [`packages/default.nix`](../../packages/default.nix) 显式选择消费方。
单包工具修正直接并入该包的本地实现。
`lib/make-system-outputs.nix` 负责构建环境与输出组装，不维护具体包修正。
构建期工具选择和局部 overlay 见 [Build tools](build-tools.md)。

Manifest schema 见 [`packages/upstream.nix`](../../packages/upstream.nix)，校验由
[`lib/make-manifest-packages.nix`](../../lib/make-manifest-packages.nix) 实现。
未知字段、平台、channel、错误类型以及空或重复 output 必须在 eval 时失败。

[`packages/intermediates.nix`](../../packages/intermediates.nix) 选择需要独立缓存的中间输出，
返回 `{ name = derivationOutput; }`，每个目标选择一个 output，多个 output 分别命名。使用消费方相同的
`envs.<channel>.pkgs` / `pkgsStatic`，通过 `lib.getOutput` 选择非默认 output，不复制
derivation 或硬编码 store path。`intermediates.<system>.<name>` 可直接构建，但不进入
`packages`、`tarballs` 或支持表；缓存与 GC 流程见 [Release and cache](../release-model.md)。

每个平台按最终导出名接线，名称在该平台只能对应一个来源。
[`merge-package-sets.nix`](../../lib/merge-package-sets.nix) 在读取包集合时检查 upstream/local、
本地分组及 manifest alias 的冲突，并报告平台、名称与来源；`all`、`all-fast` 为保留输出名。
同名包可以在不同平台选用不同来源。构建期 package-set overlay 与 derivation override
继续用于修正依赖和构建参数。

包选择与重名门禁检查：

```bash
nix build .#checks.x86_64-linux.package-selection
nix build .#checks.x86_64-linux.package-scopes
nix flake check --all-systems --no-build
```

## Local packages

- 在 `packages/<name>/` 保存定制，通过 `packages/default.nix` 显式接入。
  平台处理明显不同时拆成 `linux.nix` / `darwin.nix`。
  ARM64 Linux 显式选择与 x86_64 共用的修正，不自动合并其他本地分组。
- 共享工具链或 runtime 的包可共用目录，不再增加子级 index。
  `packages/regression/<name>/` 收纳有望由 nixpkgs 修复替代的构建或依赖 workaround，
  可包含需要逐项回归的修正；文件头说明可上游的部分。产品 wrapper、资源布局和功能配置
  留在对应包目录。一个文件同时包含两类定制时保留完整实现，用注释区分删除条件，
  不为分类拆出额外转发或包装层；实际共用的依赖修正按 producer 提取。
- 只有面向独立使用的工具才返回到包集合。仅供其他包使用的库和 helper 在
  `packages/default.nix` 的 `let` 中接线，随消费方构建，不生成独立 artifact。
- 暂时停用的本地包移入 `packages/archived/<name>/`，并断开 `packages/default.nix`
  接线、支持表与活跃回归记录；恢复时移回 `packages/` 并重新接线即可。
- 资源 wrapper 根据自身路径定位真实入口、数据和 helper；同级 runtime wrapper 根据
  自身路径定位共同 `store/`。不要依赖构建期绝对路径。
- Artifact 负责整理、校验和归档；包的功能、资源路径和链接问题在 derivation 中修复。

## Topics

只读与本次改动有关的专题。

| 问题 | 文档 |
| --- | --- |
| 静态链接、CA、资源路径、s6 | [C / autotools](c-autotools.md) |
| native input、splicing、Rust/LLVM 缓存、局部 overlay | [Build tools](build-tools.md) |
| Go SDK、CGO、资源路径 | [Go](go.md) |
| 外部 JDK、JAR 与 native helper | [Java](java.md) |
| 静态 Node 与 JS wrapper | [Node.js](nodejs.md) |
| Perl runtime、XS 与 wrapper | [Perl](perl.md) |
| CPython 静态扩展与 wrapper | [Python](python.md) |
| 裁剪输出、动态库和宿主依赖例外 | [产物边界](special-cases.md) |

## Probe

```bash
nix build .#probe.<system>.<channel>.<attr>
```

Probe 从锁定 channel 的 raw `pkgsStatic` 取顶层 attr，走完整 artifact 流程；绕过
manifest、本地包、`static-overrides.nix` 和 native-input 检查。
因此 probe 成功后仍要验证正式输出；probe 失败也可能是正式 build-tool 修正已解决的问题。
它仍执行 artifact 公共修正，不能据此证明公共修正可删除。

Channel 名见 `flake.nix`；probe 路径去掉版本号中的点，如 `25.11` 写作 `2511`。
带点的嵌套 attr 不支持此入口，改用一次性 Nix 表达式或正式接线验证。

## Verification

```bash
nix build .#packages.<system>.<name>
nix build .#tarballs.<system>.<name> --out-link result-archive
```

在 `x86_64-linux` 上可直接交叉构建正式接入 `aarch64-linux` 的包，按最终导出名选择：

```bash
nix eval --json .#cross.aarch64-linux --apply builtins.attrNames
nix build '.#cross.aarch64-linux.s6^*' --no-link --print-out-paths
```

`cross.aarch64-linux.<name>` 构建可搬运目录，`^archive` 选择 tar.gz，`^*` 同时返回两者。
它使用 ARM64 的 manifest、channel、output 与本地修正，在 x86_64 上运行构建工具和 artifact 校验，
并检查归档中的 Linux ELF 为 AArch64。需要执行目标程序的构建步骤和运行测试仍需要可执行 ARM64
代码的环境。正式发布和缓存以目标平台原生构建为准。

把归档解压到不同目录后验证：

- Linux：对入口和 helper 用 `file`、`readelf -l -d` 检查静态 ELF、无动态 interpreter
  或依赖；musl 来源还需核对构建 package set。`file` 本身不能证明 libc 种类。
- macOS：对所有 Mach-O 用 `otool -L` / `otool -l` 检查依赖和 rpath，修改 load command
  后用 `codesign --verify --strict` 验证签名。
- 功能 smoke test：运行 `--version` 及涉及改动的功能。Wrapper 必须验证资源、CA、helper
  和同级 runtime；仅能启动不足以证明资源路径正确。确认无实际运行期 `/nix/store` 依赖。

先在本地可用环境验证受影响目标，再按影响范围运行包选择与 scope 门禁、
`nix flake check --all-systems --no-build`、`nix build .#all-fast` 或对应组件测试。
本地缺少 `aarch64-linux` 或 `aarch64-darwin` 环境时，默认假设其余适用平台可通过构建并一并
接入或提交，等待 CI 验证结果。报告时写清执行平台、命令、成功/失败阶段和待 CI 验证项，将
eval、缓存命中、source 构建、artifact 校验与 smoke test 分开说明。

## Syncing docs and metadata

- 更新 derivation 头部的当前问题、修正与删除条件，删掉已失效的注释；wrapper、资源布局、
  多版本输出和同级 runtime 另说明保留理由。
- 同步[定制记录](../regression/AGENTS.md)与[支持表](../packages.md)：
  - 支持表按软件自身支持范围和明确的产品族平台边界分为 Cross-platform、Linux-only 和
    macOS-only；单纯构建失败或尚未接入只在对应平台标为 `—`，不改变分组。
  - 支持表按平台接线标记上游、本地定制和 pin，默认发布排除项不单独标记；内部依赖不列入
    支持表，独立工具以各自 workflow 为准。
  - 核对各平台实际导出包名：

    ```bash
    nix eval --json .#sources \
      --apply 'builtins.mapAttrs (_: builtins.attrNames)'
    ```

- 包名、平台或慢包范围变化时核对 [`.github/release-platforms.json`](../../.github/release-platforms.json)，
  清理失效排除项；接线或 scope 变化时同步 [`lib/package-selection-tests.nix`](../../lib/package-selection-tests.nix)
  与 [`lib/package-scope-tests.nix`](../../lib/package-scope-tests.nix)。
- 修改共享规则或协议时更新其所属文档；不把包级流水写回根 `AGENTS.md`。
