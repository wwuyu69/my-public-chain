# Pactus 审计基线

- 基线时间：2026-12-21 01:16:40 +08:00
- 审计对象：`01-pactus`
- 上游仓库：`https://github.com/pactus-project/pactus.git`
- 基线分支：`main`
- 基线提交：`04849a35496d8d852e47b73996dec8f05f899fcf`
- 提交时间：2026-12-20T17:14:44+08:00
- 提交概要：`test(sync, network): generate gomock mocks for Synchronizer and Network (#2548)`

我使用 `git branch --show-current`、`git rev-parse HEAD`、`git status --short` 确认基线；基线确认期间未进行 fetch、pull、checkout、commit 或仓库写入。

## 1. Git 状态

| 项目 | 结果 |
| --- | --- |
| 当前分支 | `main` |
| HEAD | `04849a35496d8d852e47b73996dec8f05f899fcf` |
| `git status --short` | 无输出 |
| 退出码 | `0` |
| 基线工作区 | 干净 |

## 2. Go 工具链

| 项目 | 结果 | 证据 |
| --- | --- | --- |
| `go.mod` 要求的 Go 版本 | `1.27.3` | `go.mod:3` |
| 模块名 | `github.com/pactus-project/pactus` | `go.mod:1` |
| Docker 构建 Go 版本 | `golang:1.27.3-alpine` | `Dockerfile:1` |
| CI Go 版本 | `1.27.3` | `.github/workflows/{coverage,deadlock,gui,linting,releaser,testing}.yml` 中的 `actions/setup-go` |
| 动态验证 Go 版本 | `1.27.5` | `go version` |
| 构建/测试 | 9 条 Go 测试通过 | `poc-run.log` |

`docs/install.md:5-6` 仍写 “Go 1.21 or higher”，与 `go.mod`、Dockerfile 和 CI 固定的 `1.27.3` 不一致。复现环境应使用不低于 `1.27.3` 的 Go 版本；本次动态验证使用 Go `1.27.5`。

## 3. 模块与主要依赖

`go.mod` 的直接依赖较多。下面只列与节点安全边界和本次审计直接相关的版本。

| 领域 | 依赖 | 版本 |
| --- | --- | --- |
| P2P 核心 | `github.com/libp2p/go-libp2p` | `v0.51.0` |
| P2P 发现 | `github.com/libp2p/go-libp2p-kad-dht` | `v0.43.0` |
| P2P 发布订阅 | `github.com/libp2p/go-libp2p-pubsub` | `v0.19.0` |
| gRPC | `google.golang.org/grpc` | `v1.85.0` |
| gRPC Gateway | `github.com/grpc-ecosystem/grpc-gateway/v2` | `v2.33.0` |
| Protobuf | `google.golang.org/protobuf` | `v1.36.12` |
| BLS12-381 | `github.com/consensys/gnark-crypto` | `v0.22.0` |
| BLS 兼容实现 | `github.com/kilic/bls12-381` | `v0.1.1-0.20220929213557-ca162e8a70f4` |
| secp256k1 | `github.com/decred/dcrd/dcrec/secp256k1/v4` | `v4.4.1` |
| CBOR | `github.com/fxamacker/cbor/v2` | `v2.10.0` |
| 主状态存储 | `github.com/syndtr/goleveldb` | `v1.0.1-0.20220721030215-126854af5e6d` |
| 钱包 SQLite | `github.com/glebarez/go-sqlite` | `v1.23.0` |
| SQLite 实现 | `modernc.org/sqlite` | `v1.61.1`（间接） |
| Go 密码学扩展 | `golang.org/x/crypto` | `v0.58.0` |
| ZeroMQ | `github.com/go-zeromq/zmq4` | `v0.17.0` |
| 指标 | `github.com/prometheus/client_golang` | `v1.25.0` |
| NTP | `github.com/beevik/ntp` | `v1.6.0` |

其他直接依赖包括 `cobra v1.10.2`、`pflag v1.0.10`、`pelletier/go-toml/v2 v2.4.3`、`gorilla/mux v1.8.1`、`rs/cors v1.11.1`、`gofrs/flock v0.13.1`、`uber/mock v0.6.0` 等，完整清单以 `go.mod` 为准。

## 4. 软件版本与链配置

| 项目 | 结果 | 证据 |
| --- | --- | --- |
| 节点版本 | `1.18.0-beta` | `version/version.json` |
| 当前最新协议版本 | `ProtocolVersionLatest = 5` | `types/protocol/protocol.go:10-23` |
| 协议版本 6 | 代码已准备，尚未启用 | `ProtocolVersion6`、`HasHardenedRules()`，`types/protocol/protocol.go:18-33` |
| 共识实现 | `consensus` 与 `consensusv2` 并存 | `node/node.go:133-135`、`consensus/manager/manager.go:66-108` |
| 共识选择 | `consensus` 的 `IsDeprecated()` 为真后切到 `consensusv2` | `node/node.go:150-153`、`sync/sync.go:672-680` |
| 当前 `IsDeprecated()` | `consensus` 和 `consensusv2` 都返回 `false` | `consensus/consensus.go:562-564`、`consensusv2/consensus.go:551-553` |
| 链类型 | `Mainnet`、`Testnet`、`Localnet` | `genesis/genesis.go:19-42` |
| 链类型判定 | 由创世文档哈希与内置主网/测试网创世哈希比对，其他创世文档归为 `Localnet` | `genesis/genesis.go:243-261` |
| 主网委员会规模 | `51` | `genesis/mainnet.json:6` |
| 主网出块间隔 | `10s` | `genesis/mainnet.json:5` |

### 默认监听与 API 轮廓

| 链配置 | 默认启用的管理接口 | 默认监听 | 钱包服务 | 备注 |
| --- | --- | --- | --- | --- |
| Mainnet | gRPC | loopback:50051 | 关闭 | gRPC 基本认证默认空；HTTP、JSON-RPC、HTML 默认关闭 |
| Testnet | gRPC、HTTP、JSON-RPC | gRPC、HTTP、JSON-RPC 监听所有接口；端口分别为 50052、8080、8545 | 关闭 | 默认 gRPC 基本认证为空；JSON-RPC CORS 默认关闭 |
| Localnet | gRPC、HTTP、JSON-RPC、HTML、ZeroMQ 发布端 | 全部为 loopback；HTML 为临时端口 | 关闭 | pprof 关闭；mDNS、UDP、私网限制启用 |

本表来源为 `config/config.go:146-269`。默认 P2P 端口为主网 `21888`、测试网 `21777`。本表记录配置默认值。

## 5. 顶层结构与入口

顶层源码目录：

```text
.github/
cmd/
committee/
config/
consensus/
consensusv2/
crypto/
docs/
execution/
genesis/
network/
node/
sandbox/
scripts/
sortition/
state/
store/
sync/
tests/
txpool/
types/
util/
version/
wallet/
www/
```

顶层文件：

```text
.dockerignore
.editorconfig
.golangci.yml
.gitignore
CHANGELOG.md
CONTRIBUTING.md
Dockerfile
LICENSE
Makefile
README.md
go.mod
go.sum
```

主要入口和装配关系：

- `cmd/daemon/`：`init`、`start`、`import`、`prune`、`version` 等节点命令。`start` 先获取工作目录 `.pactus.lock`，再进入 `cmd.StartNode`（`cmd/daemon/start.go:43-96`）。
- `cmd/wallet/`、`cmd/shell/`、`cmd/gtk/`：钱包、交互式 RPC 客户端、GUI 入口。
- `cmd/cmd.go:130-184`：加载创世文档、配置和默认钱包，提取 validator 密钥与奖励地址，然后构造并启动节点。
- `node/node.go:57-190`：按 `store -> txpool -> state -> network -> consensus -> sync -> ZeroMQ -> wallet manager -> gRPC/HTTP/JSON-RPC/HTML` 顺序装配节点。两个共识管理器都会创建；当前由 `IsDeprecated()` 决定实际使用的管理器。
- `docs/`：`bootstrap.md`、`install.md`、`metrics.md`、`patching.md` 等操作文档，没有独立的总架构文档。
- 共识规范位于 `consensus/spec/` 和 `consensusv2/spec/`，各含 TLA+ 规范、配置和说明 README。

## 6. 审计范围与证据规则

- 审查覆盖顶层目录、入口文件、核心接口、配置、处理器和必要文档。
- 采用定向读取，未统计全仓库 LOC。
- 动态验证结果见 `poc-run.log`；测试不连接公开网络。
- 证据使用仓库相对路径和行号。

## 7. 脱敏声明

- 本文件只使用仓库相对路径，没有写入本地绝对路径。
- 没有写入私钥、助记词、API Key、Token、真实 IP 或请求头凭据。
- 数据目录、网络密钥、钱包文件的敏感信息不在此展开。
