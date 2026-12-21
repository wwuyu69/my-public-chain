# Pactus 范围、信任边界与威胁模型

- 基线：`main` / `04849a35496d8d852e47b73996dec8f05f899fcf`
- 基线记录：`M0-BASELINE.md`
- 文档用途：记录风险面和待验证假设，不等同于漏洞成立结论；已确认发现见 `M3-FINAL-REPORT.md`。

## 1. 审查边界与证据规则

### 1.1 深度审查候选范围

| 范围 | 目录/文件 | 关注点 |
| --- | --- | --- |
| 启动与装配 | `cmd/`、`node/`、`config/`、`genesis/` | 配置和创世文档加载、钱包与 validator 密钥加载、节点装配、双共识管理器选择 |
| 共识与协议升级 | `consensus/`、`consensusv2/`、`consensus/manager/`、`committee/`、`sortition/`、`types/{proposal,vote,certificate}/` | 投票/提案校验、证书与法定人数、轮次推进、换提议人、协议版本门控、VRF 抽签 |
| 区块与交易 | `types/{block,tx}/`、`execution/`、`sandbox/`、`state/`、`txpool/` | 交易类型规则、签名与编码、手续费、状态根、执行一致性、状态提交、交易池重检 |
| 状态存储 | `store/` | LevelDB 数据布局、公共密钥补回、裁剪、批写、重启恢复 |
| P2P 网络 | `network/`、`sync/`、`sync/firewall/`、`sync/bundle/`、`sync/cache/`、`sync/peerset/` | 连接与身份、gossip/stream 消息、Bundle 解码、限速、握手、区块/证书同步、缓存信任等级 |
| RPC/API | `www/{grpc,http,jsonrpc,html,zmq,guard}/` | 读写接口、钱包服务、认证、代理关系、请求限制、pprof、CORS、发布事件 |
| 钱包与密钥 | `wallet/`、`cmd/wallet/`、`www/grpc/wallet.go` | 助记词和私钥边界、密码校验、钱包文件权限、签名接口、路径约束 |
| 密码学集成 | `crypto/{bls,ed25519,secp256k1,hash}/`、`util/{bech32m,bip39,htpasswd}/` | BLS 聚合与子群检查、域分离、地址派生、密码与 BasicAuth 校验 |
| 网络编解码 | `types/`、`sync/bundle/`、`util/encoding/`、`util/compress` 相关代码 | 严格 CBOR、尾随字节、数组/字节长度、压缩炸弹、nil 与边界值 |

### 1.2 参考材料

- `docs/`、`consensus/spec/`、`consensusv2/spec/` 的 README、TLA+ 规范与配置。
- `www/grpc/proto/` 的接口定义。
- 测试与测试向量：`*_test.go`、`testdata/`、`tests/integration/`、`scripts/`。
- `www/grpc/gen/` 绑定代码只用于确认路由和绑定关系，不把绑定代码本身当作缺陷对象。
- `go.mod` 中第三方依赖的版本与已知行为只作参考，不替代对 Pactus 调用方式的检查。

### 1.3 范围排除项

- 不在真实主网、测试网或第三方节点上发起探测、扫描、泛洪或交易。
- 不审计操作系统、Go 运行时、libp2p、LevelDB、SQLite 等第三方内部实现；只审查 Pactus 的使用方式、边界校验和可达性。
- 不把 GUI 外观、打包、发布流程、文案和一般性能优化列为本次审计主线。
- 不把 `tests/`、构建脚本、CI 配置中的问题直接当作节点漏洞；只有能影响节点安全边界的配置才会进入候选。
- 本文只记录候选不变量，不构成漏洞结论；验证结果见 `M3-FINAL-REPORT.md`。

## 2. 架构与数据流

```text
P2P peers
  -> network (libp2p host, identity key, DHT, gossip, stream)
  -> sync/firewall (bundle decode, network flag, ban, rate limit, consensus signature check)
  -> sync handlers (hello, block request/response, block announce, tx, vote, proposal)
  -> state / consensus / txpool / sync cache
  -> store (LevelDB)
  -> events -> RPC / ZMQ / wallet

RPC clients
  -> gRPC server
  -> gRPC-Gateway HTTP API
  -> JSON-RPC gateway
  -> HTML server (read views, optional pprof)
  -> ZMQ publishers (outbound)
  -> wallet manager (only wallet-enabled gRPC service)

Startup
  -> config/genesis/wallet/network key
  -> cmd.StartNode
  -> Node.NewNode
  -> Store + TxPool + State + Network + Consensus + Sync + Wallet + Servers
```

### 2.1 核心模块边界

| 模块 | 职责 | 关键入口/证据 |
| --- | --- | --- |
| 启动 | 工作目录锁、创世加载、配置恢复、钱包打开、validator/reward 地址读取 | `cmd/daemon/start.go:43-101`、`cmd/cmd.go:130-267` |
| 节点装配 | 创建存储、交易池、状态、网络、两个共识管理器、同步、钱包和 API 服务 | `node/node.go:57-190` |
| 配置/链 | TOML 严格加载、链类型默认配置、创世参数与哈希 | `config/config.go:313-388`、`genesis/genesis.go:156-261` |
| 共识 | `consensus` 与 `consensusv2` 状态机、提案、投票、证书和换提议人流程 | `consensus/`、`consensusv2/`、`consensus/manager/` |
| 委员会/抽签 | 委员会成员和权重、协议版本统计、VRF 抽签与证明 | `committee/committee.go`、`sortition/{vrf,sortition}.go` |
| 交易/区块 | 交易类型、基本检查、区块结构和证书结构 | `types/tx/`、`types/block/`、`types/certificate/` |
| 执行/状态 | 交易规则执行、状态沙盒、区块验证、提交、状态根和委员会更新 | `execution/execution.go`、`state/{validation,state}.go` |
| 存储 | LevelDB 区块、交易、账户、validator、公钥；裁剪和批写 | `store/store.go`、`store/interface.go` |
| 交易池 | 按交易类型分池、费用、lock time、重检和广播 | `txpool/txpool.go`、`txpool/interface.go` |
| P2P 网络 | libp2p 主机、TCP/QUIC、节点身份键、DHT、pubsub、stream、连接门控 | `network/network.go`、`network/{gossip,stream,gater}.go` |
| 同步 | 握手、消息分发、区块/交易/共识消息处理、限速、Session 和区块缓存 | `sync/sync.go`、`sync/handler_*.go`、`sync/cache/cache.go` |
| RPC/API | gRPC、HTTP 网关、JSON-RPC、HTML、ZMQ、请求体守卫和认证 | `www/` |
| 钱包/密码学 | 钱包加密存储、签名、BLS/Ed25519/secp256k1 和地址派生 | `wallet/`、`crypto/` |

### 2.2 已确认的关键装配事实

1. `cmd.StartNode` 从工作目录读取 `genesis.json`、`config.toml`，打开默认钱包，读取 validator 地址和奖励地址，然后把 validator 密钥交给节点（`cmd/cmd.go:130-184`）。
2. `Node.NewNode` 创建 `consensus` 和 `consensusv2` 两个管理器；当前选择逻辑是 `if consV1Mgr.IsDeprecated() { use V2 } else { use V1 }`（`node/node.go:133-153`、`sync/sync.go:672-680`）。
3. 两个共识实现的 `IsDeprecated()` 当前都返回 `false`，因此当前实际选择路径是旧 `consensus` 管理器；但 `consensusv2` 仍被创建并传入同步层。协议升级或实现切换时的状态一致性是本次审计的独立对象。
4. P2P 使用 libp2p 的 `StrictNoSign`、无作者模式，消息作者不由 pubsub 签名层提供；交易、区块、提案、投票、Hello 的签名校验必须在各自消息层完成（`network/gossip.go:32-42`）。
5. P2P 默认 `max_connections=64`，连接管理器低/高水位为 `64/80`；gossip 最大消息 `1 MiB`，stream 最大消息 `8 MiB`；同步 Session 最多 `8` 个，每 Session `720` 个区块，每条消息 `60` 个区块（`network/config.go:41-63`、`network/network.go:179-190`、`sync/config.go:39-53`）。
6. Mainnet 默认 API 只监听 loopback；Testnet 默认配置把 gRPC、HTTP、JSON-RPC 监听在所有接口，且 gRPC 基本认证为空、钱包服务关闭。配置默认值本身是攻击面的一部分（`config/config.go:146-229`）。

## 3. 资产、参与者与信任假设

### 3.1 资产

| 资产 | 破坏目标 | 所在位置 |
| --- | --- | --- |
| 共识安全性 | 让无效区块或冲突区块提交、破坏委员会/抽签/证书规则 | `consensus/`、`consensusv2/`、`committee/`、`state/` |
| 账本状态 | 伪造余额、质押、奖励、手续费或 validator 权力 | `execution/`、`sandbox/`、`state/`、`store/` |
| Validator 私钥 | 伪造投票、提案、交易或提取质押 | 工作目录钱包、`cmd.StartNode` 内存、`consensus` 实例 |
| 钱包助记词/私钥 | 直接转移资金或导出身份 | `wallet/`、wallet gRPC、钱包文件 |
| P2P 身份密钥 | 冒充节点、破坏 peer ID 关联、干扰连接 | `network` 的 `network_key` 文件 |
| 本地配置/创世文档 | 改变链类型、监听地址、数据目录、认证策略 | `config.toml`、`genesis.json` |
| 节点可用性 | 令节点 CPU、内存、连接、磁盘或消息处理耗尽 | `network/`、`sync/`、`txpool/`、`www/` |
| RPC/钱包机密 | 通过管理接口读取助记词、私钥、余额或签名结果 | `www/grpc`、`www/http`、`www/jsonrpc`、`www/html` |

### 3.2 参与者与能力

- 未完成握手的远端 peer：可以建立连接、发送 gossip/stream 消息、占用连接和 Session、消耗解码和签名校验资源。
- 已完成握手的远端 peer：可以发送任意交易、区块公告、区块请求/响应、提案、投票和查询消息。
- 拜占庭 validator：持有合法 BLS validator 密钥，能按协议发送冲突投票/提案，或参与证书聚合。
- 本地 RPC 客户端：在 API 监听可达时，可以调用只读接口、广播交易，并在 wallet service 开启时尝试钱包操作。
- 本地非特权进程/浏览器：若 API 暴露到 loopback 或外部接口，可能触发跨站请求、读取 pprof 或调用认证缺失的 API。
- 拥有本地文件写权限的攻击者：可以修改配置、创世、钱包或数据库；本次审计把本地完全控制视为高权限前提，不把它与远程 P2P 攻击混为一谈。

### 3.3 外部信任假设

- 共识安全以拜占庭容错模型为前提，具体法定人数和权重规则需要用代码和 TLA+ 规范逐条核对，不得仅按文档名称判断。
- 本地操作系统、文件系统访问控制、Go 运行时和密码学库的正确性作为基础假设；库的误用、集成错误和边界输入仍在本项目范围内。
- Bootstrap 节点、DNS、NTP 和本地系统时钟不可完全信任，主要影响发现、连接和时钟偏移判断；它们不应单独决定账本状态。
- `config.toml`、`genesis.json`、钱包文件和网络密钥的完整性由本地运维负责。远程攻击者若只能走 P2P 或 RPC，不得直接修改这些文件。

## 4. 外部输入面与现有控制

### 4.1 P2P 握手与节点身份

- 节点身份由 libp2p 私钥确定；`network_key` 不存在时创建并原子写入（`network/network.go:52-119`、`network/network.go:146-149`）。
- `HelloMessage.BasicCheck` 检查 moniker、agent、签名和公钥列表，最多允许 32 个公钥，并用 `bls.PublicKeyAggregate` 聚合列表中的公钥后验证一条聚合签名（`sync/bundle/message/hello.go:50-87`）。
- `helloHandler` 先校验 PeerID 与连接一致、创世哈希、时钟差、agent 版本和协议版本，再根据入站/出站方向更新 peer 信息；对列表中每个公钥调用 `state.UpdateValidatorProtocolVersion(pub.ValidatorAddress(), agent.ProtocolVersion)`（`sync/handler_hello.go:63-192`）。
- 当前状态更新路径：`state.UpdateValidatorProtocolVersion` 同时更新 store 和委员会中对应地址的内存 validator 对象（`state/state.go:893-901`、`store/validator.go:126-131`、`committee/committee.go:141-149`）。这条路径没有经过区块提交和状态根更新。
- BLS 包使用的套件字符串是基本模式 `BLS_SIG_BLS12381G1_XMD:SHA-256_SSWU_RO_NUL_`，聚合公钥和聚合签名都是点相加；该路径没有单独的逐键持有证明（`crypto/bls/bls.go:8-22`、`crypto/bls/bls.go:29-92`）。

**候选高危假设：** Hello 消息使用对端提供的公钥列表做聚合验证，且列表中的公钥会驱动本地委员会协议版本更新。需要验证：在没有每个公钥持有证明或消息与 validator 身份一一绑定的情况下，是否能构造聚合公钥/签名集合，使未持有某 validator 私钥的 peer 影响其协议版本状态；以及这是否会影响 >75% 委员会权力门槛、`proposeBlockVersion` 或共识行为。

### 4.2 Gossip、Stream 与同步消息

- libp2p gossip 使用 `StrictNoSign`、`NoAuthor`、固定 MessageID 函数和 60 秒 seen 消息窗口（`network/gossip.go:32-58`）。
- Bundle 采用 CBOR，解码前限制读取长度，丢弃尾随字节，并在压缩标志存在时限制解压后大小（`sync/bundle/bundle.go:88-149`）。
- gossip 与 stream 通过 `ShouldBroadcast()` 区分；gossip 方向检查丢弃面向 stream 的消息，stream 方向检查丢弃面向 gossip 的消息（`sync/firewall/firewall.go:92-157`）。
- 防火墙检查 peer 封禁状态、IP 段封禁、Bundle 网络标志、过期高度；对区块、交易、共识 Topic 分别做全局限速和 peer 级限速（`sync/firewall/firewall.go:160-233`、`sync/firewall/firewall.go:285-327`）。
- 共识 Topic 默认限速值为 `0`，按示例配置的说明表示不设限；另有 peer 级签名检查预算，`maxSignatureChecksPerPeer=100`，只统计被判定为伪造的共识消息（`config/example_config.toml:116-128`、`sync/firewall/consensus_check.go:12-22`）。
- 同步层通过 `Session` 管理下载：Session 上限、每 Session 和每条消息的区块数受到配置限制；区块请求要求 peer 已知、请求高度不越界、数量不超过限制（`sync/handler_blocks_request.go:23-110`、`sync/config.go:39-53`）。

**关注点：** 握手是否真正先于所有消息处理；gossip/stream 的消息方向和 peer 状态是否逐 handler 检查；共识 Topic 无限速与签名检查预算的组合是否能在多连接、多 peer 下耗尽 CPU；压缩扩展、CBOR 数组、空指针和重复字段是否在签名校验前施加有界成本。

### 4.3 区块、证书与同步缓存

- `handler_blocks_response` 收到区块数据后先 `block.FromBytes` 再写入 `sync/cache`，随后才调用 `tryCommitBlocks`；代码中仍保留“把区块加入缓存前检查最新高度”的 TODO（`sync/handler_blocks_response.go:20-49`）。
- 区块公告来自任意 peer。对于下一高度，`checkAnnouncement` 用当前委员会验证证书和区块哈希；对更高高度先作为未验证公告缓存，并在提交时再验证（`sync/handler_block_announce.go:21-72`）。
- 缓存区分 `trustVerified` 与 `trustAnnounced`；公告不会覆盖已有条目，而“请求响应”区块被标记为可信并提供替换能力（`sync/cache/cache.go:82-134`）。
- 提交前，`tryCommitBlocks` 从缓存组合同高度的区块和证书，补回被剥离的交易公钥，然后调用 `state.CommitBlock`（`sync/sync.go:589-629`）。
- `state.CommitBlock` 使用证书高度判断下一个高度，验证当前证书、区块、前块哈希和区块执行，随后写 LevelDB 批；批写失败会触发 `Panic`（`state/state.go:526-642`、`state/state.go:615-617`）。

**关注点：** 区块与其证书、前一证书、区块高度和状态高度是否强绑定；未验证的区块/证书能否污染缓存或阻止诚实区块；来自不同 peer 的缓存条目能否被错误组合；State 提交与 Store 批写失败时的恢复路径；裁剪模式下历史和证书的需求是否一致。上述都只作为待验证项。

### 4.4 交易执行与交易池

- 已识别的交易载荷类型：`transfer`、`batch_transfer`、`bond`、`unbond`、`withdraw`、`sortition`、`anchor`（`types/tx/payload/`）。
- 交易基本检查覆盖版本、lock time、memo 长度、金额范围、payload 和 fee；`checkSignature` 位于 `types/tx/tx.go:142-209`。
- 交易池在接受前执行 `trx.BasicCheck()`、过滤 subsidy、检查 payload 类型和 fee，并通过 `execution.CheckAndExecute` 在沙盒中执行；lock time 在严格和非严格模式下的处理不同（`txpool/txpool.go:232-279`、`execution/execution.go:21-80`）。
- RPC `BroadcastTransaction` 直接把解码后的交易交给 `state.AddPendingTxAndBroadcast`（`www/grpc/transaction.go:76-88`）。
- 区块验证检查版本、状态根、proposer、VRF sortition seed、前证书、区块时间和执行结果；区块基本检查要求首笔为 subsidy、禁止重复 subsidy、最多 1000 笔交易（`state/state.go:486-502`、`state/validation.go:13-126`、`types/block/block.go:95-147`）。

**关注点：** 交易池非严格检查与区块严格检查之间是否存在可利用的差异；金额、质押、奖励、手续费和 validator 权力是否存在算术边界或守恒错误；批量转账、anchor、sortition、withdraw、unbond 的资源边界；重复交易、过期交易、公共密钥剥离/补回和 signer/address 绑定的完整性。

### 4.5 RPC/API 与钱包

- gRPC 默认注册 Blockchain、Transaction、Network、Utils 四个服务；只有 `EnableWallet` 为真时才注册 Wallet 服务（`www/grpc/server.go:79-112`）。
- Wallet 服务暴露创建/恢复/迁移/加载钱包、更新密码、读取助记词、读取私钥、签名消息、签名原始交易等方法（`www/grpc/proto/wallet.proto:9-77`）。
- gRPC 基本认证是可选的 unary interceptor；配置要求密码部分为 bcrypt 哈希；没有 TLS 配置，客户端凭据类型也声明不要求传输层安全（`www/grpc/config.go:18-37`、`www/grpc/server.go:79-93`、`www/grpc/basicauth/basicauth.go:19-42`）。
- HTTP 网关通过 insecure gRPC 连接后端，注册 Blockchain、Transaction、Network、Wallet、Utils 路由（`www/http/server.go:69-100`）。
- JSON-RPC 通过 insecure gRPC 连接后端，注册包括 Wallet 在内的五个服务；`origins` 为空时关闭 CORS，但请求仍受 HTTP 方法和请求体守卫约束（`www/jsonrpc/server.go:48-115`）。
- HTTP 和 JSON-RPC 外层都挂载 `guard.Requests`：要求 JSON 内容类型，Body 最大 `4 MiB`（`www/guard/guard.go:9-39`）。
- HTML 服务可以开启 pprof，开启时跟随 gRPC BasicAuth 中间件；否则 HTML 页为本地可读的节点信息（`www/html/server.go:86-135`）。
- GUI 运行路径可以额外启动一个只监听 loopback、随机端口、启用钱包且不带认证的内部 gRPC 服务（`node/node.go:250-274`）。
- 钱包管理器用 `util.SecureJoinPath` 处理 wallet 名称路径，并默认以锁模式打开钱包（`wallet/manager/manager.go:116-119`）。

**关注点：** 在 `enable_wallet=true`、空 `basic_auth`、绑定所有接口或本地非特权进程可达时，助记词/私钥/签名接口的实际暴露面；gRPC、HTTP 网关和 JSON-RPC 的认证行为是否一致；`enable_wallet` 关闭时 JSON-RPC 注册 Wallet 服务的行为；GUI 内部 gRPC 的发现、认证和生命周期；pprof 的访问控制；错误信息、日志和 ZMQ/事件输出是否带出敏感数据。

### 4.6 配置、密钥与启动

- 启动读取 `genesis.json` 和 `config.toml`；自定义 `Localnet` 创世文档会调用 `gen.Validate()`，主网/测试网创世按内置哈希归类（`cmd/cmd.go:217-266`、`genesis/genesis.go:170-261`）。
- 配置文件严格加载时对未知字段报错；加载失败后 `RecoverConfig` 可能重命名备份并重写配置（`config/config.go:313-333`、`cmd/cmd.go:269-330`）。
- 工作目录锁为 `.pactus.lock`；钱包密码可来自 `--password`、`--password-from-file` 或交互输入（`cmd/daemon/start.go:30-77`）。
- 默认钱包使用 Argon2ID 派生和 AES-256-CTR/CBC 加 MAC 的加密方法；新钱包使用 SQLite 存储，回退读取旧 JSON 钱包（`wallet/encrypter/encrypter.go:98-127`、`wallet/wallet.go:48-113`）。
- 网络密钥缺失时创建；`util.WriteFile` 以 `0600` 创建文件，网络密钥采用临时文件加原子重命名（`network/network.go:52-119`、`util/io.go:41-50`）。
- 本地状态目录由 `store.path` 控制；默认数据目录为 `data`，LevelDB 在启动时打开并检查最后证书（`store/config.go:20-50`、`store/store.go:97-150`）。

**关注点：** 命令行密码和 RPC 请求中的密码是否可能进入日志、进程参数或错误链；钱包/网络密钥已有文件的权限是否维持；配置恢复流程是否可能覆盖运维配置；链类型和创世哈希是否在所有启动路径一致；本地网络配置（Testnet 全接口监听、gRPC 空认证）导致的管理面暴露。

## 5. 权限边界

| 主体 | 可执行动作 | 约束 |
| --- | --- | --- |
| 任意远端 peer | 连接、发送 P2P 消息、请求区块、广播交易/共识消息 | 受连接数、消息大小、Bundle 检查、peer/IP 封禁、Topic 限速和签名检查约束 |
| 已握手 peer | 参与同步、公告区块、查询提案/投票 | 需要创世哈希、时间、agent/协议版本、PeerID 和握手方向校验 |
| 拜占庭 validator | 使用合法密钥签署冲突投票/提案 | 受共识算法、证书和委员会权重规则约束；在容错阈值内不应破坏安全性 |
| 只读 RPC 客户端 | 查询链、区块、交易、网络、委员会、交易池 | 取决于监听地址和 gRPC BasicAuth；不含钱包服务时不得导出私钥 |
| 写交易客户端 | 广播、检查、解码交易和构造原始交易 | 交易仍需通过基本检查、状态执行和签名检查 |
| wallet RPC 客户端 | 创建/恢复/加载钱包，签名，读取助记词/私钥 | 需要 `enable_wallet=true`；是否受认证取决于 API 配置；GUI 内部服务不认证 |
| 本地操作者 | 修改配置、创世、钱包、数据目录 | 被视为本地信任根；错误配置可扩大远程攻击面 |
| 钱包管理器 | 在 `WalletsDir` 下创建/打开钱包 | 使用安全拼接；默认锁模式；加密依赖密码 |
| 网络节点身份 | 代表本节点连接 peer、发布 gossip | `network_key` 文件被视为节点身份资产 |

## 6. 候选不变式

| 编号 | 候选不变式 | 为什么进入审计范围 |
| --- | --- | --- |
| I1 | 协议版本支持度只能由真实 holder 的 validator 密钥和有效状态转换改变；只有超过阈值权力时才升级 | Hello 路径直接更新协议版本，且聚合验证以对端提供的公钥列表为输入 |
| I2 | 每个区块只能提交到唯一的前驱和高度，证书、前证书、区块高度、proposer、sortition seed、状态根和执行结果必须相互绑定 | 同步缓存可能在完整验证前持有区块/证书，且提交路径使用证书高度 |
| I3 | 同一冲突投票、提案或交易不得在相同高度/轮次重复计数或被重复执行 | 共识/交易池/区块处理均可能收到重复或冲突输入 |
| I4 | 交易池非严格校验通过的交易，进入区块严格校验后结果应与正常执行一致 | `CheckAndExecute` 有 strict 参数，交易池和区块提交使用不同入口 |
| I5 | 任意区块执行保持余额、质押、奖励、fee、validator power 和总供应守恒，且不发生溢出/下溢/负值 | 多类交易载荷和 `execution/executor/` 的状态变化复杂 |
| I6 | 未验证的远端区块和证书不得覆盖已验证数据，不得阻塞或替换诚实同步结果 | 区块缓存区分 trust 等级但区块响应会替换现有条目 |
| I7 | 每条入站消息的解码、压缩、数组、公钥聚合和签名验证成本都有上界；资源耗尽不得阻止诚实消息 | 共识 Topic 限速为 0；签名检查预算和数组上限需逐路径核对 |
| I8 | 助记词、私钥、密码只存在于本地授权 wallet 路径；未启用钱包或未认证客户端不得导出或签名 | RPC/HTTP/JSON-RPC/GUI 的公私边界取决于配置和路由组合 |
| I9 | 节点重启、批写失败、裁剪和 `UpdateLastCertificate` 路径不会留下不一致的 chain head 或数据库状态 | 状态提交包含异步证书校验、LevelDB 批写和 panic 路径 |
| I10 | 所有签名消息使用正确的域分离、类型/高度/轮次绑定和规范化编码；解码失败或尾随数据不得改变消息语义 | BLS 基本模式、聚合签名、CBOR/RPC 编码和交易签名均跨越外部边界 |

## 7. 审计优先级建议

| 顺序 | 优先级 | 对象 | 首要问题 | 预期输出 |
| --- | --- | --- | --- | --- |
| 1 | P0 | Hello 公钥列表与协议版本更新 | 聚合签名是否缺少逐键持有证明；攻击者能否影响 validator 的协议版本；对 75% 权力门槛和出块版本的实际影响 | 可证伪的本地攻击/排除论证、调用链和影响边界 |
| 2 | P0 | 双共识管理器与升级门控 | 当前 V1/V2 选择、`IsDeprecated` 切换、`ProtocolVersion6` 未激活与区块版本验证是否一致 | 状态机与升级路径图、差异清单、可复现实验 |
| 3 | P1 | 同步缓存、区块证书和提交 | 未验证/不可信缓存能否影响提交、阻止同步或造成分叉/回滚 | 区块/证书信任矩阵、缓存覆盖实验、状态恢复检查 |
| 4 | P1 | 交易执行与状态守恒 | 各类交易在池检查、严格执行、区块执行之间的差异与算术边界 | 不变式测试、最小状态转换用例、失败回归 |
| 5 | P1 | 钱包与 RPC 权限 | wallet service、HTTP/JSON-RPC 代理、GUI 内部 gRPC 的认证和暴露边界 | 接口矩阵、配置组合测试、秘密输出路径清单 |
| 6 | P1 | P2P 解码与资源限制 | gossip/stream 方向、握手前置条件、共识 Topic 无限速、压缩/CBOR/聚合 CPU 成本 | 有界成本分析、最小输入集、DoS 复现 |
| 7 | P2 | Store、裁剪与重启 | 批写失败、裁剪高度、证书/公钥补回和重启一致性 | 故障注入记录、恢复路径和保留数据证明 |
| 8 | P2 | 配置与密钥文件 | 密码来源、文件权限、配置恢复、Testnet 默认全接口监听的运维风险 | 配置矩阵、文件权限审计、启动失败场景 |
| 9 | P2 | 密码学编码与域分离 | BLS 子群/无穷远点、聚合、地址派生、签名域和跨类型重放 | 测试向量、域分离核对表、排除记录 |

## 8. 审查入口约束

- 审计不修改 Pactus 源码或配置；动态测试在本地合成环境进行。
- 所有 PoC 使用本地合成密钥、隔离数据目录和合成链，不接触真实节点、真实私钥或第三方网络。
- 每个候选必须先给出代码事实、可达性和影响边界；未达成“正反对照/最小复现/误报排除”的项不列为成立漏洞。
- 本文列出的候选均为待验证假设；已确认发现以 `M3-FINAL-REPORT.md` 为准。
