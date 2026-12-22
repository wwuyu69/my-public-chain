# 03 P0：身份、准入、密钥、Robonode 与运行时

## F-01：AuthTicket 生命周期、域绑定与升级后 nonce 清理导致重放

- 严重性：高。
- 状态：代码确认；需动态验证。
- 位置：`crates/primitives-auth-ticket/src/lib.rs:21-28`、`crates/robonode-server/src/logic/op_authenticate.rs:206-228`、`crates/pallet-bioauth/src/lib.rs:435-512`、`crates/pallet-bioauth/src/migrations/consumed_auth_ticket_nonces_cleaner.rs:12-38`、`crates/humanode-runtime/src/lib.rs:903-919`。
- 描述：AuthTicket 只包含 `public_key` 与 `authentication_nonce`，没有签发时间、过期时间、链标识或域标签。Robonode 对 SCALE 编码票据签名，链上验证同一段票据。runtime 升级迁移中的 nonce cleaner 没有 storage version 门控，只保留最后一个 nonce 前 16 字节对应的 generation，删除其他已消耗 nonce。原 F-02 的域绑定与延迟重放场景已并入本条。
- 影响：签名有效、Robonode 公钥未更换且目标公钥不活跃时，旧票据可在 nonce 记录清理后重新认证，并取得新的 7 天 active 状态。历史认证交易和票据留在区块数据中。若同一 Robonode 公钥被多条链共用，票据还可跨链重放；该条件依赖部署。
- 证据：票据字段；Robonode 签名对象；`authenticate` 的 nonce/active 检查；`Executive` 迁移元组包含 cleaner；cleaner 未做版本门控。动态重放未执行。
- 验证方案：隔离 runtime 中构造旧 generation 已消耗票据、执行升级迁移、等待 active 过期并重放；对照不执行 cleaner 的路径，并核对真实升级顺序与 Robonode 公钥连续性。
- 修复建议：移除或版本门控 nonce cleaner；为 AuthTicket 增加签发时间、过期时间、chain id/域标签与 Robonode 标识；在票据最大有效期过去前保留 nonce；同步修改 Robonode 签发和链上校验逻辑。

## F-03：固定验证人的 ban 在 session 组合中未生效

- 严重性：中。
- 状态：代码确认。
- 位置：`crates/pallet-humanode-session/src/lib.rs:126-176`、`crates/pallet-humanode-session/src/lib.rs:242-284`、`crates/pallet-humanode-session/src/tests.rs:69-85`。
- 描述：`ban` 允许对固定验证人写入 `BannedAccounts`，但 `next_authorities` 只在 Bioauth 分支过滤 banned accounts，固定验证人分支未过滤。现有测试只检查封禁存储，没有检查 session 验证人集合。
- 影响：root 发出的 ban 不会把固定验证人从会话集合移除；需要额外调用 `update_set`。应急移除语义与注释、测试名称不一致。
- 证据：固定分支缺少过滤；`ban` 仅禁止 bootnodes；`BannedAccounts` 注释声明被封禁账户不具备验证人资格。
- 验证方案：隔离 session 测试中封禁固定验证人、轮换 session，检查 validators 与 queued keys；对照 Bioauth 账户与 `update_set`。
- 修复建议：在固定验证人分支应用 banned 过滤，或明确由 `update_set` 管理并返回错误禁止对固定验证人使用 `ban`；补充测试。

## F-05：Robonode 无认证 HTTP、全局互斥与出站超时缺失

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/robonode-server/src/http/filters.rs:16-144`、`crates/robonode-server/src/main.rs:24-50`、`crates/robonode-server/src/logic/op_authenticate.rs:92-228`、`crates/robonode-server/src/logic/`。
- 描述：Robonode 以明文 HTTP 监听，路由层没有认证、限流或请求超时；请求体上限 16 MiB；进程内单一 `Mutex` 在注册、认证和会话令牌路径中覆盖 FaceTec 出站请求；`reqwest::Client` 未设置超时。
- 影响：网络可达时，慢 FaceTec 请求或并发请求会使同进程操作串行并占用外部配额；严格网络隔离时影响范围受限。
- 证据：路由无认证中间件；`Mutex` 持有范围跨 await；无超时配置；服务直接绑定 HTTP。
- 验证方案：本地 mock FaceTec 延迟，并发调用注册和会话令牌接口，记录阻塞时间；制造不返回的本地连接，在隔离环境终止进程。
- 修复建议：限制 Robonode 网络访问，使用 mTLS/反向代理认证和 TLS，增加限流、并发上限、连接/请求超时与 FaceTec 配额控制，缩小互斥锁持有范围。

## F-06：节点日志记录 AuthTicket，Robonode 日志可能记录 FaceTec 响应

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/bioauth-flow-rpc/src/lib.rs:462`、`crates/bioauth-flow-rpc/src/lib.rs:570`、`crates/bioauth-flow-rpc/src/lib.rs:630`、`crates/robonode-server/src/logging_inspector.rs:10-26`、`crates/robonode-server/src/main.rs:98-102`。
- 描述：Bioauth 流程在 info 级别记录 AuthTicket；Robonode 在 trace 级别记录 FaceTec 原始响应，在 JSON 解析失败时以 error 级别记录响应体；Robonode 默认日志级别为 debug。
- 影响：AuthTicket 是 bearer 凭据，日志读取者可在首次提交前重放；FaceTec 响应可能含设备、会话、IP 等数据。
- 证据：日志语句与默认日志级别；FaceTec 响应夹具中的设备/会话字段。
- 验证方案：使用合成票据和带标记字段的 FaceTec mock 响应，检查 info/debug/trace/error 输出；不采集真实生物特征或生产凭据。
- 修复建议：移除 AuthTicket 的 info 日志或改为摘要/哈希；FaceTec 响应只在受控调试模式记录并脱敏；限制日志采集范围和留存周期。

## F-07：FaceTec 响应完整性依赖 TLS，仓库未强制 HTTPS 或响应签名

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/robonode-server/src/main.rs:13-30`、`crates/facetec-api-client/src/lib.rs:54-143`、`crates/robonode-server/src/logic/op_authenticate.rs:119-235`。
- 描述：Robonode 直接信任 FaceTec 响应中的成功标志、安全检查、数据库检索结果和匹配等级。仓库没有响应签名/MAC 校验，也未强制 FaceTec 基址使用 HTTPS；出站客户端无显式超时。
- 影响：若生产 FaceTec 地址被误配为明文或端点失陷，攻击者可能影响认证结果，使 Robonode 为匹配到的人签发 AuthTicket。正常 HTTPS 部署下，风险转化为对 FaceTec 与 TLS 的信任。
- 证据：客户端仅做 JSON 解析；Robonode 检查业务字段；配置从环境注入；无 HTTPS 强制逻辑。
- 验证方案：本地 HTTP/HTTPS mock 服务测试配置接受范围，并构造安全检查失败的响应；生产 URL 与证书链配置待部署确认。
- 修复建议：强制 HTTPS 并校验证书；使用 FaceTec 支持的响应签名/完整性机制；设置请求超时、响应大小上限与失败告警。

## F-08：密钥材料进入命令行、标准输出或环境注入路径

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/humanode-peer/src/cli/subcommand/bioauth/key/insert.rs:16-27`、`crates/humanode-peer/src/cli/subcommand/bioauth/key/insert.rs:55-67`、`crates/humanode-peer/src/cli/subcommand/evm/utils.rs:16-18`、`crates/robonode-keygen/src/main.rs:6-9`、`crates/robonode-server/src/main.rs:13-22`。
- 描述：Bioauth 密钥插入命令从命令行接收 SURI 并使用空口令路径；密钥创建/检查命令会输出助记词或种子字段；Ethereum 密钥命令把助记词和密钥写入标准输出；`robonode-keygen` 把签名密钥十六进制打印到标准输出；Robonode 从环境读取签名密钥。
- 影响：命令行参数可能进入 shell 历史、进程列表和日志；标准输出可能进入终端记录或容器日志；环境变量可能进入容器 inspect 或崩溃转储。
- 证据：代码显式传入空口令、使用 `--suri`、标准输出打印；帮助快照对 `--node-key` 给出类似命令行密钥暴露提示。
- 验证方案：隔离副本用合成助记词执行密钥命令，检查命令历史、进程参数、标准输出和容器日志；检查 keystore 与节点密钥文件权限。
- 修复建议：使用受保护的密钥文件、口令或 HSM；避免在命令行传递 SURI 和直接打印密钥；`robonode-keygen` 改为写入权限受限文件；Robonode 使用受保护的凭据管理服务；审查容器日志与进程环境权限。

## F-09：运行时保留无延时 `Sudo` 与 root 升级能力

- 严重性：中。
- 状态：代码确认；需部署确认。
- 位置：`crates/humanode-runtime/src/lib.rs:258-261`、`crates/humanode-runtime/src/lib.rs:307-308`、`crates/humanode-runtime/src/lib.rs:483-487`、`crates/humanode-runtime/src/lib.rs:849`。
- 描述：运行时 `BaseCallFilter = Everything`，包含 `pallet_sudo`，`OnSetCode` 使用默认实现，没有升级延时、审批或多重控制；root 可通过标准 root 调用修改存储和替换 runtime。
- 影响：生产 root 若为单签或权限过宽，失陷即可改变 validator 集合、桥接参数、链 ID 存储和运行时逻辑。仓库没有生产链规范或 root 治理配置。
- 证据：运行时包含 Sudo、`Everything` 过滤、默认 `OnSetCode`；开发链规范将 Sudo 设为预置账户。
- 验证方案：核对生产链规范的 root 账户、签名策略、升级提案和延时；在隔离链中测试 root 调用范围。
- 修复建议：生产环境使用受控多签/HSM 和升级延时；限制可由 root 任意修改的范围；建立升级审查与回滚流程；公开说明信任假设。
