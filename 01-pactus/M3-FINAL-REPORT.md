# Pactus 全节点安全审计报告

- 审计日期：2026-12-21
- 审计对象：`01-pactus`
- 基线：分支 `main`，提交 `04849a35496d8d852e47b73996dec8f05f899fcf`
- 工具链要求：`go.mod` 声明 Go `1.27.3`；节点版本字符串为 `1.18.0-beta`
- 验证方式：静态代码审查与调用链复核；2026-12-21 在 Go 1.27.5（`windows/amd64`）下执行 9 条 Go 测试，9 条通过，0 条失败，0 条超时。
- 执行记录：`poc-run.log`
- 验证限制：未连接公开网络，未查询实时链状态；未审计第三方依赖内部实现。

## 1. 文档信息与审计基线

### 1.1 审计对象

Pactus 是一个 Go 实现的完整节点，包含账户和 validator 状态、UTXO 类余额模型、libp2p 网络、gossip/stream 消息、BLS12-381 和 Ed25519/secp256k1 签名、LevelDB 状态存储、SQLite 钱包存储、gRPC/HTTP/JSON-RPC 接口以及 V1/V2 两套共识实现。当前生产路径使用 `consensus` V1；`consensusv2` 虽然被节点构造，但选择逻辑始终返回 V1。

基线材料：

| 文件 | 用途 |
| --- | --- |
| `M0-BASELINE.md` | 仓库结构、工具链、默认配置和信任边界 |
| `M0-SCOPE-THREATMODEL.md` | 模块划分、威胁模型、候选不变量 |
| `M3-REVIEW-POC.md` | 复核、分级、去重和动态验证结果 |
| `poc/` | 9 个 Go 测试文件与测试说明 |
| `poc-run.log` | 测试环境、命令、退出码和通过摘要 |

### 1.2 范围与方法

主要审计面：

1. 同步缓存、区块/证书/投票提交、下载会话与网络消息处理。
2. 交易池、执行器、sandbox、状态提交与费用/余额守恒。
3. gRPC、HTTP、JSON-RPC、guard、钱包服务和本地 GUI 内部 gRPC。
4. libp2p 消息大小、压缩解压、CBOR 解码、连接与会话资源限制。
5. 共识协议版本、验证/提交门控与 V1/V2 切换逻辑。

方法：

- 从外部可达入口（gossip、stream、gRPC、HTTP/JSON-RPC）沿调用链追踪到状态、缓存、共识和钱包存储。
- 对每个候选问题核对前置条件、边界校验、错误路径、清理路径和现有测试预期。
- 对排除项检查边界上限、认证处理、解码器约束和提交验证，避免把设计边界误记为漏洞。
- 采用定向读取与调用链审查，未统计全仓库 LOC。
- 使用相对路径和行号记录证据；对本地绝对路径、私钥、Token、真实 IP 做脱敏。
- 动态验证将 `poc/` 中的测试文件放入对应 Go 包，以 `-mod=readonly -count=1` 和单测超时逐条运行；未修改生产源码。

### 1.3 结论可信度与限制

- 7 条 High/Medium 发现均通过对应 Go 测试的动态验证；M2-05（Low）采用手动确认，仍为静态确认。测试结果没有推翻静态判断，有效发现数量和级别保持。
- 动态验证为单元/本地合成环境；未做长时间 CPU 饱和、网络吞吐、主网/测试网实时状态验证，M2-01 和 M2-04 的局部边界见第 7 节。
- 未查询主网/测试网当前区块版本、委员会支持率、节点配置和真实链状态；协议升级窗口相关影响需结合真实链参数评估。
- 未审计 libp2p、gRPC、LevelDB、SQLite、gnark-crypto 等第三方库内部实现，只检查 Pactus 的使用方式。
- 未对 `consensusv2` 的完整共识算法做正确性审计；本次审计只确认它当前不可达。
- 动态验证可确认本地合成测试的行为，不等同于真实多节点或长期负载验证。

## 2. 执行摘要

有效发现 8 条：High 5 条、Medium 2 条、Low 1 条。另有一条 Info 和一条上游已知问题，不计入有效发现。

| 级别 | 编号 | 主题 |
| --- | --- | --- |
| High | F-01 | `ProposalMessage` 未签名协议版本字段可改写委员会协议版本 |
| High | F-02 | Hello 聚合公钥缺少逐键持有证明，rogue-key 可影响协议版本 |
| High | F-03 | 区块版本升级阈值只在提议端检查，验证和提交端未强制 |
| High | M2-01 | 未绑定会话的 `BlocksResponse` 可覆盖同步缓存并占用后续高度 |
| Medium | M2-02 | 交易池失败校验后保留 sandbox 写入，形成幻影账户和 validator |
| High | M2-03 | 单条交易消息可重复装入大量交易，逐条验签造成远程 CPU 放大 |
| Medium | M2-04 | 共识签名预算超出后仍进入本地验签，共识 Topic 限速未限制 CPU |
| Low | M2-05 | 钱包 RPC 开启后缺少强制认证/回环护栏 |
| Info | INFO-01 | `consensusv2` 当前不可达，双管理器切换条件为静态常量 |
| 已知问题 | K-01 | subsidy 重复收款人在上游测试中被跳过登记 |

7 条 High/Medium 发现均已由对应 Go 测试动态验证通过，9 条测试全部通过；M2-05 的 Low 配置项采用手动确认，INFO-01 与 K-01 保持静态/上游记录。

整体风险判断：

- 协议版本输入的可信边界存在多个独立缺口。F-01/F-02 能影响本地区块版本提案选择和委员会协议版本统计；F-03 说明升级门控没有成为验证规则。三者都影响协议升级协调，尚不证明当前链已处于可被利用的升级窗口。
- 网络面存在多条远程可用性路径：M2-01 影响同步节点，M2-03 放大交易验签，M2-04 放大共识验签。现有消息大小、解压、CBOR、连接数和基础消息级限流不足以覆盖这些路径。
- 交易池缺少失败事务的状态回滚；影响集中在交易池可用性，区块构造使用独立 sandbox，未发现链上守恒破坏。
- RPC 没有发现认证绕过；M2-05 是钱包服务开启后的配置护栏问题。默认钱包服务关闭，私钥、助记词和签名接口仍受钱包密码保护。
- 建议把 F-01、F-02、F-03、M2-01、M2-03 列入对外扩大节点暴露前的阻断项；M2-02、M2-04 列入下一优先级；M2-05 作为配置加固项。

## 3. 审计范围与方法

### 3.1 代码面

- 同步和缓存：`sync/`、`sync/cache/`、`sync/firewall/`、`sync/bundle/`、`sync/bundle/message/`、`sync/handler_*.go`。
- 状态和执行：`state/`、`state/validation.go`、`types/tx/`、`types/block/`、`types/certificate/`、`types/proposal/`、`types/vote/`。
- 交易池：`txpool/`、`execution/`、`execution/executor/`、`sandbox/`。
- 共识：`consensus/`、`consensusv2/`、`consensus/manager/`、`consensus/voteset/`。
- 网络：`network/`、`network/gossip.go`、`network/stream.go`、`network/config.go`、`util/io.go`、`util/slice.go`、`util/encoding/cbor.go`。
- 接口：`www/grpc/`、`www/http/`、`www/jsonrpc/`、`www/html/`、`www/guard/`、`wallet/`、`config/`。
- 节点和入口：`node/`、`cmd/` 中相关启动路径。

### 3.2 信任边界

1. **外部 peer -> gossip/stream**：攻击者可以控制消息结构、高度、签名、公钥列表和发送频率；防火墙和消息 BasicCheck 是第一批边界。
2. **消息处理器 -> state/cache/consensus**：处理器应在改变状态前确认消息确实被接受；区块/证书/投票应通过密码学和状态校验。
3. **交易提交者 -> txpool -> 区块构造**：交易池的 sandbox 是临时视图；区块构造需要独立验证，不应受交易池残留状态影响。
4. **外部 RPC 客户端 -> gRPC 认证 -> Wallet**：gRPC BasicAuth 是可选的；钱包密码是另一层保护；HTTP/JSON-RPC 经 gRPC 后端访问。
5. **本地进程 -> GUI 内部 gRPC**：loopback 不是进程隔离；同机进程能连接随机端口。
6. **钱包加密存储**：Vault/Encrypter 负责钱包密码、Argon2 和密钥加密；密码错误不应直接暴露私钥或助记词。

### 3.3 已核对的默认边界

- gossip 消息上限 1 MiB；stream 消息上限 8 MiB。
- CBOR 解析禁止未定长、tag、重复 map key；数组/map 上限 65536；尾随字节会被检查。
- 解压输出受消息大小上限约束。
- 连接管理器低/高水位 64/80，最大连接配置 64。
- 同步会话上限 8，每次会话区块上限 720，单消息区块上限 60。
- 防火墙 block/transaction/consensus Topic 默认速率分别为 1/5/0；共识伪造签名预算为每 peer 每秒 100 条。
- Mainnet gRPC 默认 loopback；Testnet gRPC/HTTP/JSON-RPC 默认监听所有接口，gRPC BasicAuth 默认为空，Wallet 服务默认关闭。
- 钱包创建要求非空密码；私钥/助记词/签名接口要求钱包密码。

## 4. 威胁模型

### 4.1 受保护资产

- 共识协议的区块版本、validator 协议版本统计、提案和证书。
- 同步缓存、区块高度、下载会话和节点继续跟随链的能力。
- 交易池内容和区块构造时的状态完整性。
- 钱包私钥、助记词、密码、签名结果和本地钱包文件。
- 节点 CPU、内存、连接、磁盘和消息处理线程。

### 4.2 假设与攻击者能力

- 攻击者可以与目标节点建立 libp2p 连接并发送自定义 gossip/stream 消息；不要求持有任何 validator 密钥。
- 攻击者可以作为交易提交者持有少量链上余额和自己的签名密钥。
- 攻击者可以在委员会中拥有一个成员身份，或在某一轮控制 proposer 的选择结果（F-03）。
- 攻击者可以是同机普通进程（M2-05 的 GUI loopback 场景）。
- 共识安全性仍按常规 BFT 假设考虑，但协议升级门控和本地状态写入不应依赖远程消息未被验证。
- 默认配置作为基线；Testnet 默认监听所有接口被纳入分析，钱包服务显式开启被视为配置变化。

### 4.3 不在本次验证范围

- 主网/测试网实时链参数、当前 `BlockVersion`、当前委员会支持率和节点实际暴露面。
- 第三方库实现缺陷、操作系统权限模型、物理访问、内存取证和供应链。
- 经济攻击、质押市场规模、验证者激励和协议治理的政治过程。
- 真实节点上的长时间负载测试和真实网络上的 DoS 验证。

## 5. 发现总览

| 编号 | 级别 | 影响模块 | 关键触发 | 验证状态 |
| --- | --- | --- | --- | --- |
| F-01 | High | sync/firewall/state/committee | 未来高度 `ProposalMessage` + 任意外层版本 | 动态验证通过 |
| F-02 | High | sync/crypto/bls/state/committee | rogue-key Hello 聚合签名 | 动态验证通过 |
| F-03 | High | state/validation/consensus | 支持率不足时的更高版本区块 | 动态验证通过 |
| M2-01 | High | sync/cache/firewall/network | 无会话 `BlocksResponse` 三步注入 | 动态验证通过 |
| M2-02 | Medium | txpool/execution/sandbox | Check 失败或 checkFee 失败 | 动态验证通过 |
| M2-03 | High | sync/network/types/tx | 单条交易消息重复装入有效交易 | 动态验证通过 |
| M2-04 | Medium | sync/firewall/consensus/network | 超出签名预算的当前高度投票 | 动态验证通过 |
| M2-05 | Low | config/www.grpc/wallet/node | Testnet 开启钱包且 BasicAuth 为空 | 手动确认 |
| INFO-01 | Info | node/sync/consensus | V2 选择条件始终不成立 | 静态确认 |
| K-01 | 已知问题 | state | 奖励地址与 foundation/delegation owner 重合 | 上游已登记 |

去重与关联说明：

- F-01 和 F-02 的最终影响同为本地协议版本状态被改写，但 F-01 是未签名外层字段，F-02 是聚合公钥缺少逐键持有证明。攻击原语、入口和修复点不同，分别计数。
- F-03 是验证/提交端未强制升级门控，不依赖 F-01 或 F-02，单独计数。
- M2-04 只针对当前高度投票的预算耗尽后本地验签路径；它不依赖 F-01 的未来高度提案字段。两者共用 firewall/Topic 限速模块，已记录关联，不重复计入 F-01。
- M2-03 是单条交易消息内的重复交易副本，M2-04 是共识消息超出 peer 预算后的本地处理；分别修复，分别计数。
- M2-05 是钱包 RPC 配置护栏，和密码学协议版本路径独立。

## 6. 发现详情

### 6.1 F-01：ProposalMessage 的未签名协议版本字段可改写委员会协议版本

- **级别**：High
- **模块**：`sync`、`sync/firewall`、`state`、`store`、`committee`
- **位置**：
  - `sync/bundle/message/proposal.go:10-34`
  - `types/proposal/proposal.go:15-23`、`types/proposal/proposal.go:75-77`、`types/proposal/proposal.go:116-121`
  - `sync/handler_proposal.go:19-28`
  - `sync/firewall/consensus_check.go:56-105`
  - `sync/firewall/firewall.go:264-282`、`sync/firewall/firewall.go:305-327`
  - `state/state.go:893-901`
  - `store/validator.go:126-131`、`committee/committee.go:141-149`
- **触发条件**：
  1. 目标节点正在运行，攻击者能发布 gossip 消息。
  2. `ProposalMessage.ProtocolVersion` 设置为任意版本，提案区块的 `ProposerAddress` 设置为目标 validator 地址。
  3. 提案高度不等于当前共识高度，从而走未来高度分支。
  4. 不要求目标 validator 私钥、提案签名或提案区块能完整执行。
- **攻击路径**：
  1. `Proposal` 的签名字段覆盖 `block hash + height + round`；`ProtocolVersion` 仅在 `ProposalMessage` 外层，不在签名范围。
  2. `ProposalMessage.BasicCheck()` 只检查 Proposal 和 Block 非 nil，把提案检查留给共识阶段，未强制对提案签名做当前高度验证。
  3. `AllowConsensusRequest()` 对非当前高度提案返回 `signatureNotChecked`，继续 `Propagate`。
  4. `handler_proposal.go` 调用 `SetProposal` 后直接调用 `UpdateValidatorProtocolVersion`，没有检查 `SetProposal` 的接受结果。
  5. 目标地址若存在，state 更新 store 中的 validator 协议版本并同步到 committee 内存对象；成员集合、权重和账本不变。
- **影响**：
  - 未持有 validator 私钥的 peer 可改写节点本地委员会协议版本统计，进而可能触发 `proposeBlockVersion()` 的升级判断。
  - 与 F-03 叠加时，可能让真实 proposer 提前构造更高版本区块并被验证方接受。
  - 当前协议版本只存在内存，重启重置；主网/测试网是否处于升级窗口未查询。
- **证据补强**：
  - `Proposal.SignBytes()` 只拼 block hash、height、round，见 `types/proposal/proposal.go:75-77` 和 `types/proposal/proposal.go:116-121`。
  - 未来高度分支位于 `sync/firewall/consensus_check.go:85-101`，放行逻辑位于 `sync/firewall/firewall.go:305-327`。
  - `handler_proposal.go:23-28` 的无条件更新是直接状态副作用。
- **修复**：
  1. 删除从外层字段写协议版本的路径，或把协议版本纳入 `Proposal.SignBytes()` 并绑定高度、轮次和 proposer。
  2. 仅在提案签名、高度、轮次、proposer 身份和区块基础检查全部通过后写入状态。
  3. 校验协议版本范围；对同一 validator 的版本更新增加来源和单调性约束。
  4. 让 `SetProposal` 返回接受结果，处理器在失败时丢弃副作用。
- **验证**：动态验证通过。`poc/F-01_handler_proposal_test.go`（1.61s）和 `poc/F-01_firewall_future_proposal_test.go`（0.03s）均通过，见 `poc-run.log`。

### 6.2 F-02：Hello 聚合公钥缺少逐键持有证明，rogue-key 可影响协议版本

- **级别**：High
- **模块**：`sync`、`sync/bundle/message`、`crypto/bls`、`state`、`committee`
- **位置**：
  - `sync/bundle/message/hello.go:50-87`
  - `sync/handler_hello.go:176-192`
  - `crypto/bls/bls.go:8-22`、`crypto/bls/bls.go:29-92`
  - `crypto/bls/public_key.go:121-152`、`crypto/bls/public_key.go:205-226`
  - `state/state.go:893-901`
- **触发条件**：
  1. 攻击者完成连接并发送合法 PeerID、创世哈希、时间和 Agent 字段的 Hello。
  2. `PublicKeys` 包含目标 validator 公钥。
  3. 攻击者选择已知标量 `x`，计算 `P' = x·G2 - P_victim`，将 `P_victim` 和 `P'` 一起放入列表。
  4. 用标量 `x` 签署 `Hello.SignBytes()`。
- **攻击路径**：
  1. BLS 套件是基础模式，签名聚合由 `PublicKeyAggregate` 直接对公钥求和，没有逐键 proof-of-possession。
  2. `HelloMessage.BasicCheck()` 只进行一次聚合公钥验证；构造出的聚合公钥等于 `x·G2`，因此签名通过。
  3. `helloHandler.updatePeer()` 遍历 `PublicKeys`，对每个公钥的 validator 地址调用 `state.UpdateValidatorProtocolVersion`。
  4. 单个 Hello 最多 32 个公钥，多个 PeerID/连接可以覆盖整个委员会。
- **影响**：
  - 未持有目标 validator 私钥的 peer 可让节点记录任意一组 validator 支持某协议版本。
  - 影响为本地内存中的 `ProtocolVersion`；账本、权重和委员会成员保持不变。
  - 与 F-01 影响部分重合，但 F-02 依赖聚合密码学设计，F-01 修复后仍独立存在。
- **修复**：
  1. 使用带 proof-of-possession 的 BLS 聚合验证，或对每个公钥分别验证域分离的签名。
  2. 不直接把对端公钥列表映射为本地协议版本；先验证身份和持有证明。
  3. 对公钥去重、限制列表长度并绑定来源连接。
- **验证**：动态验证通过。`poc/F-02_hello_rogue_key_test.go`（1.61s）通过，见 `poc-run.log`。

### 6.3 F-03：区块版本升级阈值只在提议端检查，验证和提交端未强制

- **级别**：High
- **模块**：`state`、`state/validation`、`consensus`、`types/protocol`
- **位置**：
  - `state/state.go:474-484`：`proposeBlockVersion`
  - `state/state.go:486-502`：`ValidateBlock`
  - `state/validation.go:13-19`：区块版本上下界检查
  - `state/state.go:590-608`：提交区块与更新 `params.BlockVersion`
  - `state/state_test.go:864-907`
  - `state/anchor_activation_test.go:199-205`
- **触发条件**：
  1. 当前 `params.BlockVersion` 低于 `ProtocolVersionLatest`。
  2. 攻击者是委员会成员并且被选为 proposer，或能影响 proposer 构造区块。
  3. 区块头版本设置为更高版本，并完成提案、投票和证书。
- **攻击路径**：
  1. 诚实 proposer 通过 `proposeBlockVersion()` 检查委员会支持率是否超过 75%。
  2. `ValidateBlock()` 和 `CommitBlock()` 的版本检查只要求 `Header.Version` 在当前版本和 `ProtocolVersionLatest` 之间。
  3. `commitBlock()` 在版本升高时直接更新 `params.BlockVersion`。
  4. 代码测试显式接受当前版本 4 下的版本 5 区块；说明阈值没有成为验证/提交规则。
- **影响**：
  - 恶意 proposer 可在支持率不足时直接切换区块版本；若部分节点尚未理解目标版本，可能出现解析差异和链分叉。
  - 当前 `ProtocolVersionLatest=5`，版本 6 未启用；未来提高最新版本后，同一缺口会影响新规则激活。
  - 当前链是否处于升级窗口未查询。
- **修复**：
  1. 在 `validateBlock()` 中强制可验证的升级规则，或采用确定性的激活高度/版本号。
  2. 若支持率必须由验证方检查，把委员会签名或升级证明加入区块头/伴随证书并校验。
  3. 更新测试，从“提前验证未来版本”改为“未激活丢弃”或有证明放行。
  4. 若维护者确认 PIP-51 只约束诚实 proposer，应在协议说明和威胁模型中写明 Byzantine proposer 假设，并重新评估风险。
- **验证**：动态验证通过。`poc/F-03_block_version_gate_test.go`（0.13s）通过，日志出现版本从 4 更新为 5；PIP-51 协议意图仍需维护者确认。

### 6.4 M2-01：未绑定请求的 BlocksResponse 可覆盖同步缓存并占用后续高度

- **级别**：High
- **模块**：`sync`、`sync/cache`、`sync/firewall`、`network`
- **位置**：
  - `sync/handler_blocks_response.go:20-49`
  - `sync/bundle/message/blocks_response.go:33-41`
  - `types/block/block.go:59-70`
  - `sync/cache/cache.go:96-106`、`sync/cache/cache.go:136-140`
  - `sync/handler_block_announce.go:25-34`
  - `sync/sync.go:480-487`、`sync/sync.go:530-541`、`sync/sync.go:589-625`
  - `sync/firewall/firewall.go:139-157`
- **触发条件**：
  1. 攻击者与目标节点建立连接并能发送 stream。
  2. 目标节点当前高度为 H-1；攻击者构造可在结构上解码的 H+1 和 H 区块，证书和签名不合法。
  3. 按 H+1、H、H 顺序发送三次无会话 `BlocksResponse`，`LastCertificate` 为空。
- **攻击路径**：
  1. 第一条 H+1 区块被 `cache.AddBlock` 标记为 `trustVerified`，其 `PrevCertificate` 作为高度 H 的假证书写入缓存；此时 H 无区块，`tryCommitBlocks` 退出。
  2. 第二条 H 区块写入后，`tryCommitBlocks` 使用高度 H 的假证书调用 `CommitBlock`，失败后通过 `RemoveBlock(H)` 清掉 H 区块和 H 证书。
  3. 第三条 H 区块再次写入，此时 H 有区块无证书、H+1 仍是伪区块。
  4. 合法 H 和 H+1 公告到达时，`handler_block_announce.go:28-33` 看到已有非 `trustAnnounced` 缓存，直接返回。
  5. 下载逻辑看到已缓存高度后跳过 H/H+1，正常下载不会补齐缺失证书。
- **影响**：
  - 非当前委员会节点、观察节点或依赖同步的节点会停在 H-1，合法公告与常规下载都被缓存占位阻断。
  - 活跃委员会成员仍可能通过本地共识提交高度，因此影响集中在同步节点和当前非委员会 validator 节点。
  - 账本余额、状态根和委员会保持不变；`CommitBlock` 的证书、状态和交易验证没有被绕过。
- **修复**：
  1. 校验 `SessionID`、发送方 PeerID、请求高度和响应范围；丢弃无会话或旧会话响应。
  2. 响应区块在缓存前执行 `Block.BasicCheck`；给请求响应区块单独的未验证信任级别。
  3. 允许可验证公告替换未验证缓存；缓存区块缺证书时重新请求，不使用 `HasBlockInCache` 直接跳过。
- **验证**：动态验证通过。`poc/M2-01_blocks_response_cache_poison_test.go`（1.67s）通过；测试用包装状态模拟 `CommitBlock` 失败，真实状态判定证书无效的过程仍由静态调用链支撑。

### 6.5 M2-02：交易池在失败校验后保留 sandbox 写入，形成幻影账户和 validator

- **级别**：Medium
- **模块**：`txpool`、`execution`、`sandbox`、`state`
- **位置**：
  - `txpool/txpool.go:143-183`、`txpool/txpool.go:232-279`
  - `execution/execution.go:21-50`
  - `execution/executor/transfer.go:18-42`
  - `execution/executor/withdraw.go:19-37`
  - `execution/executor/batch_transfer.go:25-54`
  - `execution/executor/bond.go:19-42`
  - `sandbox/sandbox.go:127-147`、`sandbox/sandbox.go:219-236`
  - `txpool/txpool.go:119-140`、`state/state.go:431-448`、`state/state.go:628`
- **触发条件**：
  1. 攻击者使用已有账户提交结构有效、签名有效的交易，目标是新账户或新 validator。
  2. `MakeExecutor` 创建对象后，`Check` 失败（余额不足、stake 低于下限等）。
  3. 或交易通过 `checkTx`，但 `checkFee` 判定低手续费。
- **攻击路径**：
  1. `CheckAndExecute` 先 `MakeExecutor`，转账/提现/批量转账/bond 在 `Check` 前创建账户或 validator。
  2. `Check` 失败时返回错误，交易池没有回滚；低手续费时 `CheckAndExecute` 已经执行并提交 `CommitTransaction`，随后 `checkFee` 才失败。
  3. 后续交易使用同一个 `p.sbx`。失败 bond 留下的 validator 让正常首笔 bond 得到 `ErrPublicKeyAlreadySet`。
  4. 幻影 validator 可以发起非严格模式的免费 `unbond`，填充交易池子池。
- **影响**：
  - 交易池误接受/误丢弃、余额和对象状态污染；可短期阻断新的 validator 首次 bond。
  - 低手续费交易在失败前已经执行，`AppendTxAndBroadcast` 还会广播。
  - 失败交易创建的账户/validator 在下一块提交前滞留，可放大量级内的内存占用。
  - 区块构造使用新 sandbox 并重新严格检查，未发现链上守恒破坏。
- **修复**：
  1. 将手续费检查移到 `CheckAndExecute` 前。
  2. 把账户/validator 创建推迟到通过的 `Check` 之后。
  3. 给交易池 admission 使用可丢弃的状态层或回滚日志。
- **验证**：动态验证通过。`poc/M2-02_txpool_sandbox_rollback_test.go`（0.03s）通过，确认失败 bond 留下 validator 并在 sandbox 重置后恢复。

### 6.6 M2-03：单条交易消息可重复装入大量交易，逐条验签造成远程 CPU 放大

- **级别**：High
- **模块**：`sync`、`network`、`types/tx`、`types/block`
- **位置**：
  - `sync/bundle/message/transactions.go:22-35`
  - `types/tx/tx.go:142-155`、`types/tx/tx.go:207-245`
  - `sync/sync.go:328-339`、`sync/bundle/bundle.go:94-149`
  - `network/gossip.go:228-243`、`network/gossip.go:282-289`
  - `sync/firewall/firewall.go:297-303`
  - `sync/bundle/message/block_announce.go:28-58`、`types/block/block.go:95-147`
  - `network/config.go:41-63`、`util/encoding/cbor.go:17-22`
- **触发条件**：
  1. 攻击者能向 transaction Topic 发布消息。
  2. 一个消息内包含同一笔合法签名交易的多个副本；每个副本应是独立解码对象。
  3. 消息总大小不超过 1 MiB；数组元素上限 65536。
- **攻击路径**：
  1. `TransactionsMessage.BasicCheck()` 没有交易数量上限、ID 去重或副本合并。
  2. 每个数组元素分别调用 `tx.BasicCheck()`，每个独立对象的 `basicChecked` 初始为 false，逐条执行签名验证。
  3. `transaction_topic` 默认限速 5 条消息；超出后返回 `DropButConsume`，`network/gossip.go` 仍交给本地处理。
  4. `BlockAnnounce` 路径也有最多 1000 笔交易、仅禁止重复 subsidy 的限制，普通交易副本同样逐条验签。
- **影响**：
  - 单条 1 MiB 消息可触发数百至数千次签名验证，攻击者可重复发送抬高 CPU。
  - 消息级限流未限制消息内部交易总数。
  - 账本状态保持不变；属于远程可用性风险。
- **修复**：
  1. 设置消息内交易数量上限；按 ID 去重后再验签。
  2. 对重复 ID 只验证一次，丢弃数组内重复条目。
  3. 超预算垃圾消息在解码前丢弃，或按交易条目而不是按消息计费。
  4. 区块 BasicCheck 增加普通交易 ID 唯一性检查。
- **验证**：动态验证通过。`poc/M2-03_duplicate_transactions_test.go`（3.27s）通过，1000 个独立交易副本全部通过 `BasicCheck`；未做单副本基准和长期网络吞吐测试。

### 6.7 M2-04：共识签名预算超出后仍进入本地验签，共识 Topic 限速未限制 CPU

- **级别**：Medium
- **模块**：`sync`、`sync/firewall`、`consensus`、`network`
- **位置**：
  - `sync/firewall/firewall.go:305-327`
  - `sync/firewall/consensus_check.go:56-105`
  - `network/gossip.go:228-243`
  - `sync/handler_vote.go:19-24`
  - `consensus/manager/manager.go:218-235`
  - `consensus/consensus.go:286-333`
  - `consensus/log/messages.go:21-36`
  - `consensus/voteset/voteset.go:33-46`
  - `config/example_config.toml:116-128`
- **触发条件**：
  1. 目标节点运行当前委员会中的 validator，consensus 活跃。
  2. 攻击者向 consensus Topic 发送当前高度 `VoteMessage`，signer 设置为委员会地址，签名有效格式但不匹配该 signer。
  3. 单 peer 超过每秒 100 条预算。
- **攻击路径**：
  1. 预算内的伪造消息在防火墙验签并返回 `Drop`，预算计数递增。
  2. 预算超出后 `AllowConsensusRequest` 返回 `DropButConsume`。
  3. `network/gossip.go:234-240` 对 `DropButConsume` 调用 `onReceiveMessage`，消息进入同步层。
  4. `handler_vote` 调用当前共识管理器；`manager.AddVote` 分发到所有活跃实例；`voteset.verifyVote` 对每个实例执行签名验证。
  5. `consensus_topic` 默认 0；限速设为非零时，超出限速仍走本地处理分支。
- **影响**：
  - 远程 peer 可让 validator 节点持续验证伪造投票；多 validator key 节点按活跃实例数放大。
  - 影响 CPU、同步/共识处理延迟和消息队列；投票集和账本状态不变。
  - 这是当前高度投票路径，与 F-01 的未来高度提案字段无直接依赖。
- **修复**：
  1. 超出 peer/全局预算的共识消息在进入本地处理前丢弃。
  2. 对相同 signer/height/type/round/hash 的重复投票在验签前去重。
  3. 为共识别 Topic 增加按消息的本地处理限速。
- **验证**：动态验证通过。`poc/M2-04_consensus_budget_test.go`（0.38s）和 `poc/M2-04_drop_but_consume_test.go`（0.05s）通过；consensus 多活跃实例的 `verifyVote` 计数未做基准测量。

### 6.8 M2-05：钱包 RPC 开启后缺少强制认证/回环护栏

- **级别**：Low
- **模块**：`config`、`www/grpc`、`www/http`、`www/jsonrpc`、`wallet`、`node`
- **位置**：
  - `config/config.go:200-229`、`config/config.go:337-379`
  - `www/grpc/config.go:10-37`、`www/grpc/server.go:79-112`
  - `www/http/server.go:69-100`、`www/jsonrpc/server.go:48-115`
  - `node/node.go:250-274`
  - `www/grpc/wallet.go:70-126`、`www/grpc/wallet.go:252-286`、`www/grpc/wallet.go:382-405`
  - `wallet/addresses.go:268-281`
  - `www/grpc/middleware.go:20-36`
  - `www/grpc/basicauth/basicauth.go:39-41`
- **触发条件**：
  1. Testnet 保持默认监听所有接口，`grpc.basic_auth` 为空；或反向代理暴露 gRPC。
  2. 操作者设置 `grpc.enable_wallet=true`。
  3. 或本地进程访问 GUI 的 loopback 随机端口。
- **攻击路径**：
  1. Testnet 默认 gRPC、HTTP、JSON-RPC 监听所有接口；`BasicAuth` 默认为空；钱包默认关闭。
  2. 开启钱包后注册 Wallet 服务；未配置 BasicAuth 时不安装认证拦截器。
  3. 未认证调用者可调用 `ListWallets`、`GetWalletInfo`、`GetAddressInfo`、`ListAddresses`、`ListTransactions`、`SetAddressLabel`、`SetDefaultFee`、`CreateWallet`、`RestoreWallet`、`MigrateWallet` 和部分 `GetNewAddress`。
  4. `GetMnemonic`、`GetPrivateKey`、`SignMessage`、`SignRawTransaction`、`UpdatePassword` 需要钱包密码或当前密码。
  5. GUI 的 `StartGUIGRPC` 强制启用钱包且无 BasicAuth，监听 loopback 随机端口。
- **影响**：
  - 在钱包开启且外层认证为空的配置下，钱包管理面可被未认证调用者读写；默认钱包服务关闭，默认配置没有直接私钥泄漏。
  - 可创建钱包文件、修改默认手续费、读取钱包路径和地址信息；同机进程可访问 GUI 端口。
  - 私钥、助记词和签名仍受钱包密码保护；未发现钱包密码绕过。
  - gRPC 没有 TLS；BasicAuth 直接暴露在不可信网络时凭据没有传输加密。HTTP CORS 默认关闭，JSON-RPC origins 默认为空，pprof 默认关闭。
- **修复**：
  1. `EnableWallet` 时强制配置 BasicAuth 和 loopback 或专用监听器。
  2. 为钱包服务拆分只读、管理和签名权限；创建钱包、修改手续费、迁移操作增加限速。
  3. GUI 使用随机会话凭据或进程内 socket。
  4. gRPC 使用 TLS 或要求本地 TLS 终止代理；为认证失败和钱包方法增加限速。
- **验证**：手动确认。该 Low 配置项没有专属 Go 测试；静态证据与最小手动确认步骤见 `M3-REVIEW-POC.md`。

## 7. PoC 与验证状态

### 7.1 执行环境

- Go 环境：`go version go1.27.5 windows/amd64`。
- 执行方式：将 `poc/` 中测试文件放入对应 Go 包，以 `-mod=readonly`、`-count=1` 和单测超时逐条运行。
- 9 条测试全部通过，0 条失败，0 条超时；命令、退出码和通过摘要见 `poc-run.log`。

### 7.2 测试与结果

| 发现 | 所在包 | 测试文件 | 预期观察 | 状态 |
| --- | --- | --- | --- | --- |
| F-01 | `sync` | `poc/F-01_handler_proposal_test.go` | 未来高度提案仍触发协议版本更新 | 通过（1.61s） |
| F-01 | `sync/firewall` | `poc/F-01_firewall_future_proposal_test.go` | 未来高度提案得到 `Propagate` | 通过（0.03s） |
| F-02 | `sync` | `poc/F-02_hello_rogue_key_test.go` | rogue-key Hello 通过 BasicCheck 并触发目标地址更新 | 通过（1.61s） |
| F-03 | `state` | `poc/F-03_block_version_gate_test.go` | 低支持率下新区块版本通过验证和提交 | 通过（0.13s） |
| M2-01 | `sync` | `poc/M2-01_blocks_response_cache_poison_test.go` | 三步响应后 H/H+1 被缓存占位 | 通过（1.67s） |
| M2-02 | `txpool` | `poc/M2-02_txpool_sandbox_rollback_test.go` | 失败 bond 阻断正常首笔 bond | 通过（0.03s） |
| M2-03 | `sync/bundle/message` | `poc/M2-03_duplicate_transactions_test.go` | 1000 个副本全部通过 BasicCheck | 通过（3.27s） |
| M2-04 | `sync/firewall` | `poc/M2-04_consensus_budget_test.go` | 预算耗尽后返回 `DropButConsume` | 通过（0.38s） |
| M2-04 | `network` | `poc/M2-04_drop_but_consume_test.go` | `DropButConsume` 下消息仍进入本地队列 | 通过（0.05s） |

### 7.3 剩余动态事项与覆盖边界

1. F-01/F-02：单元测试已确认处理链；真实多节点、真实委员会成员和 peer 状态迁移尚未验证。
2. F-03：本地合成委员会已确认版本 4 到 5 的接受和提交；PIP-51 的协议意图仍需维护者确认。
3. M2-01：缓存投毒和合法公告忽略已通过；测试用包装状态模拟 `CommitBlock` 失败，真实 state 判定证书无效的过程由静态调用链支撑。
4. M2-02：真实 sandbox 的失败 bond、后续 bond 阻断和重置后恢复已通过；长期内存放大未测。
5. M2-03/M2-04：单消息 1000 副本和防火墙/network 路径已通过；长期 CPU、内存、队列长度、consensus 多实例 `verifyVote` 数量和网络吞吐未做基准。
6. M2-05：采用手动确认，步骤见 `M3-REVIEW-POC.md` 第 5.2 节。

## 8. 排除项与已知问题

### 8.1 F-01～F-03、INFO-01 相关排除项

| 编号 | 排除理由 |
| --- | --- |
| E-01 | Hello BasicCheck 过滤空公钥列表、nil 条目和超过 32 个公钥。 |
| E-02 | `PublicKeyAggregate` 逐点调用 `PointG2`，排除非子群点和无穷远点。 |
| E-03 | 签名缺失或聚合失败返回错误；Bundle 检查在处理器前，失败后没有调用 `updatePeer`。 |
| E-04 | `UpdateValidatorProtocolVersion` 只查找已有地址，不新增成员，stake/power 保持不变。 |
| E-05 | `ProtocolVersion` 是内存字段，不在区块或 validator 序列化数据中，也不进入状态根。 |
| E-06 | Hello 签名包含 PeerID，处理器校验 `msg.PeerID == pid`。 |
| E-07 | 重复公钥只重复更新同一地址的同一字段，不增加成员或权重；保留为去重加固项。 |
| E-08 | V2 未被选择，未收到消息，未推进高度，当前没有双状态机或双签路径。 |
| E-09 | 当前高度伪造提案由防火墙验证签名并返回 `Drop`。 |

### 8.2 M2-01～M2-05 相关排除项

| 编号 | 排除理由 |
| --- | --- |
| E2-01 | 消息大小上限和 stream 限长读取；超限数据不进入解码。 |
| E2-02 | 解压上限由 `maxSize+1` 约束，超限返回错误。 |
| E2-03 | strict CBOR 禁止未定长、tag、重复 map key；数组/map 上限 65536；尾随字节检查。 |
| E2-04 | `BlocksRequest` 有高度上界、每 session 区块上限和 peer 级请求限速。 |
| E2-05 | `CommitBlock` 仍校验证书、前驱哈希、状态根、交易执行和区块规则；M2-01 只影响缓存。 |
| E2-06 | 当前高度伪造投票/提案会在防火墙验签；M2-04 是预算耗尽后本地验证的资源问题。 |
| E2-07 | gRPC 方法均为 unary，BasicAuth 拦截器覆盖；HTTP/JSON-RPC 经同一 gRPC 后端。 |
| E2-08 | Wallet 启动检查加密钱包；助记词、私钥、签名方法要求钱包密码。 |
| E2-09 | HTTP CORS 默认关闭，JSON-RPC origins 为空，HTML/pprof 默认关闭。 |
| E2-10 | 重复公钥/公告不会改变委员会成员和权重；Hello 重复因素已在 F-02 覆盖。 |

### 8.3 Info 与上游已知问题

- **INFO-01**：`consensusv2` 当前不可达。V1 和 V2 的 `IsDeprecated()` 都返回 `false`（`consensus/consensus.go:562-564`、`consensusv2/consensus.go:551-553`），`node/node.go:133-153` 始终选择 V1，`sync/sync.go:672-680` 选择逻辑相同，V2 实例未进入正常状态机。当前不构成双签或双状态机问题；保留为架构清理/迁移建议。
- **K-01**：`state/known_issues_test.go:15-24` 标记 subsidy 重复收款人问题。奖励地址与 foundation 地址重合、或 delegation owner 与奖励地址重合时，subsidy batch transfer 可能包含重复收款人，`BatchTransferPayload.BasicCheck()` 会判定无效，导致 proposer 构造的区块被验证方丢弃。该问题已有上游 `t.Skip` 记录，修复涉及协议版本，不计入有效发现。

## 9. 修复优先级

### P0：对外暴露前阻断

| 编号 | 修复方向 | 验收点 |
| --- | --- | --- |
| F-01 | 删除未签名外层协议版本写入；或将版本纳入签名并校验提案签名后写状态 | 未来/当前高度伪造提案不触发状态更新 |
| F-02 | 引入 proof-of-possession 或逐键签名验证；补公钥去重 | rogue-key Hello 在 BasicCheck 或身份验证后失败 |
| F-03 | 验证/提交端强制升级规则或确定性激活规则 | 支持率不足时高版本区块被丢弃；升级证明可验证 |
| M2-01 | BlocksResponse 会话绑定、区块 BasicCheck、缓存信任分级 | 无会话响应不接受；合法公告可替换未验证缓存 |
| M2-03 | 交易消息数量上限与 ID 去重；按条目计费 | 单消息重复交易被快速丢弃，验签次数有上限 |

### P1：下一迭代修复

| 编号 | 修复方向 | 验收点 |
| --- | --- | --- |
| M2-02 | 交易池 admission 回滚或延迟对象创建；费用检查前置 | 失败/低费交易不留下 sandbox 副作用 |
| M2-04 | 超预算消息本地丢弃、投票去重、按 peer/全局本地限速 | 预算耗尽后不再进入 consensus 验签，或成本受控 |

### P2：加固与清理

| 编号 | 修复方向 | 验收点 |
| --- | --- | --- |
| M2-05 | 钱包服务认证/回环强制护栏、方法级权限、TLS/限速 | 默认及 Testnet 配置下未认证钱包管理面不可达 |
| INFO-01 | 清理 V2 构造路径或使用显式开关 | 不构造不可达状态机；切换点统一 |
| K-01 | 按协议版本处理 subsidy 重复收款人 | 对应跳过测试可移除，proposer 与验证方一致 |

## 10. 附录

### 10.1 严重级别定义

- **Critical**：可直接造成资产损失、共识状态不可逆破坏或远程接管；本次审计未定级为 Critical。
- **High**：可绕过关键安全边界，或形成稳定远程可用性/共识协调风险。
- **Medium**：需要特定角色或配置，影响局部可用性/完整性的问题。
- **Low**：配置依赖或边界加固问题，直接安全影响有限。
- **Info**：当前不可达、设计观察或清理建议，不计入有效发现。

### 10.2 复核与验证文件

- `M0-BASELINE.md`
- `M0-SCOPE-THREATMODEL.md`
- `M3-REVIEW-POC.md`
- `poc/README.md`
- `poc-run.log`
- `poc/` 下各测试文件

### 10.3 动态验证说明

本次审计在 Go 1.27.5 下执行 9 条测试，9 条通过，0 条失败，0 条超时。`动态验证通过` 指对应本地合成测试已通过；它不等同于真实多节点、长时间负载或主网/测试网验证。M2-05 的 Low 配置项采用手动确认，INFO-01 与 K-01 保持静态/上游记录；剩余覆盖边界见第 7.3 节。

### 10.4 脱敏声明

- 报告与测试文件不包含私钥、API Key、Token、真实 IP 或本地绝对路径。
- 测试记录只使用相对路径和测试摘要；可能出现的临时路径、地址和请求头凭据均以 `<REDACTED>` 表示。
