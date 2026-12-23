# 修复建议

我建议按以下优先级安排修复，并在隔离环境执行相应回归验证。

## 优先处理

### 1. 将交易基础校验前置（F-01）

- 在任何状态读取、余额合并和失败交易转换前执行版本、网络、输入输出数量、重复输入、gas 上限和手续费范围检查。
- 将手续费计算改为受检乘法，溢出直接映射为交易无效。
- 为脚本交易模板增加输入/输出数量和总序列化大小上限，并在失败路径防御空输入。
- 对 mempool 和区块验证复用同一基础校验顺序。

### 2. 加强钱包静态保护（F-02、F-08、F-11、F-13、F-16）

- 提高 PBKDF2 工作因子并支持版本化迁移，或改用 Argon2id/scrypt；在文件中保存 KDF 算法、参数和版本。
- POSIX 环境显式使用 `0700` 目录和 `0600` 文件权限，打开已有文件时复核权限，使用临时文件加原子替换。
- 所有钱包接口统一校验钱包名，使用规范化和父目录一致性检查；错误响应不返回 `secretDir` 路径。
- 为解锁入口增加按钱包和来源的失败限速、退避与审计。
- 对钱包解锁状态使用统一锁或原子引用，将状态检查与签名/转账操作放进同一临界区。

### 3. 修复 P2P 会话身份和发现面（F-03、F-04、F-18、F-20）

- 在 Hello 握手中加入服务器随机挑战、时间戳窗口，并让签名覆盖客户端标识、时间戳和挑战。
- 对重复身份实施明确的会话替换规则和速率限制，记录脱敏审计事件。
- 限制 Discovery 邻居列表大小和单包 Ping 扇出，排除回环、链路本地、组播和未配置私网目标。
- 降低单连接未完成帧缓冲，增加进度超时和最小吞吐要求。
- 错误日志只记录区块哈希、长度和错误状态，不输出完整十六进制；对无效区块增加来源限速。

### 4. 收紧网络和监控默认值（F-05、F-06、F-12、F-14、F-15、F-17）

- 对非回环 API 强制要求 TLS 终止或明确阻断不安全暴露；钱包 API 默认只监听回环。
- 把监控 Compose 改为仅绑定回环、要求部署时提供强密码，并更新及固定 Grafana 镜像版本。
- 显式配置 CORS origin 白名单；WebSocket 握手校验 Origin，并默认关闭未使用的 WS 和本地钱包入口。
- 为 `/metrics` 增加独立鉴权或受保护端口，移除或散列对端地址标签。
- 为合约测试、编译、导出和索引检查等高成本端点增加速率、并发、队列和大小配额。
- 为 P2P 和 RPC 统一配置可观测的连接数、消息大小和资源上限。

### 5. 收紧次级秘密与构建链（F-07、F-09、F-10、F-19）

- 在 P2PK/P2HMPK 的序列化和构造入口校验组字节范围，避免负值进入组索引断言。
- 删除钱包接口改为请求体或独立认证输入，不在 URL 中传递密码。
- 启动日志只输出白名单筛出的非敏感配置字段，增加日志脱敏。
- 发布 Dockerfile 固定版本和 SHA-256，下载后验证校验和或发布签名，并启用 curl 失败退出；基础镜像固定 digest。
- GPU 挖矿 Compose 移除不必要的 privileged 权限，固定镜像版本或 digest，限制设备、能力和文件系统权限。

## 验证与回归

- 为 mempool、区块验证和钱包服务补充异常输入、边界值、并发和失败路径测试。
- 为 P2P 握手、重复身份、邻居列表、UDP 限速和大型帧补充隔离网络测试。
- 为 HTTP 路由补充鉴权、CORS、指标、错误响应脱敏和配额测试。
- 为容器部署补充默认端口、默认凭据、只读权限和镜像完整性检查。
- 任何动态测试先在隔离环境执行，再更新验证状态；未运行的步骤继续标记为未执行。

## 修复优先级与文件定位

| 发现编号 | 主要修复方向 | 关键源码位置 |
|---|---|---|
| F-01 | 校验顺序与受检手续费 | `flow/src/main/scala/org/alephium/flow/validation/TxValidation.scala`、`flow/src/main/scala/org/alephium/flow/core/FlowUtils.scala` |
| F-02 | KDF 与文件权限 | `crypto/src/main/scala/org/alephium/crypto/AES.scala`、`wallet/src/main/scala/org/alephium/wallet/storage/SecretStorage.scala` |
| F-03 | 握手新鲜度和签名绑定 | `protocol/src/main/scala/org/alephium/protocol/message/Payload.scala`、`flow/src/main/scala/org/alephium/flow/network/InterCliqueManager.scala` |
| F-04 | 邻居列表与 Ping 扇出限制 | `protocol/src/main/scala/org/alephium/protocol/message/DiscoveryMessage.scala`、`flow/src/main/scala/org/alephium/flow/network/DiscoveryServer.scala` |
| F-05 | TLS 与监听约束 | `http/src/main/scala/org/alephium/http/HttpService.scala`、`app/src/main/scala/org/alephium/app/ApiConfig.scala` |
| F-06 | 监控默认值和端口 | `docker/docker-compose.yml`、`docker/grafana/config.monitoring` |
| F-07 | 组字节校验 | `protocol/src/main/scala/org/alephium/protocol/vm/LockupScript.scala`、`protocol/src/main/scala/org/alephium/protocol/model/GroupIndex.scala` |
| F-08 | 解锁状态并发同步 | `wallet/src/main/scala/org/alephium/wallet/storage/SecretStorage.scala` |
| F-09 | 删除钱包凭据传递 | `wallet/src/main/scala/org/alephium/wallet/api/WalletEndpoints.scala` |
| F-10 | 日志脱敏 | `app/src/main/scala/org/alephium/app/Boot.scala` |
| F-11 | 解锁失败限速 | `wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala` |
| F-12 | 浏览器来源策略 | `app/src/main/scala/org/alephium/app/RestServer.scala`、`wallet/src/main/scala/org/alephium/wallet/WalletApp.scala` |
| F-13 | 钱包名规范化 | `wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala` |
| F-14 | 指标鉴权和标签脱敏 | `api/src/main/scala/org/alephium/api/endpoints/UtilsEndpoints.scala`、`flow/src/main/scala/org/alephium/flow/network/broker/ConnectionHandler.scala` |
| F-15 | RPC 配额 | `app/src/main/scala/org/alephium/app/RestServer.scala`、`http/src/main/scala/org/alephium/http/ServerOptions.scala` |
| F-16 | 错误信息脱敏 | `wallet/src/main/scala/org/alephium/wallet/service/WalletService.scala`、`wallet/src/main/scala/org/alephium/wallet/web/WalletServer.scala` |
| F-17 | 容器最小权限 | `docker/docker-compose.gpu-miner.yml` |
| F-18 | 区块错误日志限长 | `flow/src/main/scala/org/alephium/flow/handler/ChainHandler.scala` |
| F-19 | 发布制品完整性 | `docker/release/Dockerfile.release`、`docker/release/Dockerfile.tools.release` |
| F-20 | 未完成帧超时与缓冲上限 | `flow/src/main/scala/org/alephium/flow/network/broker/ConnectionHandler.scala` |
