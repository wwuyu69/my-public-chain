# 最终发现清单与详情

我在固定提交上逐项复核源码证据后，确认 20 条最终有效发现：6 条中危、14 条低危、0 条高危、0 条严重发现。所有条目均为“纯静态，受限未动态验证”。文件中源码路径均相对项目源码根目录。

## 汇总

| 编号 | 标题 | 严重性 | 模块 |
|---|---|---|---|
| F-01 | Mempool 脚本交易在基础校验前执行状态读取和手续费运算 | 中 | 交易/UTXO；脚本边界 |
| F-02 | 钱包静态加密工作因子和文件权限保护不足 | 中 | 钱包/密钥 |
| F-03 | P2P Hello 握手可重放已有节点身份 | 中 | P2P/同步 |
| F-04 | Discovery Neighbors 无上限扇出与任意目标 Ping | 中 | P2P/发现 |
| F-05 | 非回环 API 只有明文 HTTP，依赖外部 TLS | 中 | RPC/API；部署 |
| F-06 | 默认监控 Compose 暴露 Grafana 且使用弱默认密码 | 中 | 部署 |
| F-07 | P2PK/P2HMPK 的 groupByte 未做有符号输入校验 | 低 | 交易/UTXO；组索引 |
| F-08 | 钱包自动锁定状态缺少并发同步 | 低 | 钱包/密钥 |
| F-09 | 删除钱包接口通过查询参数接收密码 | 低 | 钱包/密钥 |
| F-10 | 调试配置日志包含 API key 明文 | 低 | 钱包/密钥；部署 |
| F-11 | 钱包解锁接口缺少失败尝试限速 | 低 | 钱包/密钥 |
| F-12 | RPC、钱包与 WebSocket 未显式限制来源 | 低（条件性） | RPC/API/WS |
| F-13 | 钱包访问参数缺少统一路径校验 | 低（条件性） | 钱包/密钥 |
| F-14 | `/metrics` 无 API key 且暴露连接对端 IP | 低 | RPC/API |
| F-15 | 高成本 RPC 端点缺少速率和并发配额 | 低 | RPC/API |
| F-16 | 钱包创建错误响应泄露 secretDir 路径 | 低 | RPC/API；钱包 |
| F-17 | GPU 挖矿 Compose 使用 privileged 和浮动镜像标签 | 低 | 部署 |
| F-18 | 无效区块以 WARN 输出完整十六进制，形成日志放大 | 低 | P2P/同步 |
| F-19 | 发布 Dockerfile 下载 JAR 缺少完整性校验和失败退出 | 低 | 部署 |
| F-20 | 单连接大帧缓冲和缺少分块超时 | 低 | P2P/同步 |

---

## F-01 Mempool 脚本交易在基础校验前执行状态读取和手续费运算

- **建议严重性**：中。
- **模块**：交易/UTXO；脚本边界。
- **文件与位置**：`flow/src/main/scala/org/alephium/flow/validation/TxValidation.scala` 的 `prepareScriptTxTemplate` 约 56-83 行、`prepareMempoolTxTemplate` 约 220-230 行、`checkStateless` 约 337-355 行、`checkGasBound` 约 613-625 行；`flow/src/main/scala/org/alephium/flow/core/FlowUtils.scala` 的 `convertFailedScriptTx` 约 621-630 行；`protocol/src/main/scala/org/alephium/protocol/model/Transaction.scala` 的 `gasFeeUnsafe` 约 57 行；`util/src/main/scala/org/alephium/util/U256.scala` 的 `mulUnsafe` 约 66-70 行。
- **根因**：脚本交易的预处理先读取输入输出并调用 `convertFailedScriptTx`，之后才调用 `checkStateless`。转换路径使用 `gasPrice * gasAmount`，但没有先执行 `checkGasBound`；输入数量、输出数量和重复输入检查也在之后进行。
- **攻击路径与前提**：对等节点完成握手后，在交易公告和请求流程中返回构造的交易模板。模板的入口脚本使用可支付标记并引用一个存在的同组 UTXO；攻击者可设置过大的 `gasPrice` 使 `U256.mulUnsafe` 的 256 位校验失败，也可用大量重复输入引用放大预处理开销。该路径不需要 API key，但需要进入节点请求交易的 P2P 会话。
- **静态证据链**：`prepareScriptTxTemplate` 先读取输入输出，再调用 `convertFailedScriptTx`，最后才执行 `checkStateless`；`convertFailedScriptTx` 在合并余额后调用 `txTemplate.gasFeeUnsafe`；`gasFeeUnsafe` 执行未检查的 `mulUnsafe`；`GasPrice` 反序列化没有上界校验。
- **验证状态**：纯静态，受限未动态验证。未启动节点、未执行 P2P 会话或单元测试，未确认 actor 恢复行为和实际资源消耗。
- **修复建议**：把 `checkGasBound`、输入/输出数量、重复输入和基础结构检查前置到状态读取和手续费运算之前；将手续费乘法改为受检运算，并将溢出作为无效交易处理；为脚本模板增加输入/输出数量与总大小上限；在 `convertFailedScriptTx` 中防御空输入。
- **误报排除说明**：区块完整验证路径会先执行基础检查，因此该顺序问题集中在 mempool 脚本交易预处理；这缩小了影响范围，但不影响 P2P 交易响应可到达该函数的事实。默认构建没有关闭断言，即使关闭断言，溢出结果也不会形成有效手续费路径。

## F-02 钱包静态加密工作因子和文件权限保护不足

- **建议严重性**：中。
- **模块**：钱包/密钥。
- **文件与位置**：`crypto/src/main/scala/org/alephium/crypto/AES.scala` 的 KDF 参数与 `initCipher` 约 32-39、65-80 行；`wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala` 的 `startSelfOnce` 约 414-419 行；`wallet/src/main/scala/org/alephium/wallet/storage/SecretStorage.scala` 的 `storeStateToFile` 约 390-405 行。
- **根因**：钱包文件使用 PBKDF2-HMAC-SHA256 和 10000 次迭代派生 256 位密钥；同时，秘密目录通过 `Files.createDirectories` 创建，钱包文件通过 `PrintWriter` 写入，没有显式设置为仅当前用户可读写，权限依赖进程默认 umask/ACL。
- **攻击路径与前提**：本机其他用户、备份获取者或文件泄露者读取加密钱包文件后，可对低熵密码进行离线猜测。权限宽松会扩大可读取密文的本地用户范围；在常见 POSIX 默认 umask 下目录和文件可能不是仅 owner 可访问。
- **静态证据链**：`iterationCount = 10000` 是固定常量；`SecretStorage.storeStateToFile` 直接创建或截断文件；源码中没有 `PosixFilePermissions`、Windows ACL 设置或权限复核。AES-GCM 使用 128 位认证标签，盐和 IV 使用安全随机源。
- **验证状态**：纯静态，受限未动态验证。未执行密码猜测、性能基准或文件权限检查；实际权限取决于部署平台和 umask。
- **修复建议**：提高 PBKDF2 工作因子并在钱包文件格式中保存可升级的 KDF 参数和版本；或采用 Argon2id/scrypt；在 POSIX 平台以 `0700` 创建目录、`0600` 创建文件，排除或隔离外部可读权限；使用临时文件加原子替换，并在打开已有钱包文件前检查权限。
- **误报排除说明**：加密算法本身使用 GCM 认证和随机盐/IV；如果部署环境已使用严格 ACL 或 `umask 077`，权限因素的影响会降低。该发现仍要求攻击者先取得钱包文件，不是远程直接读取明文私钥。

## F-03 P2P Hello 握手可重放已有节点身份

- **建议严重性**：中。
- **模块**：P2P/同步。
- **文件与位置**：`protocol/src/main/scala/org/alephium/protocol/message/Payload.scala` 的 `HandShakeSerding` 约 225-288 行；`flow/src/main/scala/org/alephium/flow/network/broker/BrokerHandler.scala` 的 `onHandshakeCompleted` 约 97-114 行；`flow/src/main/scala/org/alephium/flow/network/InterCliqueManager.scala` 的 `handleNewBroker` 与 `handleDoubleConnection` 约 579-716 行。
- **根因**：握手签名只覆盖 `brokerInfo.hash`，没有覆盖时间戳、客户端标识或连接相关随机挑战；校验只要求签名有效和时间戳大于零，没有新鲜度检查。`InterBrokerInfo` 也不包含地址，接收方用 TCP 对端地址重建地址。
- **攻击路径与前提**：攻击者先作为普通对等节点连接公开节点，取得其 `Hello` 和签名；随后从自己的源地址建立连接并重放该 `Hello`。节点接受同一 clique 和 broker 标识的另一条连接，随后按连接方向和标识顺序保留或替换现有连接。攻击者不需要节点私钥。
- **静态证据链**：`HandShakeSerding.unsafe` 对 `brokerInfo.hash.bytes` 签名；`validate` 只验证该哈希和 `timestamp > 0`；`onHandshakeCompleted` 使用来自 TCP 对端的地址重建 `BrokerInfo`；`handleDoubleConnection` 对相同 peer 标识执行替换或双方停止。
- **验证状态**：纯静态，受限未动态验证。未发送或重放握手，未确认节点实际保留/替换结果。
- **修复建议**：让签名覆盖客户端标识、时间戳和服务器发起的一次性挑战；增加时间窗口、挑战去重和连接上下文绑定；对重复身份采用明确的会话替换策略、速率限制和审计。
- **误报排除说明**：重放不足以伪造新的 PoW 区块或直接窃取资产，后续业务数据仍会验证；影响主要是身份冒充、连接替换、槽位占用和连接抖动。clique 标识属于可公开获取的材料，不构成会话级防重放凭证。

## F-04 Discovery Neighbors 无上限扇出与任意目标 Ping

- **建议严重性**：中。
- **模块**：P2P/发现。
- **文件与位置**：`protocol/src/main/scala/org/alephium/protocol/message/DiscoveryMessage.scala` 的 `Neighbors` 序列化与无签名载荷处理约 176-200、263-281 行；`flow/src/main/scala/org/alephium/flow/network/DiscoveryServer.scala` 的 `handlePayload` 约 268-289 行；`flow/src/main/scala/org/alephium/flow/network/DiscoveryServerState.scala` 的 `tryPing`、`ping`、`withNewSession` 约 325-343、401-408 行；`flow/src/main/scala/org/alephium/flow/network/udp/UdpServer.scala` 约 37-65、126-149 行。
- **根因**：`Neighbors.peers` 使用无长度上限的数组反序列化；无发送方 clique 的载荷只要求零签名。处理逻辑遍历全部条目，对未知节点调用 `tryPing`，`ping` 使用条目内的任意地址作为目标。UDP 入站限速按数据包计数，没有按展开出的 Ping 数量计费。
- **攻击路径与前提**：攻击者伪造 UDP 源地址并发送包含大量邻居的发现包。每个邻居使用随机标识、合法 broker 编号和任意目标地址；节点对未知条目向这些目标发送 Ping，形成扇出和反射，也能被用来向内部地址或第三方发送轻量 UDP。源地址伪造能力和每个数据包的实际大小决定放大效果。
- **静态证据链**：`Neighbors` 使用通用数组编码，没有显式元素上限；发送方 clique 为 `None` 时只接受零签名；`handlePayload` 直接遍历全部邻居；`ping` 只检查可达性缓存，没有对目标范围或展开数量做单独限制；会话集合有容量上限，但缓存淘汰不会停止遍历。
- **验证状态**：纯静态，受限未动态验证。未发送 UDP 载荷，未量化单包实际扇出和网络栈限制。
- **修复建议**：给 `Neighbors` 设置严格元素上限；限制单个数据包触发的未知节点 Ping 数；排除回环、链路本地、组播和未配置的私网目标；对邻居告知实行来源验证、退避和出站全局预算；增加单包处理预算。
- **误报排除说明**：UDP 报文受操作系统最大长度限制，服务端有每源和全局包限速；这些控制降低了无限放大能力，但没有消除单包多目标展开的结构。

## F-05 非回环 API 只有明文 HTTP，依赖外部 TLS

- **建议严重性**：中（条件性）。
- **模块**：RPC/API；部署。
- **文件与位置**：`http/src/main/scala/org/alephium/http/HttpService.scala` 的 `HttpServer` 创建约 29-55 行；`app/src/main/scala/org/alephium/app/Server.scala` 的 HTTP 选项约 70-90 行；`app/src/main/scala/org/alephium/app/ApiConfig.scala` 的监听地址配置约 62-89 行；`app/src/main/scala/org/alephium/app/RestServer.scala` 的 API key 校验入口约 163-201 行。
- **根因**：项目只创建明文 `HttpServer`，没有监听层 TLS、证书配置或针对非回环 API 的强制保护。API key 通过请求头传输，钱包解锁密码和助记词响应通过 JSON 传输。
- **攻击路径与前提**：运营者把 API 直接暴露在非回环网络且未部署 TLS 终止时，路径上的被动攻击者可读取 API key、钱包密码、转账请求和助记词响应，并可能篡改响应。API key 与钱包密码校验只在通道建立后生效。
- **静态证据链**：`HttpService` 使用 `createHttpServer`，没有 SSL 配置；`Server` 的 HTTP 选项只设置表单大小和 WebSocket 大小；`ApiConfig` 接受非回环地址，但只检查 API key 非空，不要求 TLS。
- **验证状态**：纯静态，受限未动态验证。未启动 HTTP 服务，未检查实际反向代理配置；回环部署或正确配置的外部 TLS 终止可缓解该风险。
- **修复建议**：为管理 API 增加原生 HTTPS 配置，或在启动时阻止非回环且没有受信任 TLS 终止标记的部署；在文档中明确要求 TLS 代理；钱包 API 默认只允许回环，外部访问使用独立认证和传输保护。
- **误报排除说明**：TLS 可能由基础设施终止，项目源码未展示实际部署方式；默认模板绑定回环，因此该条件只在直接暴露非回环 API 时成立。

## F-06 默认监控 Compose 暴露 Grafana 且使用弱默认密码

- **建议严重性**：中（部署条件）。
- **模块**：部署。
- **文件与位置**：`docker/docker-compose.yml` 约 36-47 行；`docker/grafana/config.monitoring` 第 1 行。
- **根因**：默认监控 Compose 把 Grafana 的 3000 端口发布在全部主机接口，同时通过仓库内环境文件设置固定弱默认管理员密码；Grafana 镜像标签为 `grafana/grafana:7.2.1`。
- **攻击路径与前提**：运营者启动监控 Compose 且主机 3000 端口可被外部访问时，攻击者可使用环境文件中的公开默认管理员凭据登录 Grafana，查看监控数据和修改监控配置。Prometheus 抓取节点指标，Grafana 可访问这些数据，但 Prometheus 端口没有直接映射到主机。
- **静态证据链**：Compose 的端口映射未绑定回环地址；Grafana 环境文件把管理员密码设置为固定值；配置同时关闭了用户注册，但不影响默认密码登录。
- **验证状态**：纯静态，受限未动态验证。未启动 Docker、未登录 Grafana、未核对主机防火墙或覆盖配置。
- **修复建议**：默认改为仅绑定回环地址；移除硬编码管理员密码，要求部署时提供密钥；更新并固定 Grafana 镜像版本；把监控栈改为明确启用的独立服务并限制网络访问。
- **误报排除说明**：该 Compose 是独立监控栈，不是节点核心账户或钱包凭据；若未启动监控栈或外层网络已限制访问，实际风险降低。该发现不依赖任何未验证的 Grafana 漏洞。

## F-07 P2PK/P2HMPK 的 groupByte 未做有符号输入校验

- **建议严重性**：低。
- **模块**：交易/UTXO；组索引。
- **文件与位置**：`protocol/src/main/scala/org/alephium/protocol/vm/LockupScript.scala` 的 `GroupedAsset.groupIndex` 约 158-167 行、`P2PK.serde` 约 245-250 行、`P2HMPK.serde` 约 328-333 行；`protocol/src/main/scala/org/alephium/protocol/model/GroupIndex.scala` 的 `unsafe` 约 44-46 行；`protocol/src/main/scala/org/alephium/protocol/model/UnsignedTransaction.scala` 的 `toGroup` 约 63-75 行；`flow/src/main/scala/org/alephium/flow/network/interclique/BrokerHandler.scala` 的 `handleTxsResponse` 约 249-283 行。
- **根因**：`groupByte` 是有符号 `Byte`，`groupByte % config.groups` 对负数仍为负；`GroupIndex.unsafe` 使用断言保证索引合法。P2PK/P2HMPK 的序列化只读取该字节，没有检查其非负、位于配置组数范围或规范一致。
- **攻击路径与前提**：对等节点发送包含 P2PK 或 P2HMPK 输出的交易模板，把组字节设为负值。交易响应处理在入池前调用 `chainIndexOpt`，进入 `UnsignedTransaction.toGroup` 和组索引计算，触发断言异常。P2PK 和 P2HMPK 在 Danube 之后作为合法输出类型启用。
- **静态证据链**：`P2PK.serde` 和 `P2HMPK.serde` 没有组字节校验；`GroupIndex.validate` 要求索引位于配置范围内；`handleTxsResponse` 在交易入池前遍历检查 `chainIndexOpt`；`GroupIndex.unsafe` 失败会抛出断言异常。
- **验证状态**：纯静态，受限未动态验证。未构造 P2P 会话，未确认具体 actor 的恢复行为。
- **修复建议**：在 P2PK/P2HMPK 反序列化和构造入口校验组字节必须属于当前组配置；按无符号值计算并检查余数；把组索引的断言改为返回校验错误；补充负值、边界值和越界组号测试。
- **误报排除说明**：通过钱包地址文本传入负数未必可行，但区块/交易二进制格式直接包含该字节，P2P 交易模板不经过地址解析。当前证据支持未捕获异常与处理中断，未显示无效组输出会被接受或资产会被增发。

## F-08 钱包自动锁定状态缺少并发同步

- **建议严重性**：低。
- **模块**：钱包/密钥。
- **文件与位置**：`wallet/src/main/scala/org/alephium/wallet/storage/SecretStorage.scala` 的 `Impl` 约 192-213 行、`isLocked` 约 224 行、`getState` 约 304 行；`wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala` 的自动锁定定时任务约 360-388 行。
- **根因**：解锁状态使用普通可变字段保存，自动锁定定时器线程和 API 请求线程并发读写同一字段，字段没有 `volatile` 或统一锁保护。定时器和请求线程之间没有稳定的 happens-before 关系。
- **攻击路径与前提**：在自动锁定超时附近并发调用解锁、签名、转账或地址派生接口。可能出现解锁写入与定时锁定交错、锁定结果对后续线程不可见或派生状态竞态。攻击者需要已能调用相应钱包接口。
- **静态证据链**：`lock` 直接写入空状态，`unlock` 写入解锁状态，`isLocked`/`getState` 读取同一字段；这些方法没有同步块；外层钱包存储映射的同步不覆盖该状态字段。
- **验证状态**：纯静态，受限未动态验证。未进行并发测试或内存模型观测。
- **修复建议**：使用单一锁或原子引用统一读写解锁状态；对“检查锁定状态并执行签名/转账”做原子临界区；自动锁定和请求操作使用同一锁并复核状态；增加并发测试。
- **误报排除说明**：引用读写通常是原子的，且自动锁定不是主密码认证；但缺少同步造成的可见性和并发交错属于真实语义问题，尚不足以证明一定能伪造签名。

## F-09 删除钱包接口通过查询参数接收密码

- **建议严重性**：低。
- **模块**：钱包/密钥。
- **文件与位置**：`wallet/src/main/scala/org/alephium/wallet/api/WalletEndpoints.scala` 的 `deleteWallet` 约 91-94 行；`wallet/src/main/scala/org/alephium/wallet/web/WalletEndpointsLogic.scala` 的 `deleteWalletLogic` 约 81-85 行。
- **根因**：删除钱包接口把密码放在 URL 查询串中，而不是请求体或敏感的认证输入；密码可能进入 HTTP 访问日志、反向代理日志、浏览器历史和监控采集。
- **攻击路径与前提**：能读取节点、代理或网关访问日志，或浏览器历史的攻击者；需要调用删除钱包接口或诱导合法用户使用带密码的 URL。API key 与钱包密码仍分别校验。
- **静态证据链**：接口定义使用 `query[String]("password")`，没有对查询参数做脱敏或改为请求体。
- **验证状态**：纯静态，受限未动态验证。未检查具体反向代理或容器日志配置。
- **修复建议**：改为请求体或独立的敏感认证输入，避免密码进入 URL；在访问日志层统一脱敏；增加二次确认和速率限制。
- **误报排除说明**：接口仍要求正确密码和 API key，风险集中在秘密被基础设施日志记录，不是直接绕过删除校验。

## F-10 调试配置日志包含 API key 明文

- **建议严重性**：低。
- **模块**：钱包/密钥；部署。
- **文件与位置**：`app/src/main/scala/org/alephium/app/Boot.scala` 的 `logConfig` 约 123-132 行；`app/src/main/scala/org/alephium/app/ApiConfig.scala` 的 `apiKeys` 配置约 41-50、62-89 行；`flow/src/main/resources/system_prod.conf.tmpl` 的 `alephium.api.api-key` 约 136-139 行；`flow/src/main/resources/logback.xml` 和 `wallet/src/main/resources/logback.xml`。
- **根因**：启动时 debug 级别渲染包含 `alephium.api.api-key` 的整段 `alephium` 配置，只排除了 `alephium.genesis`。文件日志阈值可能过滤 debug 消息，但开启 debug 或使用包含 debug appender 的日志配置后，API key 会进入明文日志。
- **攻击路径与前提**：节点启用 debug 日志级别，且攻击者能读取日志文件、日志聚合或备份。取得 API key 后可访问受保护的 REST/钱包端点。
- **静态证据链**：`Boot.logConfig` 渲染 `typesafeConfig.withOnlyPath("alephium").withoutPath("alephium.genesis")`；`ApiConfig` 的 `apiKey` 字段保存 key；配置文件提供 API key 配置项；节点和钱包各有一份 logback 配置，打包时生效的那一份需要运行确认。
- **验证状态**：纯静态，受限未动态验证；默认日志级别下是否写出 key 未确认。
- **修复建议**：启动日志只输出白名单筛选后的非敏感字段，绝不渲染 API key、密码、令牌或密钥路径；在日志框架层增加脱敏；把配置导出限制在显式诊断模式。
- **误报排除说明**：默认情况下 debug 可能被文件 appender 过滤；但源码在 debug 级别构造包含秘密的字符串，属于明确的秘密处理缺口。该条依赖 debug 配置，保持低危。

## F-11 钱包解锁接口缺少失败尝试限速

- **建议严重性**：低。
- **模块**：钱包/密钥。
- **文件与位置**：`wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala` 的 `unlockWallet` 约 479-486 行；`wallet/src/main/scala/org/alephium/wallet/web/WalletEndpointsLogic.scala` 的 `unlockWalletLogic` 约 73-79 行；`wallet/src/main/scala/org/alephium/wallet/web/WalletServer.scala` 的路由注册约 49-69 行。
- **根因**：解锁入口直接调用 `SecretStorage.unlock`，没有按钱包、来源地址或时间窗口统计失败次数，也没有退避或临时冻结。
- **攻击路径与前提**：钱包 API 可达时，持有 API key 的远程客户端或本地无 key 回环客户端可以反复猜测密码。每次尝试仍需通过 API key 并承担 PBKDF2 成本；与低迭代参数叠加时效率更高。
- **静态证据链**：接口定义和钱包服务都没有失败尝试计数或退避代码；自动锁定计时与失败次数控制分离。
- **验证状态**：纯静态，受限未动态验证。未进行密码猜测或压力测试，未检查部署层反向代理限速。
- **修复建议**：按钱包和来源实现失败次数限制与指数退避，成功时清零，达到阈值时临时冻结并记录脱敏审计事件；提升 KDF 成本。
- **误报排除说明**：默认钱包接口绑定回环地址，远端还需要额外暴露和 API key；该项属于防御纵深缺口。

## F-12 RPC、钱包与 WebSocket 未显式限制来源

- **建议严重性**：低（条件性）。
- **模块**：RPC/API/WS。
- **文件与位置**：`app/src/main/scala/org/alephium/app/RestServer.scala` 的 CORS 约 163-201 行；`wallet/src/main/scala/org/alephium/wallet/WalletApp.scala` 的 CORS 约 78-108 行；`app/src/main/scala/org/alephium/app/ws/WsServer.scala` 的握手约 86-111 行；`app/src/main/scala/org/alephium/app/ApiConfig.scala` 约 62-89 行。
- **根因**：两个 HTTP 服务都使用 `CorsHandler.create()`，配置了多种方法、通配请求头和 credentials，但没有显式配置允许的 origin 或 origin validator；WebSocket 握手依赖 API key 和连接数限制，没有读取或校验 `Origin`。回环默认接口可以没有 API key。
- **攻击路径与前提**：用户浏览器访问恶意页面，页面跨域访问回环 REST 或 WebSocket。API key 为空时，可读取钱包状态并在钱包已解锁时尝试转账；WebSocket 可被跨站打开并占用订阅和连接资源。API key 非空时需要知道 key；WebSocket 默认关闭。
- **静态证据链**：源码没有设置允许来源白名单；WebSocket 只读取 `X-API-KEY` 并检查连接数，没有 `Origin` 检查；API 配置仅对非回环地址强制要求 key。
- **验证状态**：纯静态，受限未动态验证；Vert.x 默认 origin 行为和浏览器私网访问策略未确认。WebSocket 缺少显式 Origin 校验是源码事实，但 CORS 是否默认放行仍取决于依赖行为。
- **修复建议**：显式配置允许来源或可信来源白名单，避免通配请求头与 credentials 的组合；钱包服务限制本机 UI 来源；WebSocket 握手校验 Origin，并使用短期一次性令牌；默认关闭未使用的本地钱包或 WS 入口。
- **误报排除说明**：如果 Vert.x 默认策略禁止跨域，CORS 部分的实际风险会低于描述；当前确认的是项目未显式锁定策略。WebSocket 只在启用且没有 API key 时具有跨站访问面，未发现通过 WS 直接转账的路径。

## F-13 钱包访问参数缺少统一路径校验

- **建议严重性**：低（条件性）。
- **模块**：钱包/密钥。
- **文件与位置**：`wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala` 的 `withWalletM` 约 1007-1021 行、`buildWalletFile` 约 1162-1168 行；`wallet/src/main/scala/org/alephium/wallet/web/WalletServer.scala` 约 49-69 行；`wallet/src/main/scala/org/alephium/wallet/api/WalletEndpoints.scala` 的路径参数约 41-44 行及解锁、读取、删除、回显接口约 75-170 行。
- **根因**：钱包名只在创建时通过白名单正则校验；已有钱包的加载、解锁、查询、删除、回显助记词等路径直接把原始参数拼到 `secretDir` 后，通过 `new File(s"$secretDir/$wallet")` 读取。`withWalletM` 没有重新校验或规范化路径。
- **攻击路径与前提**：回环钱包接口或持有 API key 的远程接口可接收钱包路径参数；若 HTTP 路由层保留编码后的路径分隔符，参数可能解析到秘密目录之外的另一个钱包文件，随后触发加载、枚举、解锁尝试或删除。创建仍受校验，删除仍需密码。
- **静态证据链**：创建入口调用 `buildWalletFile`；其他入口最终调用 `withWalletM` 并直接构造文件路径；路由路径参数没有额外正则约束；项目测试未覆盖编码分隔符或路径穿越。
- **验证状态**：纯静态，受限未动态验证。未确认 Tapir/Vert.x 对编码斜杠、反斜杠和点段的解码、分段行为。
- **修复建议**：在所有钱包访问入口复用钱包名白名单；使用 `Path.resolve`、`normalize` 和父目录一致性检查；不接受路径分隔符、点段、空名和符号链接逃逸；接口层和服务层双重校验。
- **误报排除说明**：创建路径有正则保护，破坏性操作仍需密码，尚不足以据此断言可远程读取明文助记词；该条件成立取决于路由层的路径解码行为。

## F-14 `/metrics` 无 API key 且暴露连接对端 IP

- **建议严重性**：低。
- **模块**：RPC/API。
- **文件与位置**：`api/src/main/scala/org/alephium/api/endpoints/UtilsEndpoints.scala` 的 `metrics` 约 58-62 行；`app/src/main/scala/org/alephium/app/EndpointsLogic.scala` 的 `metricsLogic` 约 889-907 行；`flow/src/main/scala/org/alephium/flow/network/broker/ConnectionHandler.scala` 的计数组件约 85-105、129-130、260-261 行。
- **根因**：`/metrics` 使用无 API key 的端点定义，并导出默认 Prometheus registry。P2P 连接计数器把对端地址放入 `remote_address` 标签。
- **攻击路径与前提**：能连接 REST 端口的客户端访问 `/metrics`；非回环部署配置 API key 后该路由仍开放。攻击者可获得对端地址、连接计数、版本和同步运行信息，用于拓扑绘制和目标选择。
- **静态证据链**：`metrics` 使用 `baseEndpointWithoutApiKey`；`metricsLogic` 返回完整默认 registry；连接计数器使用对端地址标签。
- **验证状态**：纯静态，受限未动态验证。未请求指标端点，未确认所有标签的实际输出。
- **修复建议**：给 `/metrics` 增加独立鉴权或只绑定到受保护管理端口；移除或哈希高基数地址标签；限制访问网络和响应大小。
- **误报排除说明**：对端地址在公共 P2P 网络并非完全秘密，指标端点通常也向监控系统开放；该问题是受保护 API 之外的鉴权缺口，不是资金风险。

## F-15 高成本 RPC 端点缺少速率和并发配额

- **建议严重性**：低。
- **模块**：RPC/API。
- **文件与位置**：`app/src/main/scala/org/alephium/app/RestServer.scala` 的路由与启动约 163-201 行；`http/src/main/scala/org/alephium/http/ServerOptions.scala` 约 25-47 行；`app/src/main/scala/org/alephium/app/EndpointsLogic.scala` 的 `testContractLogic` 约 737-747 行、`compileProjectLogic` 约 684-686 行、`checkHashIndexingLogic` 约 700-703 行；`app/src/main/scala/org/alephium/app/BlocksExporter.scala` 约 42-66 行。
- **根因**：P2P 和 WebSocket 都有速率限制，但 REST 路由没有统一的请求速率、并发数或单端点成本配额。合约测试每次创建临时 RocksDB 并执行 VM，编译、索引检查和区块导出也可能消耗大量 CPU、内存或磁盘。
- **攻击路径与前提**：持有 API key 的客户端或回环 API 调用者重复调用高成本端点，占用 API 调度线程、临时磁盘或导出文件。非回环远程场景需要 key；本地场景可直接触发。
- **静态证据链**：`RestServer` 按路由注册，没有 HTTP 限速器；`ServerOptions` 只装配解码失败和可选指标拦截器；`testContractLogic` 每次创建并销毁临时 `BlockFlow` 和存储。
- **验证状态**：纯静态，受限未动态验证。未测量单请求成本或并发表现，未检查部署层网关限速。
- **修复建议**：按 key、来源和路由增加速率、并发和队列配额；限制编译代码和请求体大小；把重计算和 RocksDB 操作放入有界工作池；对导出和索引操作限制频率和大小并返回 429/503。
- **误报排除说明**：API key 和非回环默认回环绑定限制了匿名远程访问；该问题是认证后的资源滥用面。实际网关限速会降低外部影响。

## F-16 钱包创建错误响应泄露 secretDir 路径

- **建议严重性**：低。
- **模块**：RPC/API；钱包。
- **文件与位置**：`wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala` 的 `CannotCreateEncryptedFile` 约 155-157 行、`createOrRestoreWallet` 约 429-441 行；`wallet/src/main/scala/org/alephium/wallet/web/WalletServer.scala` 的 `toApiError` 约 96-99 行；`wallet/src/main/scala/org/alephium/wallet/web/WalletEndpointsLogic.scala` 约 38-53 行。
- **根因**：`CannotCreateEncryptedFile` 的消息直接插入配置的 `secretDir` 路径；创建钱包时任何 `SecretStorage.create` 失败都会映射到该错误并返回给 API 客户端。
- **攻击路径与前提**：API 客户端以已存在的钱包名等条件调用创建接口，读取返回的错误详情；本地无 key 回环调用者也可以直接触发。路径泄露可帮助后续文件系统相关攻击。
- **静态证据链**：错误消息包含 `$directory`；创建流程把存储错误统一映射到该错误；钱包错误转换返回 `BadRequest(walletError.message)`。
- **验证状态**：纯静态，受限未动态验证。未发起重复钱包创建请求，未确认不同平台的错误文本。
- **修复建议**：API 错误只返回固定错误码和无路径短消息；详细错误写入受控日志并脱敏；将文件系统错误分类为已存在、权限或存储不可用等状态。
- **误报排除说明**：该问题需要调用钱包创建接口，泄露的是目录路径而非密钥材料，本身不授予文件访问或钱包操作权限。

## F-17 GPU 挖矿 Compose 使用 privileged 和浮动镜像标签

- **建议严重性**：低。
- **模块**：部署。
- **文件与位置**：`docker/docker-compose.gpu-miner.yml` 约 2-18 行。
- **根因**：GPU 挖矿服务以 `privileged: true` 运行，并引用浮动 `latest` 镜像。GPU 设备访问已经通过 NVIDIA 运行时和设备预留声明，privileged 权限高于设备访问所需。
- **攻击路径与前提**：运营者启动该可选 Compose 并拉取被替换或受污染的 `latest` 镜像时，容器进程可访问宿主设备、内核接口和挂载空间，安全事件影响会扩大。需要主动使用该文件。
- **静态证据链**：Compose 明确写有 `privileged: true` 和 `image: alephium/gpu-miner:latest`，没有能力裁剪、只读根文件系统或镜像 digest。
- **验证状态**：纯静态，受限未动态验证。未启动容器，未确认 NVIDIA 运行时是否确实要求 privileged。
- **修复建议**：移除 privileged，仅保留所需设备与环境；固定镜像 digest/版本；使用只读文件系统、最小 capabilities 和非 root 用户；验证镜像来源。
- **误报排除说明**：这是可选部署文件，不影响默认节点启动；如果 NVIDIA 驱动环境需要一个额外权限，也应通过最小权限和隔离主机来限制影响。

## F-18 无效区块以 WARN 输出完整十六进制，形成日志放大

- **建议严重性**：低（主网 PoW 成本高；低难度网络更明显）。
- **模块**：P2P/同步。
- **文件与位置**：`flow/src/main/scala/org/alephium/flow/handler/ChainHandler.scala` 的 `handleIOError` 约 135-147 行、`handleInvalidData` 约 149-163 行；`flow/src/main/scala/org/alephium/flow/network/broker/BrokerHandler.scala` 的 `validateFlowData` 约 401-420 行。
- **根因**：错误路径把完整区块序列化成十六进制并写入 warning 日志；序列化和字符串构造发生在日志调用前。P2P 预检只要求最小 PoW 和依赖长度，不要求交易与默克尔验证通过。
- **攻击路径与前提**：对等节点构造满足最小工作量目标、依赖长度和链索引，但交易体或默克尔根无效的大区块，使验证失败后输出完整日志。主网最低目标需要较高算力，低难度网络更容易触发。大块同时消耗内存、CPU 和日志磁盘。
- **静态证据链**：`ChainHandler` 先 `serialize(data)` 和 `Hex.toHexString`，再拼接日志；`validateFlowData` 不限制区块体大小或日志长度；INFO/ERR appender 会接收 WARN。
- **验证状态**：纯静态，受限未动态验证。未构造 PoW 区块，未测量日志大小和磁盘写入。
- **修复建议**：错误日志只输出区块哈希、长度和错误状态，限制单条日志长度并采样；对无效区块增加来源限速；在预检阶段限制区块体大小。
- **误报排除说明**：PoW 和日志轮转限制了最终影响，尤其主网成本较高；该问题是可被放大的错误日志路径。

## F-19 发布 Dockerfile 下载 JAR 缺少完整性校验和失败退出

- **建议严重性**：低。
- **模块**：部署。
- **文件与位置**：`docker/release/Dockerfile.release` 约 3-5 行；`docker/release/Dockerfile.release.adoptjdk` 约 3-5 行；`docker/release/Dockerfile.tools.release` 约 3-5 行。
- **根因**：镜像构建通过 `curl -L --proto "=https"` 下载发布 JAR，没有启用失败退出，也没有 SHA-256 或其他完整性校验。404、错误资产或异常响应可能以成功状态继续；发布资产被替换时也不会被发现。
- **攻击路径与前提**：构建阶段访问发布 URL，发布账户、发布资产或 TLS 信任链被破坏，或构建参数指向不存在资产。构建出的镜像会包含非预期 JAR。
- **静态证据链**：三个 Dockerfile 都执行 curl 下载并直接继续构建，没有 `-f/--fail`、校验文件或签名验证。
- **验证状态**：纯静态，受限未动态验证。未执行 Docker 构建或下载发布资产。
- **修复建议**：固定版本和 SHA-256，下载后验证校验和或发布签名；curl 使用失败退出选项；基础镜像固定 digest；缺少完整性元数据时停止构建。
- **误报排除说明**：该路径只在构建发布镜像时执行，不影响已部署节点；HTTPS 提供传输保护，但不保证制品不可替换，缺少失败退出还会掩盖 HTTP 错误。

## F-20 单连接大帧缓冲和缺少分块超时

- **建议严重性**：低。
- **模块**：P2P/同步。
- **文件与位置**：`flow/src/main/scala/org/alephium/flow/network/broker/ConnectionHandler.scala` 的 `maxBufferCapacity` 与缓冲逻辑约 49-72、267-283 行；`flow/src/main/resources/system_prod.conf.tmpl` 的 `connection-buffer-capacity-in-byte` 约 63-65 行；`flow/src/main/scala/org/alephium/flow/network/TcpController.scala` 约 74-137 行。
- **根因**：连接缓冲上限使用默认约 100 MB 的配置值；完整帧到达前只按总缓冲容量限制，没有单连接未完成帧的时间、字节进度或分块超时。未完成的大帧会占用缓冲，期间对端难以及时处理 Ping/Pong。
- **攻击路径与前提**：恶意对等节点完成握手后发送声明大长度的帧头并缓慢发送数据，使节点持续持有大缓冲；多个源地址可叠加。需要实际发送字节才能扩大内存，每个 IP 和全局入站连接数有限。
- **静态证据链**：`maxBufferCapacity` 来自连接缓冲配置；`bufferInMessage` 只在超过总容量时关闭；缺少入站读取的超时设置；生产模板配置约 100 MB。
- **验证状态**：纯静态，受限未动态验证。未发送慢帧，未检查实际连接数、堆容量或 TCP 超时行为。
- **修复建议**：降低未完成帧缓冲上限或按消息类型限制；增加进度超时和最小吞吐要求；对大块同步采用分片或流式处理；全局限制未完成帧占用并监控。
- **误报排除说明**：大缓冲可用于合法的大块同步，攻击者需要实际带宽，连接数也有上限；该问题是资源上限设计约束，不是已证实的单包内存耗尽。
