# Nixcache Agent Guide

`cmd/nixcache/` 是本仓库专用的 GHCR-backed Nix binary cache，提供 `push`、
`serve`、`probe`、`discover`、`compact`、`prune` 和 `size`。全局约束见根 [`AGENTS.md`](../../AGENTS.md)，CI
触发与发布流程见 [`docs/release-model.md`](../../docs/release-model.md)。

## Design

Nix 用 `nix path-info -r` 与 `nix copy --no-recursive --to file://...` 仅导出缓存缺失的
store path（NAR 与 narinfo），Go 负责校验、OCI 上传、压缩合并和只读 HTTP 服务。二进制以
`CGO_ENABLED=0` 构建；只有 `push` 调用宿主 `nix`。

| 字段 | 用途 |
| --- | --- |
| base catalog | 每平台唯一基线 tag `base-<system>`，由 `compact` / `prune` 原子更新 |
| delta catalog | 并发无锁写入的不可变增量 tag `delta-<system>-<UTC时间>-<random>`，仅含缺失 path |
| absorbed | 基线记录当前仓库中已被折叠的 delta tag 列表，防止部分删除失败时残留旧 delta 覆盖新基线 |
| missingSince | 条目首次被 `prune` 发现不可达的 UTC 时间，用于计算 `--retain-days` 宽限期 |

所有读写端直接从 GHCR 读取 `base-<system>` 和待合并的 `delta-<system>-*`，无需生成
冻结索引文件或依赖 GitHub Actions artifact；NAR 按 SHA-256 digest 全局去重，按需流式读取。

## OCI Schema

Cache repository：

```text
ghcr.io/curoky/standalone-binaries-cache
```

Tags：

```text
base-<system>
delta-<system>-<UTC时间>-<random>
```

Catalog metadata 层为 gzip 压缩 JSON，media type 为
`application/vnd.curoky.nixcache.catalog+json+gzip`；NAR 层 media type 为
`application/vnd.curoky.nixcache.nar`。

所有 manifest 的 `config` 统一使用 2 字节 `{}`（`application/vnd.oci.empty.v1+json`）：
- 去重 NAR 层数 ≤ 1000 时（普通单包 delta 与小基线），发布为单个 OCI Image Manifest：
  `layers[0]` 为 gzip catalog blob，其余层为按 digest 排序的 NAR blob；读端 2 次请求并校验每条 entry 均有匹配 NAR 层。
- 去重 NAR 层数 > 1000 时（压缩基线），发布为 OCI Image Index：`manifests[0]`
  （`org.nixos.nixcache.role=catalog`）承载 gzip catalog blob，`manifests[1..K]`
  （`org.nixos.nixcache.role=chunk`）每片最多 1000 个 NAR descriptor；读端并行拉取并校验所有 chunk
  manifest，确保每条 entry 均被真实 chunk 的 NAR descriptor 固定。

`loadSnapshot` 读取过程中若已列举的 `base` 或未吸收 `delta` 发生 404（例如并发 `compact` 切换代际），
不静默跳过，而是从 `tags/list` 重新加载整份一致代际快照（最多 3 次）。

读取阶段 fail-closed 校验 media type、system、createdAt、store hash、narinfo（保留
`Provenance` 原文）、NAR URL、digest 与 size；manifest 与 catalog 正文先由 ORAS 校验
size/digest，解压前后上限均为 64 MiB。

## Commands

`push [--cache <url>] <store-path>...` 先通过 `nix path-info -r` 计算完整 closure 并筛出
缓存缺失 path：指定 `--cache` 时向本地 `serve` 发送 loopback `GET /*.narinfo` 校验并获取已缓存
narinfo（零 GHCR metadata 读取）；未指定时直接加载 GHCR 索引。全部命中时直接退出；否则先用
已缓存依赖的 `.narinfo` 预填临时目录，再仅对缺失 path 执行 `nix copy --no-recursive`，有限并发
上传新增 NAR，发布单个 `delta-<system>-*`。
`NIX_SIGNING_KEY_FILE` 传给 Nix。

`serve [--host <host>] [--port <port>] [--refresh <duration>]` 默认监听 `127.0.0.1:37515`。支持 IPv6
（例如 `--host ::1`）；port 范围为 0–65535，`--port 0` 自动分配可用端口，日志输出实际
监听地址。服务无认证，非 loopback 监听仅用于可信网络，不得暴露公网。启动时加载一次
宿主平台的 `base-<system>` 与待合并 `delta-<system>-*`，构建不可变 `cacheSnapshot` 原子发布
（`--refresh > 0` 时按指定周期后台重建 snapshot，默认 0 关闭）：
加载完成前 `/nix-cache-info` 返回 `503`，Repository 不存在视为空 cache，加载错误终止服务。
`narinfo` miss 与 `/nar/` 传输均写入日志，直接透传 `http.ResponseWriter` 保留 streaming 接口。
ORAS 使用独立连接池与针对 429 限流增强的退避重试（16 并发、最多 8 次重试、最大等待 10s）；
metadata 超时覆盖正文读取，NAR streaming 沿用调用方 context。`serve` 只读，不删除任何远端版本。

`probe [--system <system>] [--missing] <store-path>...` 直接从 GHCR 加载 `--system`
（默认宿主平台）索引并检查一个或多个确切 `StorePath`。默认模式全部命中退出 `0`、任一缺失
退出 `1`、协议/网络错误退出 `2`；`--missing` 模式逐行输出缺失的 store path 并退出 `0`
（错误仍退出 `2`）。

Cache 自身不签名；从其他 cache 复制的 narinfo 可能保留原签名，本仓库构建的 path
通常没有签名。CI 必须把固定的 loopback store URL 配置为 `trusted=true`，不得用全局
`require-sigs=false` 放宽其他 substituter：

```text
http://127.0.0.1:37515?trusted=true
```

`discover --system <system> --artifact-suffix <suffix> --roots <JSON>` 在单进程内
检查一个平台的所有候选。Roots 使用 `cacheRoots.<system>` 的包名映射，每个值含
`out`、`archive` 和 `sources`。直接从 GHCR 加载该平台索引检查所有 roots，并以 16 并发校验
工具 repository 的 OCI manifest（单 tar.gz layer、layer 存在以及
`dev.curoky.standalone.system`、`dev.curoky.standalone.out-path`、
`dev.curoky.standalone.archive-path` annotations）。成功输出按包名排序的 JSON array，
条目含 `name`、`cacheReady` 和 `published`；空集合输出 `[]`。认证、网络或协议错误以非零退出。

`compact [--system <system>]` 将待合并的 `delta-<system>-*` 折叠进 `base-<system>`
（省略 `--system` 时处理全部三个平台；无待合并 delta 的平台跳过）。原子发布新基线后，
同时检查未 compact 平台的活跃 `base-*` 与全部活跃 `delta-*` 保护跨平台共享的 NAR chunk manifest，再通过
GitHub Packages REST API 按“先父 index/manifest、后未引用子 chunk manifest”的顺序删除
被替代的版本（全平台 compact 时一并清理残留的孤儿 untagged 版本）。在 `build.yaml` 与
`cache-intermediates.yaml` 尾部自动运行，保持 tag 数量有界。

`prune --roots <JSON> [--retain-days 7] [--dry-run]` 根据 `nix eval --json .#gcRoots`
（包含全部三个平台、每个平台非空有效 store path 列表）执行垃圾回收。Workflow 固定读取
master，全平台 eval 失败不执行删除。

中间输出由 [`packages/intermediates.nix`](../../packages/intermediates.nix) 选择，使用现有
`push <output-path>` 上传。CLI 和 OCI schema 不区分包与
中间输出；不扫描任意包的构建依赖，不生成 tar.gz，也不自动缓存整棵构建依赖树。
执行入口为独立的 [`cache-intermediates.yaml`](../../.github/workflows/cache-intermediates.yaml)，
普通包 workflow 只消费已有缓存。

1. 加载三平台全部 `base-*` 与 `delta-*`，合并为平台条目表后按 `gcRoots` 与 narinfo
   `References` 遍历可达 closure；未缓存的 root 只报告，已有 root 的传递引用缺失则停止。
2. 可达条目清除 `missingSince` 并保留；不可达条目首次发现时记录 `missingSince = now`
   并保留，满 `--retain-days`（默认 7 天；`0` 表示立即清理）后丢弃；所有处于宽限期内的条目
   同时作为保留根，递归保护其完整传递依赖闭包，确保基线中任何可查条目均 100% 可恢复。
3. 仅对有 delta、标记变更或条目丢弃的非空平台原子发布新的 `base-<system>`（无变更平台复用
   原基线），汇总三平台所有存活 manifest/index/chunk digest 作为保留集合，随后先删被替代或
   带 tag 的旧版本，再删其余未被引用的 untagged 子 manifest。`--dry-run` 只读校验。

`build`、中间缓存与 `prune` 共用 workflow concurrency group，确保 `compact` 和 `prune`
作为单写者运行。`size` 统计 catalog 与按 digest 去重后的 NAR payload 大小，不代表
GHCR 的计费空间。

## Binary Distribution

工具 tag 为 `nixcache-<architecture>`，单 tar.gz layer 的布局为 `nixcache/bin/nixcache`；
通过 `bm install nixcache` 安装。发布与 CI 消费顺序见
[Release and cache](../../docs/release-model.md#command-builds)。

- 修改 repository、tag、media type、catalog metadata 或归档布局时，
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
