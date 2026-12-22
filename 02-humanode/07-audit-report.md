# Humanode 安全审计报告

## 1. 项目概述

Humanode 以生物特征活体认证作为 Sybil 抵抗基础，节点基于 Substrate，运行时集成 Frontier EVM、原生与 EVM 资产兑换、验证人 session 集合、Bioauth 准入与 Robonode 生物认证服务。审计对象包括节点程序、运行时 pallet 与 precompile、Robonode 服务、RPC 暴露面、链规范、构建发布配置、辅助脚本与运维密钥工具。

本报告覆盖认证准入、验证人身份、运行时特权、EVM 资产、跨域兑换、RPC、P2P/共识、时间恢复、链规范和发布供应链。上游未修改的 Substrate/Frontier 实现不在本报告逐文件审计范围内。

## 2. 审计范围与基线

- 仓库基线：分支 `master`，提交 `aa2c8704a9dc6d3c514748c7a2c5d8eabc9cb852`。
- Rust：`nightly-2024-05-10`，目标包含 `wasm32-unknown-unknown`。
- Cargo workspace：`members = ["crates/*"]`，`Cargo.lock` 格式版本 3。
- Substrate fork：标签 `locked/polkadot-v0.9.43-2025-03-22`，lockfile 固定到提交 `8afcafd721d31939e4dee7b779f152ab9eb1c8be`。
- Frontier fork：标签 `locked/polkadot-v0.9.43-2025-03-22`，lockfile 固定到提交 `ff7ccb16c96b3fab014b4d9fbd4561dcdd794c0b`。
- Node 与 Yarn：`.node-version` 为 `16`，`packageManager` 为 `yarn@3.6.1`。
- 构建入口：`cargo run -- --dev`、`cargo build --locked --workspace --release`、容器内 `cargo build --release --locked --workspace`。
- 容器产物：`humanode-peer`、`robonode-server`、`robonode-keygen`。
- 平台：README 标注 Linux/macOS；CI 将 Windows 标记为 `isBroken: true` 并过滤。

审计范围涵盖以下源码模块与配置：

- `crates/humanode-peer`：节点启动、服务装配、CLI、链规范、P2P/共识、时间恢复、RPC URL 与 QR Code。
- `crates/humanode-runtime`、`crates/humanode-rpc`：运行时、EVM、预编译、验证人集合、资产与 RPC 聚合。
- Bioauth 与 Robonode：`pallet-bioauth`、`bioauth-flow-rpc`、`robonode-server`、`robonode-client`、`robonode-crypto`、`primitives-auth-ticket`、`primitives-liveness-data`。
- 验证人治理：`pallet-humanode-session`、`pallet-humanode-offences`、`pallet-fixed-validators-set`、`pallet-bootnodes`。
- EVM 与资产：`pallet-evm-*`、`pallet-ethereum` 配置、`pallet-evm-accounts-mapping`、`pallet-currency-swap`、`pallet-native-to-evm-swap`、领取与归属相关 pallet、`pallet-vesting`、`bridge-pot-currency-swap`、`precompile-*`、`eip191-*`、`eip712-*`。
- 构建与发布：`Dockerfile`、`docker-bake.hcl`、`.github/workflows/`、`.github/actions/`、`Cargo.toml`、`Cargo.lock`、`rust-toolchain.toml`、`utils/`。

## 3. 方法与限制

- 本报告仅基于静态代码、清单、配置和仓库内帮助快照。未构建、未安装依赖、未联网、未拉取代码、未启动容器或虚拟机。
- 未执行动态 PoC，所有“确认”均指代码或配置事实，不代表已完成运行时复现。
- 未提供生产链规范、实际 RPC/代理/TLS 配置、生产 root 治理、日志留存、容器运行参数和发布凭据。部署相关结论按配置前提记录。
- 仓库内没有 vendored Substrate/Frontier 源码，涉及上游 `sc-network`、`MaxAuthorities`、EIP-155/EIP-1559 与 Frontier pre-log 路径的结论需要锁定版本的上游源码核对。
- 严重性口径：
  - 高：在合理配置前提下可直接影响核心身份/验证人准入或远程管理能力。
  - 中：有明确代码或配置缺陷，影响受条件、部署或单点限制，或属于重要完整性/可用性风险。
  - 低：测试资产、日志卫生或加固类问题。

## 4. 威胁模型摘要

核心资产包括验证人 Bioauth 密钥、BABE/GRANDPA/ImOnline session 密钥、keystore、Robonode Ed25519 签名密钥、FaceTec 生物认证数据与凭据、AuthTicket/nonce、验证人集合、原生与 EVM 资产、桥接 pot、`Sudo` 与 runtime 升级能力、P2P 节点身份、RPC 控制面及发布产物。

主要信任边界：

1. 移动端/浏览器到节点 RPC：提交活体数据、调用 Bioauth 步骤、读取节点状态。
2. 节点到 Robonode：HTTP JSON 调用、AuthTicket 签名、FaceTec 会话和响应传递。
3. Robonode 到 FaceTec：出站 HTTPS 调用、设备凭据、生物特征和数据库结果。
4. 外部客户端到 RPC：`DenyUnsafe`、监听地址、CORS、部署代理和追踪接口。
5. 验证人/root 到 runtime：`Sudo`、root extrinsic、`set_code`、固定验证人集合、封禁与桥接初始化。
6. 原生账本与 EVM：账户映射、余额、预编译、1:1 兑换和桥接 pot。
7. 源码到发布产物：依赖锁定、工具链、基础镜像、CI 动作、下载工具、签名与容器权限。

## 5. 发现复核与汇总

### 5.1 复核结论

- `F-02` 与 `F-01` 共享同一根因：AuthTicket 缺少有效期、链标识与域绑定，而 runtime 升级迁移会清理旧 generation 的已消耗 nonce。将 `F-02` 并入 `F-01`，保留其跨链域缺失与延迟重放场景。
- `F-11` 仅在以下条件同时成立时有效：节点 RPC 监听本机、`--rpc-methods=auto`、ngrok 或本机 TCP 转发器将该 RPC 暴露给远端、没有额外的代理方法白名单，且上游 `auto` 语义按 localhost 监听授予全部方法。`--rpc-methods=safe`、外部代理过滤或直接外网绑定（auto 的 safe 子集）会改变结论。
- `F-04` 与 `F-14` 继续保留“疑似”状态，分别等待 Substrate `MaxAuthorities`/session 上游语义和 Frontier pre-log 路径核对。
- `F-19` 最终严重性收敛为低；`F-18` 仅保留测试资产脱敏说明，不记录任何测试助记词或种子原文。
- 最终有效候选 18 条：高 2 条、中 14 条、低 2 条。合并 1 条（F-02），剔除 0 条。F-19 由“低至中”收敛为低。

| 原始编号 | 复核处理 | 最终严重性 | 最终状态 |
| --- | --- | --- | --- |
| F-01 | 保留，并入 F-02 的域绑定与延迟重放场景 | 高 | 代码确认；需动态验证 |
| F-02 | 合并入 F-01 | — | — |
| F-03 | 保留 | 中 | 代码确认 |
| F-04 | 保留 | 中 | 疑似；需上游核对；需部署确认 |
| F-05 | 保留 | 中 | 代码确认；需部署确认 |
| F-06 | 保留 | 中 | 代码确认；需部署确认 |
| F-07 | 保留 | 中 | 代码确认；需部署确认 |
| F-08 | 保留 | 中 | 代码确认；需部署确认 |
| F-09 | 保留 | 中 | 代码确认；需部署确认 |
| F-10 | 保留 | 中 | 代码确认；需动态验证 |
| F-11 | 保留，限定为配置组合前提 | 高 | 配置前提；需上游核对/部署确认 |
| F-12 | 保留 | 中 | 代码确认 |
| F-13 | 保留 | 中 | 代码确认；需动态验证 |
| F-14 | 保留 | 中 | 疑似；需上游核对 |
| F-15 | 保留 | 中 | 代码确认；需动态验证 |
| F-16 | 保留 | 中 | 配置前提；需部署确认 |
| F-17 | 保留 | 中 | 代码/配置确认；需部署确认 |
| F-18 | 保留，仅作脱敏说明 | 低 | 代码确认；需净化 |
| F-19 | 保留，严重性收敛 | 低 | 代码确认；需部署确认 |

### 5.2 发现汇总

| 编号 | 标题 | 严重性 | 状态 |
| --- | --- | --- | --- |
| F-01 | AuthTicket 生命周期、域绑定与升级后 nonce 清理导致重放 | 高 | 代码确认；需动态验证 |
| F-03 | 固定验证人的 ban 在 session 组合中未生效 | 中 | 代码确认 |
| F-04 | 验证人容量上限之和超过共识层 `MaxAuthorities` | 中 | 疑似；需上游核对；需部署确认 |
| F-05 | Robonode 无认证 HTTP、全局互斥与出站超时缺失 | 中 | 代码确认；需部署确认 |
| F-06 | 节点日志记录 AuthTicket，Robonode 日志可能记录 FaceTec 响应 | 中 | 代码确认；需部署确认 |
| F-07 | FaceTec 响应完整性依赖 TLS，仓库未强制 HTTPS 或响应签名 | 中 | 代码确认；需部署确认 |
| F-08 | 密钥材料进入命令行、标准输出或环境注入路径 | 中 | 代码确认；需部署确认 |
| F-09 | 运行时保留无延时 `Sudo` 与 root 升级能力 | 中 | 代码确认；需部署确认 |
| F-10 | RPC 安全子集方法触发外部请求，默认 `auto` 在本机暴露全部方法 | 中 | 代码确认；需动态验证 |
| F-11 | ngrok/本机转发与 `auto` 组合可能远端调用不安全 RPC | 高 | 配置前提；需上游核对/部署确认 |
| F-12 | CurrencySwap extrinsics 运行时权重为零 | 中 | 代码确认 |
| F-13 | debug/trace RPC 未受 `DenyUnsafe` 约束，资源边界不完整 | 中 | 代码确认；需动态验证 |
| F-14 | EIP-2 low-`s` 检查未覆盖 pre-log 交易路径 | 中 | 疑似；需上游核对 |
| F-15 | 时间恢复公式未使用复活后经过时间，可能冻结或回退时间 | 中 | 代码确认；需动态验证 |
| F-16 | 默认链规范与 `--dev` 使用已知开发 Sudo/密钥并允许全部 CORS | 中 | 配置前提；需部署确认 |
| F-17 | 构建发布供应链固定不足，容器默认运行用户缺少约束 | 中 | 代码/配置确认；需部署确认 |
| F-18 | 测试资产包含硬编码测试助记词与种子 | 低 | 代码确认；需净化 |
| F-19 | CI 构建环境在日志中打印完整环境变量 | 低 | 代码确认；需部署确认 |

### 5.3 验证状态统计

- 静态可复核：18 条。
- 已执行 PoC：0 条。
- 未执行：18 条。
- 需 Linux/Rust/Docker 隔离环境：15 条（F-01、F-03、F-04、F-05、F-06、F-07、F-08、F-10、F-11、F-12、F-13、F-14、F-15、F-16、F-17）。
- 需上游源码核对：4 条（F-04、F-10、F-11、F-14）。
- 需部署侧确认：14 条（F-01、F-03、F-04、F-05、F-06、F-07、F-08、F-09、F-10、F-11、F-13、F-16、F-17、F-19）。
- 需净化：1 条（F-18）。
- 以上为可重叠分类；全部发现的动态验证均未执行。

## 6. 详细发现

### F-01：AuthTicket 生命周期、域绑定与升级后 nonce 清理导致重放

- 严重性：高。
- 状态：代码确认；需动态验证。
- 位置：`crates/primitives-auth-ticket/src/lib.rs:21-28`、`crates/robonode-server/src/logic/op_authenticate.rs:206-228`、`crates/pallet-bioauth/src/lib.rs:435-512`、`crates/pallet-bioauth/src/migrations/consumed_auth_ticket_nonces_cleaner.rs:12-38`、`crates/humanode-runtime/src/lib.rs:903-919`。
- 描述：AuthTicket 只有 `public_key` 与 `authentication_nonce` 两个字段，没有签发时间、过期时间、链标识或域标签。Robonode 对 SCALE 编码的票据签名，链上用配置公钥验证。runtime 的 `ConsumedAuthTicketNoncesCleaner` 没有 storage version 门控，升级时只保留最后一个 nonce 的前 16 字节所代表的 generation，删除其余已消耗 nonce。
- 影响：旧票据在签名有效、Robonode 公钥未更换、相应公钥不活跃时，可在 nonce 记录被清理后再次通过认证，获得新的 7 天 active 状态。历史认证交易和票据已公开留在区块数据中。若同一 Robonode 公钥被多条链共用，票据还可在另一条链重放；跨链场景依赖部署。
- 证据：`AuthTicket` 字段无时间/域信息；runtime `Executive` 迁移元组固定包含 nonce cleaner；cleaner 未使用版本门控；`authenticate` 只检查 nonce 与 active 公钥。未执行动态复现。
- 验证方案：在隔离 runtime 测试中构造旧 generation 已消耗票据、清理后不活跃公钥、再提交同票据；对照不执行 cleaner 的路径。另需验证真实升级迁移顺序和 Robonode 公钥连续性。
- 修复建议：移除或版本门控 nonce cleaner；给 AuthTicket 增加签发时间、过期时间、chain id/域标签与 Robonode 标识；在票据最大有效期过去前保留 nonce；同步修改 Robonode 签发与链上校验逻辑。

### F-03：固定验证人的 ban 在 session 组合中未生效

- 严重性：中。
- 状态：代码确认。
- 位置：`crates/pallet-humanode-session/src/lib.rs:126-176`、`crates/pallet-humanode-session/src/lib.rs:242-284`、`crates/pallet-humanode-session/src/tests.rs:69-85`。
- 描述：`ban` 允许对固定验证人写入 `BannedAccounts`，但 `next_authorities` 只在 Bioauth 分支过滤 banned accounts，固定验证人分支没有过滤。现有测试只检查封禁存储，没有检查 session 验证人集合。
- 影响：root 发出的 ban 不会从固定验证人会话集合中移除账户，应急响应语义与注释、测试名称不一致；需要额外调用 `update_set` 才能移除。
- 证据：固定分支缺少过滤；`ban` 仅禁止 bootnodes；`BannedAccounts` 注释声明被封禁账户不具备验证人资格。
- 验证方案：在隔离 session 测试中封禁固定验证人、轮换 session，检查 validators 与 queued keys；对照 Bioauth 账户和 `update_set`。
- 修复建议：在固定验证人分支应用 banned 过滤，或明确由 `update_set` 管理并返回错误禁止对固定验证人使用 `ban`；补充相应测试。

### F-04：验证人容量上限之和超过共识层 `MaxAuthorities`

- 严重性：中。
- 状态：疑似；需上游核对；需部署确认。
- 位置：`crates/humanode-runtime/src/constants.rs:35-67`、`crates/humanode-runtime/src/lib.rs:313-371`、`crates/humanode-runtime/src/lib.rs:562-584`、`crates/pallet-humanode-session/src/lib.rs:242-284`。
- 描述：bootnodes 上限 16、Bioauth 上限 3072、固定集合上限 3072，去重前候选可达 6160；BABE/GRANDPA 的 `MaxAuthorities` 为 3072。`next_authorities` 没有总量截断。上游 session/BABE 对超出上限的集合是截断、返回错误还是其他行为，本地仓库没有源码。
- 影响：若上游未在上层截断，集合满载时可能造成共识层与 session 层不一致、区块生产异常或其他容量问题；实际影响待上游版本确认。
- 证据：各上限常量与 `next_authorities` 串联逻辑；本地无 vendored Substrate/Frontier 源码。
- 验证方案：按锁定上游版本核对 `pallet_session`、`pallet_babe`、`pallet_grandpa` 的边界行为；在隔离 runtime 中填充 3072/3073 个身份并检查 queued keys 和 authorities。
- 修复建议：将总候选数限制在共识层上限内，或使 `MaxAuthorities` 与总上限一致；增加边界测试。

### F-05：Robonode 无认证 HTTP、全局互斥与出站超时缺失

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/robonode-server/src/http/filters.rs:16-144`、`crates/robonode-server/src/main.rs:24-50`、`crates/robonode-server/src/logic/op_authenticate.rs:92-228`、`crates/robonode-server/src/logic/` 下的会话令牌处理器。
- 描述：Robonode 以明文 HTTP 监听，路由层没有认证、限流或请求超时；请求体上限 16 MiB；进程内单一 `Mutex` 在注册、认证和会话令牌路径中覆盖 FaceTec 出站请求；`reqwest::Client` 未设置超时。
- 影响：网络可达时，慢 FaceTec 请求或并发请求会使同进程操作串行并占用外部配额，形成资源消耗面；生产若严格网络隔离，影响范围受限。
- 证据：路由无认证中间件；`Mutex` 持有范围跨 await；无超时配置；服务直接绑定 HTTP。
- 验证方案：本地 mock FaceTec 延迟，并发调用注册/会话令牌，记录阻塞时间；制造不返回的本地连接，在隔离环境终止进程。
- 修复建议：限制 Robonode 网络访问，使用 mTLS/反代认证和 TLS，增加限流、并发上限、连接/请求超时与 FaceTec 配额控制，缩小互斥锁持有范围。

### F-06：节点日志记录 AuthTicket，Robonode 日志可能记录 FaceTec 响应

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/bioauth-flow-rpc/src/lib.rs:462`、`crates/bioauth-flow-rpc/src/lib.rs:570`、`crates/bioauth-flow-rpc/src/lib.rs:630`、`crates/robonode-server/src/logging_inspector.rs:10-26`、`crates/robonode-server/src/main.rs:98-102`。
- 描述：Bioauth 流程在 info 级别记录 AuthTicket；Robonode 在 trace 级别记录 FaceTec 原始响应，在 JSON 解析失败时以 error 级别记录响应体；Robonode 默认日志级别为 debug。
- 影响：AuthTicket 是 bearer 凭据，日志读取者可在首次提交前重放；FaceTec 响应可能含设备、会话、IP 等数据，日志采集或留存扩大暴露面。
- 证据：日志语句与默认日志级别；FaceTec 响应夹具中的设备/会话字段。
- 验证方案：使用合成票据和带 canary 字段的 FaceTec mock 响应，检查 info/debug/trace/error 输出；不采集真实生物特征或生产凭据。
- 修复建议：移除 AuthTicket 的 info 日志或改为摘要/哈希；FaceTec 响应只在受控调试模式记录并脱敏；限制日志采集范围和留存周期。

### F-07：FaceTec 响应完整性依赖 TLS，仓库未强制 HTTPS 或响应签名

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/robonode-server/src/main.rs:13-30`、`crates/facetec-api-client/src/lib.rs:54-143`、`crates/robonode-server/src/logic/op_authenticate.rs:119-235`。
- 描述：Robonode 直接信任 FaceTec 响应中的成功标志、安全检查、DB 检索结果和匹配等级。仓库没有响应签名/MAC 校验，也未强制 FaceTec 基址使用 HTTPS；出站客户端无显式超时。
- 影响：若生产 FaceTec 地址被误配为明文或端点失陷，攻击者可能影响认证结果，使 Robonode 为匹配到的人签发 AuthTicket。正常 HTTPS 部署下，风险转化为对 FaceTec 与 TLS 的信任。
- 证据：客户端仅做 JSON 解析；Robonode 检查业务字段；配置从环境注入；无 HTTPS 强制逻辑。
- 验证方案：本地 HTTP/HTTPS mock 服务测试配置接受范围，并构造安全检查失败的响应；生产 URL 与证书链配置待部署确认。
- 修复建议：强制 HTTPS 并校验证书；使用 FaceTec 支持的响应签名/完整性机制；设置请求超时、响应大小上限与失败告警。

### F-08：密钥材料进入命令行、标准输出或环境注入路径

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/humanode-peer/src/cli/subcommand/bioauth/key/insert.rs:16-27`、`crates/humanode-peer/src/cli/subcommand/bioauth/key/insert.rs:55-67`、`crates/humanode-peer/src/cli/subcommand/evm/utils.rs:16-18`、`crates/robonode-keygen/src/main.rs:6-9`、`crates/robonode-server/src/main.rs:13-22`。
- 描述：Bioauth 密钥插入命令从命令行接收 SURI 并使用空口令路径；密钥创建/检查命令会输出助记词或种子字段；Ethereum 密钥命令把助记词和密钥写入标准输出；`robonode-keygen` 把签名密钥十六进制打印到标准输出；Robonode 从环境读取签名密钥。
- 影响：命令行参数可能进入 shell 历史、进程列表和日志；标准输出可能进入终端记录或容器日志；环境变量可能进入容器 inspect 或崩溃转储。文件权限、容器运行用户和备份流程决定最终暴露面。
- 证据：代码显式传入空口令、使用 `--suri`、标准输出打印；帮助快照对 `--node-key` 给出类似命令行密钥暴露提示。
- 验证方案：在隔离副本用合成助记词执行密钥命令，检查命令历史、进程参数、标准输出和容器日志；检查 keystore 与节点密钥文件权限。此验证未执行。
- 修复建议：使用受保护的密钥文件、口令或 HSM；避免在命令行传递 SURI 和直接打印密钥；`robonode-keygen` 改为写入权限受限文件；Robonode 使用受保护的凭据管理服务；审查容器日志与进程环境权限。

### F-09：运行时保留无延时 `Sudo` 与 root 升级能力

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/humanode-runtime/src/lib.rs:258-261`、`crates/humanode-runtime/src/lib.rs:307-308`、`crates/humanode-runtime/src/lib.rs:483-487`、`crates/humanode-runtime/src/lib.rs:849`。
- 描述：运行时 `BaseCallFilter = Everything`，包含 `pallet_sudo`，`OnSetCode` 使用默认实现，没有升级延时、审批或多重控制；root 可通过标准 root 调用修改存储和替换 runtime。
- 影响：生产 root 若为单签或权限过宽，失陷即可改变 validator 集合、桥接参数、链 ID 存储和运行时逻辑。仓库没有生产链规范或 root 治理配置，生产是否使用多签/HSM 与延时流程尚待确认。
- 证据：运行时包含 Sudo、`Everything` 过滤、默认 `OnSetCode`；开发链规范将 Sudo 设为预置账户。
- 验证方案：核对生产链规范的 root 账户、签名策略、升级提案和延时；在隔离链中测试 root 调用范围。此验证未执行。
- 修复建议：生产环境使用受控多签/HSM 和升级延时；限制可由 root 任意修改的范围；建立升级审查与回滚流程；公开说明信任假设。

### F-10：RPC 安全子集方法触发外部请求，默认 `auto` 在本机暴露全部方法

- 严重性：中。
- 状态：代码确认；需动态验证。
- 位置：`crates/humanode-rpc/src/lib.rs:254-394`、`crates/bioauth-flow-rpc/src/lib.rs:381-452`、`crates/author-ext-rpc/src/lib.rs:92-137`、`utils/e2e-tests/bash/fixtures/help-output/help.stdout.txt:34-56`。
- 描述：`authorExt_setKeys`、Bioauth 写方法和步骤方法有 `DenyUnsafe` 检查；FaceTec 会话令牌查询方法、设备参数 V2 查询方法、`bioauth_status`、`authorExt_getValidatorPublicKey`、EVM 方法与 `debug/trace` 方法不调用检查。默认 `--rpc-methods=auto` 在 localhost 监听时暴露全部方法。
- 影响：若 RPC 被不可信客户端访问，外部调用方法可消耗 Robonode/FaceTec 配额；本机暴露时，具有本机访问的进程可调用本地签名和 Bioauth 写方法。CORS/反向代理配置决定浏览器与远端访问范围。
- 证据：方法级 `DenyUnsafe` 调用差异；无认证中间件；默认帮助文本；`bioauth` 与 `authorExt` 的本地密钥和外部请求路径。
- 验证方案：在隔离环境启动测试节点，分别以 `auto`、`safe`、`unsafe` 调用上述方法，并记录 mock 服务的出站请求；验证生产 RPC 绑定、CORS、代理和方法白名单。未执行。
- 修复建议：为所有有副作用或外部请求的方法增加 `DenyUnsafe`/认证；使用显式方法白名单；启用限流、访问控制和 RPC 代理；避免把本地签名方法暴露给不可信客户端。

### F-11：ngrok/本机转发与 `auto` 组合可能远端调用不安全 RPC

- 严重性：高（配置前提）。
- 状态：配置前提；需上游核对/部署确认。
- 位置：`crates/humanode-peer/src/rpc_url.rs:21-28`、`crates/humanode-peer/src/rpc_url.rs:61-124`、`crates/humanode-peer/src/qrcode.rs:20-37`、`utils/e2e-tests/bash/fixtures/help-output/help.stdout.txt:48-56`。
- 描述：节点支持从 ngrok 隧道获取 RPC URL 并放入 Web App QR Code。默认 RPC 仅监听本机，`--rpc-methods=auto` 帮助文本描述为 localhost 监听时暴露全部方法。若 ngrok agent 在本机转发到该 RPC，远端经隧道连接时，节点侧可能仍按 localhost 监听授予全部方法。
- 影响：在满足条件时，远程客户端可调用 `authorExt_setKeys`、Bioauth 写方法等 `DenyUnsafe` 方法；`authorExt_setKeys` 会让节点使用本地 Bioauth 密钥签名提交 session 密钥。若启用了 `--rpc-methods=safe`、反向代理方法白名单、认证或禁用 ngrok，问题不成立。仅当节点没有暴露到远端时，风险限于本机。
- 证据：ngrok URL 探测与 QR Code 路径；帮助文本的 `auto` 语义；`authorExt_setKeys` 的 `DenyUnsafe` 检查和本地签名逻辑；`qrcode` 的 info 日志输出。仓库内未见按连接来源的二次方法过滤。
- 验证方案：使用本地 TCP 转发器模拟 ngrok，节点监听回环并保留 `auto`，从隔离测试网段调用 `authorExt_setKeys`；对照 `safe` 与直接外网绑定。需先核对上游 `auto` 判定方式。未执行。
- 修复建议：不要在 ngrok 场景使用 `auto`；使用 `--rpc-methods=safe` 并部署显式方法白名单代理；移除或禁用远程 `authorExt_setKeys`；为 RPC 增加认证和限流；避免在日志中打印包含公网 RPC URL 的 QR Code。

### F-12：CurrencySwap extrinsics 运行时权重为零

- 严重性：中。
- 状态：代码确认。
- 位置：`crates/humanode-runtime/src/lib.rs:643-648`、`crates/pallet-currency-swap/src/weights.rs:14-22`、`crates/pallet-currency-swap/src/lib.rs:97-170`。
- 描述：`pallet_currency_swap::Config::WeightInfo` 在 runtime 中配置为 `()`，两个 swap extrinsic 的权重实现返回零；调用会进行原生余额提款、EVM 余额读写、桥接 pot 更新和事务层包装。
- 影响：交易费与权重计量未反映实际数据库/状态操作，可能形成低成本的资源消耗面；实际影响取决于基础交易费、区块打包和调用频率。
- 证据：运行时配置、权重实现和 call 内部状态变化。
- 验证方案：在隔离 runtime 检查 `GetDispatchInfo` 权重，执行业务路径记录实际 DB 读写，对照 `pallet_native_to_evm_swap` 的录入权重。未执行。
- 修复建议：为该 pallet 提供或接入实际 benchmark 权重，补充回归测试并检查交易费覆盖。

### F-13：debug/trace RPC 未受 `DenyUnsafe` 约束，资源边界不完整

- 严重性：中。
- 状态：代码确认；需动态验证。
- 位置：`crates/humanode-rpc/src/lib.rs:376-394`、`crates/evm-tracing-rpc/src/debug/mod.rs:53-135`、`crates/evm-tracing-rpc/src/trace/mod.rs:78-123`、`crates/evm-tracing-rpc/src/debug/handler.rs:56-180`、`crates/evm-tracing-rpc/src/debug/handler.rs:692-720`。
- 描述：Debug/Trace 模块只在 `--tracing-mode` 下注册，但注册后不调用 `DenyUnsafe`；`trace_filter` 不限制区块范围；`debug_traceCall` 直接使用调用者提供的 gas；debug 请求在取得共享 permit 前就会 spawn 任务，请求通道为无界命名通道，没有逐请求超时；`raw_max_memory_usage` 只覆盖 raw tracing，未覆盖 callTracer/Blockscout 的 call-list 路径。
- 影响：启用 tracing 且 RPC 可达时，`safe` 方法集仍可调用高成本追踪接口，造成 CPU、内存、队列或外部时间消耗。
- 证据：`DenyUnsafe` 缺失、无界区块范围、gas 未裁剪、通道与 permit 顺序、内存上限的分支差异。
- 验证方案：在隔离副本启用 `evm-tracing` 和 `--tracing-mode`，使用 `safe` RPC、大范围 `trace_filter` 和大 gas `debug_traceCall`，记录许可占用、响应时间与内存；使用短超时。未执行。
- 修复建议：为所有 tracing 方法增加 `DenyUnsafe` 或独立认证；限制区块范围、gas 和输出大小；设置超时、有界队列和每请求并发上限；为 call-list 路径增加内存预算。

### F-14：EIP-2 low-`s` 检查未覆盖 pre-log 交易路径

- 严重性：中。
- 状态：疑似；需上游核对。
- 位置：`crates/humanode-runtime/src/lib.rs:965-988`、`crates/humanode-runtime/src/eth_low_s.rs:16-23`、`crates/humanode-runtime/src/tests/eth_low_s.rs:144-227`。
- 描述：本地代码在 `check_self_contained` 中对 Legacy、EIP-2930、EIP-1559 检查 low-`s`；代码注释说明 `pallet_ethereum::on_initialize` 的 pre-log 交易路径会恢复 signer 但不经过该检查。该路径是否影响交易有效性或状态，取决于 Frontier 上游。
- 影响：若 pre-log 路径可影响交易接受或状态恢复，EIP-2 的签名可塑性约束存在覆盖缺口；若该路径只处理已通过其他校验的交易日志，则影响有限。现有材料尚未证实可利用性。
- 证据：low-`s` 检查位置与 TODO；测试只覆盖 self-contained 路径；本地无 Frontier 源码。
- 验证方案：核对锁定 Frontier 的 pre-log 实现；在隔离副本用 high-`s` Legacy/EIP-2930/EIP-1559 交易分别走 self-contained 与 pre-log 路径，记录 signer 恢复和区块状态。未执行。
- 修复建议：把 low-`s` 校验放入统一 signer 恢复或交易校验入口，覆盖 pre-log 路径；补充跨通道路由测试。

### F-15：时间恢复公式未使用复活后经过时间，可能冻结或回退时间

- 严重性：中。
- 状态：代码确认；需动态验证。
- 位置：`crates/humanode-peer/src/time_warp.rs:41-65`、`crates/humanode-peer/src/service/inherents.rs:48-60`、`crates/humanode-peer/src/service/inherents.rs:80-92`、`crates/humanode-runtime/src/lib.rs:377-381`。
- 描述：`apply_time_warp` 计算 `time_since_revival`，但 `warped_timestamp` 使用 `fork_timestamp + warp_factor` 这个常量，`time_since_revival` 只进入日志。真实时间超过该常量时，函数持续返回同一时间；真实时间尚未超过时返回真实时间。该结果同时用于出块和导入 inherent。
- 影响：按现有公式，时间恢复模式下时间不会随后续时间推进，可能低于上一块时间戳，与 runtime 3 秒最小间隔和 BABE 槽位边界冲突，影响恢复链的出块和同步。
- 证据：代码公式、未使用的经过时间变量、两个 inherent 调用点、时间戳最小间隔。
- 验证方案：在隔离副本用合成时间点测试复活前、复活后、超过目标时间后的返回值，检查单调性与恢复流程目标公式。未执行。
- 修复建议：明确时间恢复公式，使用复活后经过时间与 warp factor 推进；定义上界、恢复条件和回滚策略；添加单元测试和时间轴集成测试。

### F-16：默认链规范与 `--dev` 使用已知开发 Sudo/密钥并允许全部 CORS

- 严重性：中。
- 状态：配置前提；需部署确认。
- 位置：`crates/humanode-peer/src/cli/root.rs:45-53`、`crates/humanode-peer/src/chain_spec.rs:97-186`、`crates/humanode-peer/src/chain_spec.rs:204-239`、`utils/e2e-tests/bash/fixtures/help-output/help.stdout.txt:151-154`。
- 描述：空 `--chain` 与 `local` 使用 local testnet；开发、local、benchmark 规范使用预置开发账户作为 Sudo。`--dev` 设置 `--chain=dev`、`--force-authoring`、`--rpc-cors=all`、`--alice`、`--tmp`。仓库内没有生产链规范。
- 影响：生产部署若遗漏 `--chain` 或直接使用 `--dev`，会运行带已知 Sudo/开发密钥的测试链并叠加宽松 CORS；若同时暴露 RPC，风险与 F-11/F-09 叠加。
- 证据：链规范加载分支、开发链规范、帮助文本；生产链规范不在仓库。
- 验证方案：在隔离环境分别以空 `--chain`、`--dev` 和显式生产规范启动，检查链类型、Sudo、开发账户、CORS 和网络绑定；生产场景需部署侧提供真实链规范。未执行。
- 修复建议：生产部署强制显式链规范与配置校验；禁止在生产启动参数中使用 `--dev`；生产链规范移除开发账户；CORS 使用明确来源列表；对启动参数进行审查。

### F-17：构建发布供应链固定不足，容器默认运行用户缺少约束

- 严重性：中。
- 状态：代码/配置确认；需部署确认。
- 位置：`Dockerfile:1-56`、`Dockerfile:64-78`、`docker-bake.hcl:1-31`、`.github/workflows/build.yml:35-152`、`.github/workflows/docker.yml:29-107`、`.github/scripts/build_env/ubuntu.sh:9-22`、`.github/scripts/protoc.sh:26-33`、`.github/workflows/code.yml:153-187`、`utils/make-release-archive:18-26`。
- 描述：基础镜像使用标签而非 digest；构建阶段下载 protoc 未校验哈希；使用 `ssh-keyscan` 与 SSH agent mount；最终镜像没有 `USER`；运行时安装 curl/jq；CI 配置使用主版本动作标签；mold、protoc 与 CI 工具下载未校验哈希；发布归档无校验和/签名；镜像 CI 配置无显式 provenance/SBOM/签名；build job 具有仓库写权限且 checkout 未显式关闭凭据持久化。
- 影响：源码之外的基础镜像、动作和工具如果被篡改，可能影响构建产物；容器默认运行用户缺少约束会放大节点进程失陷后的容器内影响；发布产物缺少可验证的完整性绑定。现有材料未发现这些路径被利用的证据。
- 证据：Dockerfile、CI、下载脚本、发布脚本与权限配置；`Cargo.lock`、工具链与 `.dockerignore` 提供部分正向约束。
- 验证方案：在隔离构建环境核对基础镜像 digest、镜像 `User`、动作 SHA、下载哈希、发布归档 SHA-256/签名/SBOM、构建 job 凭据环境和容器运行参数。需构建环境批准；未执行。
- 修复建议：基础镜像按 digest 固定；动作按完整 SHA 固定；下载工具校验哈希；增加发布产物签名、SBOM、provenance；最终镜像使用非 root 用户并减少不必要工具；移除不必要的 SSH mount 和 TOFU host key；最小化构建 job 权限与 checkout 凭据持久化。

### F-18：测试资产包含硬编码测试助记词与种子

- 严重性：低。
- 状态：代码确认；需净化。
- 位置：`utils/e2e-tests/bash/tests/base/cmd-bioauth-key.sh:8-23`、`utils/e2e-tests/ts/lib/eth.ts:1-6`、`utils/e2e-tests/ts/lib/ethEthers.ts:44-57`、`utils/e2e-tests/ts/lib/ethViem.ts:89-93`。
- 描述：测试资产包含硬编码测试助记词与种子，相关测试辅助代码从中派生账户。内容为测试用途，未发现用于生产；具体值不在本报告记录。
- 影响：秘密扫描器会命中，测试资产若进入发布包或共享环境会与真实凭据混淆。仓库的 Docker 构建上下文不包含 `utils`，但其他发布或同步路径仍需核对。
- 证据：测试文件引用测试助记词/种子；`utils/bioauth-test-tools/facetec-test-data` 数据目录已通过 `.gitignore` 排除。
- 验证方案：在隔离环境执行自动脱敏的秘密扫描，逐项标记测试用途，核对发布上下文与归档内容；不输出匹配值。未执行。
- 修复建议：移除硬编码测试密钥，改为运行时创建临时测试账户或从测试专用受保护凭据注入；增加秘密扫描；确保测试资产不进入发布上下文。

### F-19：CI 构建环境在日志中打印完整环境变量

- 严重性：低。
- 状态：代码确认；需部署确认。
- 位置：`.github/actions/common-setup/action.yml:62-68`。
- 描述：`common-setup` 在 `set -x` 下执行 `cargo --version`、`cargo clippy --version` 和 `env`，把构建环境整体打印到日志。GitHub Actions 对已注册凭据有掩码，但对构建步骤注入的未注册环境变量、配置值或凭据可能不会自动脱敏。
- 影响：CI 日志读取者可能看到环境中的非敏感配置或未注册凭据；实际风险取决于构建环境注入内容和日志可见范围。
- 证据：日志命令与复用该 action 的 build/code CI 配置；仓库内无该段日志的显式过滤。
- 验证方案：在隔离 CI 模拟中用合成变量执行日志步骤，比较已注册凭据与未注册变量的输出；不记录真实值。未执行。
- 修复建议：移除 `env` 输出；仅打印明确的非敏感版本信息；对需要的环境变量使用白名单与显式脱敏。

## 7. M0 假设核销表

统计：确认 3 条、疑似 8 条、否定 0 条、待动态验证 3 条。

| 编号 | 状态 | 依据 |
| --- | --- | --- |
| H-01 | 疑似 | Robonode 路由与明文 HTTP 已确认；生产网络隔离、TLS 与限流待部署确认。 |
| H-02 | 疑似 | 环境密钥与 keygen 标准输出已确认；部署密钥存储、备份与轮换待确认。 |
| H-03 | 疑似 | 日志记录行为已确认；生产日志级别、采集与留存待确认。 |
| H-04 | 确认 | F-01 的 AuthTicket 重放路径为代码确认；动态复现未执行。 |
| H-05 | 待动态验证 | 注册唯一性、多实例并发和 FaceTec 异常路径尚未动态验证。 |
| H-06 | 待动态验证 | RPC 默认与方法级检查已核对；生产暴露和 F-11/F-13 需动态验证。 |
| H-07 | 确认 | F-03 的固定验证人 ban 未进入 session 组合为代码确认。 |
| H-08 | 疑似 | 运行时 Sudo/root 已确认；生产 root 策略和链规范待确认。 |
| H-09 | 待动态验证 | EVM 与预编译静态核对已完成；EIP-2 pre-log、BLS 子群和桥接重入需动态或上游验证。 |
| H-10 | 疑似 | F-15 的时间恢复公式存在代码异常；P2P 队列、限流和上游实现尚未证实。 |
| H-11 | 确认 | F-17 的基础镜像、动作标签、下载工具、发布产物和容器权限问题为配置确认。 |
| H-12 | 疑似 | F-08/F-18/F-19 的密钥输出、测试资产和 CI 环境日志证据存在；文件权限、备份与轮换待部署确认。 |
| H-13 | 疑似 | F-16 的默认链规范与 `--dev` 配置已确认；生产是否使用待确认。 |
| H-14 | 疑似 | ngrok 支持与 QR 日志已确认；是否启用、访问控制和方法限制待确认。 |

## 8. 待确认事项

- 生产链规范、生产 root 账户及签名策略、生产 bootnodes、节点密钥与 keystore 文件权限、实际启动参数。
- 生产 RPC 监听、CORS、反向代理、`--rpc-methods`、ngrok 使用情况，以及 `auto` 的上游逐连接判定语义。
- F-01 的 runtime 升级动态重放、F-15 的时间轴测试、F-13 的 tracing 资源测试和 F-03 的 session 组合测试。
- F-04 的 Substrate `MaxAuthorities`/session 上游语义和 F-14 的 Frontier pre-log 路径。
- F-17 的基础镜像 digest、动作 SHA、下载哈希、发布产物签名/SBOM 和生产镜像运行用户。
- F-18 测试资产净化与 F-19 CI 日志的凭据掩码配置。

## 9. 附录：关键配置与构建约束

| 项目 | 值或约束 |
| --- | --- |
| 代码基线 | `master`，`aa2c8704a9dc6d3c514748c7a2c5d8eabc9cb852` |
| Rust | `nightly-2024-05-10`，目标包含 `wasm32-unknown-unknown` |
| Cargo workspace | `members = ["crates/*"]`，resolver 2；lockfile 格式版本 3 |
| Node/Yarn | Node `16`，Yarn `3.6.1` |
| 构建命令 | `cargo run -- --dev`；`cargo build --locked --workspace --release`；容器 `cargo build --release --locked --workspace` |
| 平台 | Linux/macOS；Windows CI 标记为 `isBroken: true` |
| 容器产物 | `humanode-peer`、`robonode-server`、`robonode-keygen` |
| 根 crate 数量 | 68 |
| 预编译 | 24 个注册地址；6 个预编译相关 crate |
| 链 ID | 5234 |
| EVM 参数 | `FEE_PER_GAS = 715_000_000_000_000`，`BLOCK_GAS_LIMIT = 60_000_000`，`GAS_LIMIT_POV_SIZE_RATIO = 0` |
| 验证人上限 | `MAX_AUTHENTICATIONS = 3072`，`MAX_AUTHORITIES = 3072`，`MaxBootnodes = 16` |
| 认证有效期 | 7 天 |
| 发布特性 | 默认不启用 `runtime-benchmarks`、`try-runtime`、`evm-tracing` |
| 依赖锁定 | `Cargo.lock` 固定 crates.io 校验和与 Substrate/Frontier git 提交 |
| 审计限制 | 仅静态核对；未执行 PoC、未构建、未联网 |
