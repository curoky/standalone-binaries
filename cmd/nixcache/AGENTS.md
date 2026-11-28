# Nixcache Agent Guide

`cmd/nixcache/` 是本仓库专用的 GHCR-backed Nix binary cache，提供 `push`、
`index`、`serve`、`probe`、`publication`、`discover`、`prune` 和 `size`。全局约束见根 [`AGENTS.md`](../../AGENTS.md)，CI
触发与发布流程见 [`docs/release-model.md`](../../docs/release-model.md)。

## Design

Nix 用 `nix copy --to file://...` 生成 closure、NAR 和 narinfo，Go 负责校验、OCI 上传和
HTTP 服务。二进制以 `CGO_ENABLED=0` 构建；只有 `push` 调用宿主 `nix`。

| 字段 | 用途 |
| --- | --- |
| snapshot | 原始 `flake.lock` 的 SHA-256，用于上传归属和 retention 分组 |
| segment | 一次 push 的不可变 OCI manifest，包含单包、单平台的完整 closure |
| packageKey | `push --key` 或 `NIXCACHE_PACKAGE_KEY` 指定的稳定包名，作为 retention 去重键 |
| runId | 诊断信息，与随机后缀一起保证并发 tag 唯一 |

同平台 segment 按确切 store path 跨 snapshot 复用；NAR 按 digest 去重。
`serve` 读取宿主平台的全部 segment，不读取 checkout 的 lock；校验 tag 与 metadata 的
system 一致。重跑新增 segment，已发布 tag 不可修改，否则内存 metadata 缓存会失真。

## OCI Schema

Cache repository：

```text
ghcr.io/curoky/standalone-binaries-cache
```

Segment tag：

```text
v1-<snapshot-prefix>-<system>-<run-id>-<random-id>
```

每个 segment 是 OCI image manifest：第一层是
`application/vnd.curoky.nixcache.segment.v1+json` metadata，其余层是
`application/vnd.curoky.nixcache.nar.v1` NAR blob。每个 NAR descriptor 的
`org.nixos.store.hash` annotation 对应一个 metadata entry。

读取 segment 时 fail-closed 校验 tag、metadata、store hash、narinfo、NAR URL、
digest、size、media type 和 annotation 一致。Manifest 和 metadata 正文先用 ORAS 校验
实际 size/digest，再解析 JSON，单个对象上限 64 MiB；不只信任响应 header。

## Commands

`push --key <package-key> <store-path>...` 创建临时 file cache，有限并发上传 NAR，最后
发布 metadata 和按 store hash 排序的 layer。`--key` 或
`NIXCACHE_PACKAGE_KEY` 必填；`NIX_SIGNING_KEY_FILE` 传给 Nix。

`index [--system <system>] <path>` 从 GHCR 加载并校验目标平台全部 segment，将合并后的 narinfo 和 NAR
descriptor 写入版本化的冻结索引文件。索引不包含 NAR payload；空 cache 也会生成合法文件。
默认宿主平台；显式 system 只允许项目支持的三个平台，供 Linux planning job 创建其他平台的
index。该文件供同一 workflow run 的 build jobs 共享；`serve --index` 仍须匹配实际宿主。

`serve [--host <host>] [--port <port>]` 默认监听 `127.0.0.1:37515`。支持 IPv6
（例如 `--host ::1`）；port 范围为 0–65535，`--port 0` 自动分配可用端口，日志输出实际
监听地址。服务没有认证，非 loopback 监听仅用于可信网络，不得直接暴露公网；自定义地址时
须同步设置客户端 `probe --cache` 和 Nix substituter，CI 默认地址不变。

`serve --index <path>` 严格校验版本、平台、narinfo 和 NAR descriptor 后直接加载冻结索引，
不列举 segment，也不周期刷新 metadata；NAR payload 仍按需从 GHCR 流式读取。文件缺失、
损坏或平台不匹配必须失败，不得回退到远端全量加载。未指定 `--index` 时维持 live 模式。

Live 模式首次并发加载同平台所有现存 segment 的 manifest 和 metadata，不预下载 NAR payload。
每 5 分钟重新列举 tag，仅读取新增 segment，并从内存移除已消失的 tag；未变化的不可变
segment 不重复请求 manifest 或 metadata，集合无变化时直接复用已发布的 index snapshot。
ORAS 使用独立连接池和内置 HTTP 重试；metadata 操作的超时覆盖正文读取，NAR streaming
沿用调用方 context，不套用 metadata 的短超时。

每次成功刷新按 `CreatedAt`、tag 升序合并 entries，同一 store hash 选择最新 narinfo；
NAR index 独立收录所有保留 segment 的 URL，不能只从最新 narinfo 生成，否则客户端刚
取得的旧 URL 会失效。同一 URL 的 digest/size 冲突直接失败。两个 index 与 readiness
由不可变 snapshot 原子发布，请求不持有索引锁；narinfo index 只存响应文本，NAR index
只存 digest/size。访问日志使用 `httpsnoop` 保留 `io.ReaderFrom` 等 HTTP streaming 接口。
删除最新记录后，仍存在的旧 segment 可继续提供该 path。
日志记录 snapshot 数、复用/加载/移除 segment 数和耗时。

首次加载完成前 `/nix-cache-info` 返回 `503`。Repository 不存在视为空 cache；首次加载
错误终止服务，周期刷新错误保留完整的上一份 index 和 segment 缓存，不提交部分结果。
列举后读取时消失的 segment 跳过，不记入缓存，后续重新出现时会再次读取。`serve` 只读，
不删除任何远端 segment。

`probe <store-path>` 查询本地 `serve` 的确切 narinfo，并验证其中的 `StorePath`。退出码
`0` 表示命中，`1` 表示明确的 `404` miss，`2` 表示连接、HTTP 或 narinfo 协议错误。CI
只能把 `1` 当作待构建；其他非零状态必须终止 discovery。

Cache 自身不签名；从其他 cache 复制的 narinfo 可能保留原签名，本仓库构建的 path
通常没有签名。CI 必须把固定的 loopback store URL 配置为 `trusted=true`，不得用全局
`require-sigs=false` 放宽其他 substituter：

```text
http://127.0.0.1:37515?trusted=true
```

`publication <tag> <system> <out-path> <archive-path>` 独立查询工具 repository 的 OCI
manifest，校验单 tar.gz layer 和以下 manifest annotations，并确认 layer 存在：
`dev.curoky.standalone.system`、`dev.curoky.standalone.out-path`、
`dev.curoky.standalone.archive-path`。退出码与 probe 一致；缺少 annotations 或身份不匹配
为待发布，认证/网络/协议错误不能当作 miss。Nix cache 命中不是发布完成的证明。

`discover --system <system> --artifact-suffix <suffix> --index <path> --roots <JSON>` 在单进程内
检查一个平台的所有候选。Roots 使用 `cacheRoots.<system>` 的包名映射，每个值含
`out`、`archive` 和 `sources`。先严格加载冻结 index，按确切 store path 检查所有 roots，
再以 16 并发复用同一 registry client 检查 publication；不启动 HTTP server，不下载 NAR。
成功输出按包名排序的 JSON array，条目含 `name`、`cacheReady` 和 `published`；空集合输出
`[]`。明确缺失通过布尔值表示，输入、index、网络或协议错误以非零退出，不输出部分结果。
包选择与 matrix 保留在 workflow 中。

清理只由 `prune --roots <JSON>` 执行。Roots 来自 `nix eval --json .#gcRoots`，包含
全部三个 system，每个平台是非空 store path 列表。Nix 将发布包的 out、archive、source
与选定中间输出合并去重，GC 不区分 root 的用途。缺参数、平台、空列表或无效 path
均失败。Workflow 固定读取 master，全平台 eval 失败不执行删除。

中间输出由 [`packages/intermediates.nix`](../../packages/intermediates.nix) 选择，使用现有
`push --key intermediate/<name> <output-path>` 上传。CLI 和 OCI schema 不区分包与
中间输出；不扫描任意包的构建依赖，不生成 tar.gz，也不自动缓存整棵构建依赖树。
执行入口为独立的 [`cache-intermediates.yaml`](../../.github/workflows/cache-intermediates.yaml)，
普通包 workflow 只消费已有缓存。

1. 按 roots 和 narinfo References 遍历 closure，每个 path 选最新 segment 提供者并保护
   完整 segment。未缓存的 root 只报告；已有 root 的引用缺失则停止。跨 snapshot 命中
   不需要重新上传才能得到保护。
2. 对其余数据应用历史保留：按 system 保留最近 `--snapshot-keep`（默认 2）个 snapshot；
   其中按 package 保留最新 segment 起 `--package-retain-days`（默认 2）天的记录，并至少
   保留 `--package-keep`（默认 2）份；空 packageKey 仍保留。当前 roots 优先于历史淘汰。
3. GC 记录位于同 repository 的 `gc-v1-<UTC时间>-<random>` tag；单 metadata layer 的
   media type 为 `application/vnd.curoky.nixcache.gc.v1+json`。Version 1 记录包含
   `createdAt` 和 `candidates[tag] = {digest, since}`，与 segment 的 v1 schema 独立。
4. 候选须在已持久化记录中等待至少 24 小时，此次仍可删除且 manifest digest 未改变，才
   可删除。重新可达或 digest 变化会重置宽限期；不是按上传时间推算失去引用的时间。
5. 本次时间必须晚于最新记录，时钟回退停止；一次 prune 共用同一份 tag 列表读取 segment
   和 GC 记录。删除前解析全部目标 GitHub version ID，并有限并发复核 segment digest；
   全部预检成功后先发布新的 GC 记录，再
   回收旧 GC 记录，最后删除合格 segment。失败重试读取最新记录，不恢复已取消的候选。

GC 记录只允许单写者；build、中间缓存与 prune 共用 workflow concurrency group，不得与另一个 prune
或上传流程并发。只保护当前 master；历史分支按上述历史保留规则处理。
`--dry-run` 会执行只读请求，但不上传记录或发出删除请求。`size` 只统计 segment 的 metadata
和 NAR layer payload 并按 digest 去重，不包含 GC 记录，也不代表 GHCR 的计费空间。

## Binary Distribution

工具 tag 为 `nixcache-<architecture>`，单 tar.gz layer 的布局为 `nixcache/bin/nixcache`；
通过 `bm install nixcache` 安装。发布与 CI 消费顺序见
[Release and cache](../../docs/release-model.md#command-builds)。

- 修改 repository、tag、media type、segment metadata、retention identity 或归档布局时，
  同步发布 workflow、安装契约和 `docs/release-model.md`。
- 保持 repository-specific 实现，不为假设中的 registry 或 cache backend 预造抽象。

## 验证

```bash
CGO_ENABLED=0 go test ./cmd/nixcache
CGO_ENABLED=0 go vet ./cmd/nixcache
CGO_ENABLED=1 go test -race ./cmd/nixcache
go test -run '^$' -bench . -benchmem ./cmd/nixcache
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/nixcache
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build ./cmd/nixcache
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./cmd/nixcache
```

真实 Nix round-trip（环境变量接受空格分隔的多个 path，可同时验证 out/archive/source）：

```bash
NIXCACHE_TEST_STORE_PATH=/nix/store/<path> \
  CGO_ENABLED=0 go test -run '^TestNixRoundTrip$' -v ./cmd/nixcache
```
