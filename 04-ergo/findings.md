# 04-ergo 最终有效发现

我复核 F-01 至 F-23 的证据后，保留 23 条最终有效发现。编号连续，严重性如下：

- 高危 4 条：F-02、F-09、F-10、F-11。
- 中危 12 条：F-01、F-03、F-04、F-05、F-12、F-13、F-14、F-15、F-16、F-17、F-18、F-22。
- 低危 7 条：F-06、F-07、F-08、F-19、F-20、F-21、F-23。

所有路径均相对项目根目录。所有验证均为纯静态，未动态验证。

## 共识、验证与状态模式

### F-01：非投票纪元区块头未强制校验版本与当前区块版本一致

- 严重性/置信度：中 / 中。
- 位置：`src/main/scala/org/ergoplatform/nodeView/history/storage/modifierprocessors/HeadersProcessor.scala:389-429`、`ergo-core/src/main/scala/org/ergoplatform/nodeView/state/ErgoStateContext.scala:235-244`、`src/main/scala/org/ergoplatform/mining/CandidateGenerator.scala:637-668`、`ergo-core/src/main/scala/org/ergoplatform/mining/AutolykosPowScheme.scala:104-110`、`ergo-core/src/main/scala/org/ergoplatform/modifiers/history/BlockTransactions.scala:59-63`、`papers/yellow/voting.tex:74-97`、`papers/yellow/modifiersValidation.tex:155`。
- 根因与触发：头部校验只检查时间、高度、PoW、难度、父块语义和检查点，没有比较 `header.version` 与当前激活版本。版本相等检查只出现在纪元扩展路径。矿工在非纪元高度完成 PoW 后可使用不同版本头部。
- 影响：版本影响 Autolykos v1/v2、solution 序列化、交易 Merkle 树是否包含 witness 根以及脚本读取的头部字段；与本项目严格校验版本的实现存在接受规则差异，可能产生分叉或服务中断风险。
- 静态证据：`HeadersProcessor.scala:418-429` 的校验项不含版本；`ErgoStateContext.scala:240-244` 只在扩展处理中检查版本；`AutolykosPowScheme.scala:104-110` 按头部版本选择 v1/v2；`BlockTransactions.scala:59-63` 按版本选择 witness 根。
- 验证状态：纯静态，未动态验证；疑似/条件性项。协议是否要求所有非纪元高度严格不接受旧版本仍需规范与参考实现交叉确认。
- 修复：在所有头部校验路径强制版本与当前激活参数一致，不接受旧版本和高于当前激活版本的头部，并增加版本切换边界的回归测试。
- 关联：独立项；关联组无。

### F-06：`txBoxToSpend` 验证规则已定义但未接入输入校验

- 严重性/置信度：低 / 高。
- 位置：`ergo-core/src/main/scala/org/ergoplatform/modifiers/mempool/ErgoTransaction.scala:124-127`、`ergo-core/src/main/scala/org/ergoplatform/settings/ValidationRules.scala:86-88`、`:260`。
- 根因与触发：`verifyInput` 发现 box id 与输入 id 不一致时只记录日志并继续；规则表和常量中定义了 `txBoxToSpend`，但没有调用点。上游解析或状态读取返回错误 box 时可触发。
- 影响：防御层没有在脚本验证前强制输入与 box 的绑定，错误 box 可参与上下文构造。
- 静态证据：`ErgoTransaction.scala:124-127` 仅记录 `Critical client error`；对 `txBoxToSpend` 的搜索只发现规则定义与常量。
- 验证状态：纯静态，未动态验证；条件性项，正常按 id 查找的路径降低了可达性。
- 修复：在 `verifyInput` 中以当前验证设置执行 `txBoxToSpend` 校验，不匹配时终止输入验证。
- 关联：独立项；关联组无。

### F-17：Digest 状态通过公开交易接口仅做无状态检查并广播

- 严重性/置信度：中 / 高。
- 位置：`src/main/scala/org/ergoplatform/http/api/ErgoBaseApiRoute.scala:125-145`、`src/main/scala/org/ergoplatform/nodeView/mempool/ErgoMemPool.scala:338-342`、`src/main/scala/org/ergoplatform/nodeView/ErgoNodeViewHolder.scala:269-282`、`src/main/scala/org/ergoplatform/network/ErgoNodeViewSynchronizer.scala:1549-1553`。
- 根因与触发：公开交易提交在非 `UtxoStateReader` 状态只做 `statelessValidity`；内存池的非 UTXO 分支直接接受交易；接受后发布事件并由同步器广播。Digest 状态提交无状态有效但输入、脚本或资产错误的交易即可触发。
- 影响：Digest 节点可能接受并广播无效交易，占用内存池和带宽，API 返回成功；完整节点最终会丢弃该交易。
- 静态证据：`ErgoBaseApiRoute.scala:135-144` 的状态分支；`ErgoMemPool.scala:338-342` 的非 UTXO 接受分支；`ErgoNodeViewHolder.scala:269-282` 的 `SuccessfulTransaction` 事件；`ErgoNodeViewSynchronizer.scala:1549-1553` 的广播入口。
- 验证状态：纯静态，未动态验证；条件性项，依赖 `stateType=digest` 或其他非 UTXO 状态。
- 修复：在 Digest/轻状态模式禁止公开接收不可验证交易，或限定为本地钱包的受信任路径；只广播完成 UTXO 和脚本验证的交易。
- 关联：非完整 UTXO 状态模式组，与 F-03 关联。

## 状态存储与钱包

### F-03：版本化存储跨主库和撤销库写入缺少原子性与持久化屏障

- 严重性/置信度：中 / 高。
- 位置：`avldb/src/main/scala/scorex/db/LDBVersionedStore.scala:52-53`、`:239-295`、`:353-410`。
- 根因与触发：主库和撤销库使用默认写选项，注释标注 `no sync`；`update` 先写撤销库再写主库，`rollbackTo` 分别写两个库，缺少跨库事务或持久化屏障。崩溃、掉电、I/O 失败及两个写入之间的中断可触发。
- 影响：重启后版本列表、主库节点和撤销日志可能不一致，出现状态根不一致、回滚失败或恢复异常。
- 静态证据：`LDBVersionedStore.scala:52-53` 的未同步写；`:269` 与 `:287` 的分步写入；`:385-386` 的回滚分步写入；`:164-197` 从撤销库重建版本。
- 验证状态：纯静态，未动态验证；条件性项，需要崩溃或 I/O 故障。
- 修复：使用同一原子写入边界或带校验标记和 `sync` 的预写日志；启动时恢复未完成事务并校验主库与撤销库一致性。
- 关联：非完整 UTXO 状态模式组，与 F-17 关联。

### F-04：钱包密钥文件可残留多份，重启用任意一份启动

- 严重性/置信度：中 / 高。
- 位置：`ergo-wallet/src/main/scala/org/ergoplatform/wallet/secrets/JsonSecretStorage.scala:98-115`、`:133-147`、`src/main/scala/org/ergoplatform/nodeView/wallet/ErgoWalletService.scala:323-371`、`src/main/scala/org/ergoplatform/nodeView/wallet/ErgoWalletActor.scala:86-115`。
- 根因与触发：初始化/恢复在重建注册表和存储之前写入新密钥 JSON；后续步骤失败时 Actor 保留旧状态，新文件已经落盘；再次尝试会产生第二份。`readFile` 在多个 JSON 中直接取第一个。初始化失败或多文件目录可触发。
- 影响：重启后加载哪份 seed 取决于目录返回顺序，地址、余额、找零和签名能力可能与用户最后确认的钱包不一致。
- 静态证据：`JsonSecretStorage.init` 在 `:105-110` 写入文件且没有旧文件清理；`ErgoWalletService` 在 `:339-345` 先创建密钥再重建注册表和存储；`readFile` 在 `:137-140` 取 `headOption`；`ErgoWalletActor.scala:95-100` 保留旧状态。
- 验证状态：纯静态，未动态验证；条件性项，正常成功路径只产生一个文件。
- 修复：使用临时文件、校验和原子活动指针；只有在注册表和存储重建成功后切换活动文件；`readFile` 在多个 JSON 存在时失败关闭或按显式钱包标识选择。
- 关联：独立项；关联组无。

### F-05：解锁流程在后续步骤失败时保留已解密根密钥

- 严重性/置信度：中 / 中高。
- 位置：`ergo-wallet/src/main/scala/org/ergoplatform/wallet/secrets/JsonSecretStorage.scala:56-78`、`src/main/scala/org/ergoplatform/nodeView/wallet/ErgoWalletService.scala:374-400`、`:577-622`、`src/main/scala/org/ergoplatform/nodeView/wallet/ErgoWalletActor.scala:315-327`。
- 根因与触发：`JsonSecretStorage.unlock` 在解密成功后立即设置 `unlockedSecret`；后续 `processUnlock` 失败时 Actor 保留旧状态，但旧状态中的 `secretStorage` 已经被解锁。正确密码通过 AES 后，后续存储写入或旧路径转换失败可触发。
- 影响：状态接口和 prover 仍显示未解锁，`secretStorage.isLocked` 已为假；派生方法仍可使用根密钥，敏感材料驻留时间延长。
- 静态证据：`JsonSecretStorage.scala:72` 先写入密钥；`ErgoWalletService.scala:380-386` 串联 `processUnlock`；`ErgoWalletActor.scala:323-326` 失败时未回滚解锁；`:360` 以 `proverOpt` 判断解锁；`:579-580`、`:603-604`、`:615-616` 检查 `secretStorage.isLocked`。
- 验证状态：纯静态，未动态验证；条件性项，需要解密成功后的后续步骤失败。
- 修复：把解密和状态激活做成事务，成功后写入 `unlockedSecret`；失败分支立即清零并保持锁定。
- 关联：独立项；关联组无。

### F-07：恢复和校验流程未清零助记词 `SecretString`

- 严重性/置信度：低 / 高。
- 位置：`ergo-wallet/src/main/scala/org/ergoplatform/wallet/mnemonic/Mnemonic.scala:68-72`、`src/main/scala/org/ergoplatform/http/api/WalletApiRoute.scala:407-434`、`src/main/scala/org/ergoplatform/nodeView/wallet/ErgoWalletActor.scala:103-115`、`:306-313`。
- 根因与触发：`Mnemonic.toSeed` 只清零助记词密码，没有清零助记词；恢复和校验路由创建 `SecretString` 后没有调用 `erase()`。
- 影响：助记词明文在 JVM 堆中驻留，内存转储或核心转储可提高泄露机会。
- 静态证据：`Mnemonic.scala:72` 只清理 `passOpt`；`WalletApiRoute.scala:409` 和 `:428` 创建助记词 `SecretString` 后未清理；Actor 的恢复和校验分支没有 `mnemonic.erase()`。
- 验证状态：纯静态，未动态验证；代码事实明确。
- 修复：在 `Mnemonic.toSeed` 的 `finally` 中清零规范化助记词；明确 `SecretString` 所有权，在派生结束后及异常路径调用 `erase()`。
- 关联：独立项；关联组无。

### F-08：钱包回滚路径不刷新未确认交易注册表

- 严重性/置信度：低 / 中。
- 位置：`src/main/scala/org/ergoplatform/nodeView/wallet/ErgoWalletActor.scala:288-300`、`src/main/scala/org/ergoplatform/nodeView/wallet/WalletScanLogic.scala:168-173`。
- 根因与触发：钱包回滚只回滚链上注册表并重置输出过滤器，没有回滚或重建 `offChainRegistry`；源码保留刷新缺口注释。钱包记录未确认交易后发生链回滚或重组可触发。
- 影响：旧未确认输出或输入可能继续存在，余额、交易历史和可选输入与链状态不一致。
- 静态证据：`ErgoWalletActor.scala:288-300` 的 `Rollback` 分支没有更新 `offChainRegistry`，`:297-299` 留有缺口注释；`WalletScanLogic.scala:168-173` 只在区块扫描时更新注册表。
- 验证状态：纯静态，未动态验证；条件性项，依赖重组。
- 修复：回滚完成后按当前内存池和链上注册表重建或回滚未确认注册表，并增加重组场景测试。
- 关联：独立项；关联组无。

## P2P 解析、资源与对端管理

### F-02：UTXO 快照 subtree 递归解析缺少深度和节点数量限制

- 严重性/置信度：高 / 高。
- 位置：`avldb/src/main/scala/org/ergoplatform/serialization/SubtreeSerializer.scala:31-44`、`avldb/src/main/scala/org/ergoplatform/serialization/ErgoSerializer.scala:35-37`、`src/main/scala/org/ergoplatform/network/ErgoNodeViewSynchronizer.scala:1034-1035`、`:1699-1702`、`src/main/scala/org/ergoplatform/network/message/BasicMessagesRepo.scala:183-199`。
- 根因与触发：`SubtreeSerializer.parse` 递归解析内部节点，没有深度、节点数或结构上限；`processUtxoSnapshotChunk` 在检查下载计划前解析外部 chunk。连接对端发送构造的 `UtxoSnapshotChunk` 即可触发，无需节点预先请求该 chunk。
- 影响：递归深度超过线程栈后抛出 `StackOverflowError`，该错误不被 `Try` 捕获，导致 Actor 或线程退出，节点服务中断。
- 静态证据：`SubtreeSerializer.scala:33-39` 的无界递归；`ErgoNodeViewSynchronizer.scala:1035` 在请求状态检查前解析；`:1743-1746` 的 `UtxoStateReader` 路径使 `usr` 为 `Some`；`BasicMessagesRepo.scala:184` 允许约 4 MB chunk；`ErgoSerializer.scala:35-37` 使用 `Try`。
- 验证状态：纯静态，未动态验证；缺少结构性限制已确认，精确栈阈值未实测。
- 修复：在解析前核对下载计划和请求状态；限制树高、节点数、累计字节和最大深度；使用迭代解析；解析后确认字节恰好消费完。
- 关联：P2P 解析与资源边界组，主编号 F-02，关联 F-15、F-19。

### F-15：P2P 入站消息缓冲缺少握手后分帧时限，多连接可占用数百 MB

- 严重性/置信度：中 / 高。
- 位置：`src/main/scala/scorex/core/network/PeerConnectionHandler.scala:53`、`:202-231`、`src/main/scala/scorex/core/network/NetworkController.scala:76-77`、`ergo-core/src/main/scala/org/ergoplatform/network/message/MessageConstants.scala:15-27`、`src/main/resources/application.conf:541-548`、`:566-567`。
- 根因与触发：每连接 `chunksBuffer` 保存未完成帧，完成解析后才丢弃；单帧上限约 16 MB；默认连接上限 30、入站约 22；握手后没有分帧时限，慢速发送不推进 `lastStoredActivityTime`。多个连接慢速发送大帧可触发。
- 影响：多连接合计可保留数百 MB 未完成帧，低堆配置下造成堆压力或服务中断，并占用连接槽。
- 静态证据：`PeerConnectionHandler.scala:53` 的缓冲；`:205-214` 的追加和完整帧才 `drop`；`:73-127` 只有握手超时；`NetworkController.scala:76-77` 的入站上限；`MessageConstants.scala:15-27` 的最大消息和内存说明；配置默认值。
- 验证状态：纯静态，未动态验证；单帧和连接上限已确认。
- 修复：增加握手后分帧读取超时和全节点未完成帧内存上限；按已接收字节刷新活动时间；对慢连接降级或关闭；降低最大单帧或采用流式解析。
- 关联：P2P 解析与资源边界组，关联 F-02、F-19。

### F-16：对端公告可将已知对端表无上限写入内存和磁盘

- 严重性/置信度：中 / 高。
- 位置：`src/main/scala/scorex/core/network/PeerSynchronizer.scala:43-49`、`:77-79`、`src/main/scala/org/ergoplatform/network/peer/PeerManager.scala:65-70`、`src/main/scala/org/ergoplatform/network/peer/PeerDatabase.scala:79-87`。
- 根因与触发：对每个 `Peers` 消息逐项投递 `AddPeerIfEmpty`，无单对端频率限制；对端表只按地址去重，没有全局上限；每条新记录写入内存 `Map` 和 LevelDB。已握手对端持续发送不同地址可触发。
- 影响：已知对端表可无限增长，占用内存和磁盘；节点随机连接大量无效地址，增加连接压力并影响对端多样性保护。
- 静态证据：`PeerSynchronizer.scala:77-79` 的逐项投递；`PeerManager.scala:67-70` 的过滤条件；`PeerDatabase.scala:79-87` 的内存和持久写入；`application.conf:600-601` 只限制单条消息的 64 个对象。
- 验证状态：纯静态，未动态验证；缺少全局上限已确认。
- 修复：设置已知对端表硬上限和过期淘汰；按对端限制公告速率；对不可达地址降低优先级；保留来源信誉和黑名单。
- 关联：对端管理与引导门槛组，关联 F-23。

### F-19：未知消息码按普通损坏数据处理，连接保持且错误帧不丢弃

- 严重性/置信度：低 / 高。
- 位置：`src/main/scala/org/ergoplatform/network/message/MessageSerializer.scala:40-68`、`src/main/scala/scorex/core/network/PeerConnectionHandler.scala:202-231`。
- 根因与触发：未知消息码抛出普通 `Error`；该错误被 `Try` 捕获为 `Failure`。连接处理器对非恶意异常只记录“Corrupted data”，随后恢复读取，没有关闭连接或丢弃缓冲帧。已握手对端发送合法 magic、未知消息码的帧即可触发。
- 影响：对端可反复触发解析失败和日志输出，占用连接资源；该连接后续正常同步受阻。
- 静态证据：`MessageSerializer.scala:67-68` 的未知码分支；`:40` 的 `Try`；`PeerConnectionHandler.scala:216-227` 的非恶意失败分支；`:230-231` 继续读取且未清空缓冲。
- 验证状态：纯静态，未动态验证；按当前 Scala 的 `Try`/NonFatal 语义判断。
- 修复：将未知消息码按协议违规处理，关闭连接并丢弃错误帧；对重复协议错误实施惩罚；增加解析回归测试。
- 关联：P2P 解析与资源边界组，关联 F-02、F-15。

### F-23：NiPoPoW 引导默认只要求 1 个对端证明

- 严重性/置信度：低 / 高。
- 位置：`src/main/resources/application.conf:36-44`、`src/main/scala/org/ergoplatform/nodeView/history/storage/modifierprocessors/PopowProcessor.scala:137-153`。
- 根因与触发：`nipopowBootstrap` 默认关闭，但启用后默认 `p2pNipopows=1`；`applyPopowProof` 在 `totalProofsProcessed >= p2pNipopows` 时接受证明，默认门槛为单个对端。启用 bootstrap 且未提高门槛可触发。
- 影响：单个对端可控制引导阶段看到的证明集合，降低对等节点多样性保护，扩大 eclipse/弱链引导风险；证明仍受 PoW 验证约束。
- 静态证据：`application.conf:36-44` 的默认值；`PopowProcessor.scala:139-152` 的接受门槛；UTXO 快照默认门槛为 2。
- 验证状态：纯静态，未动态验证；条件性项，依赖启用 NiPoPoW bootstrap。
- 修复：提高默认 `p2pNipopows` 至多个独立对端，或接受前比较更多提供者的 chain work；启用 bootstrap 时校验门槛。
- 关联：对端管理与引导门槛组，关联 F-16。

## RPC、资源与默认暴露

### F-09：未认证的随机种子长度参数直接驱动数组分配

- 严重性/置信度：高 / 高。
- 位置：`src/main/scala/org/ergoplatform/http/api/ErgoUtilsApiRoute.scala:46-58`、`src/main/scala/org/ergoplatform/ErgoApp.scala:184-204`。
- 根因与触发：`GET /utils/seed/{length}` 没有认证和长度限制，`length` 直接进入 `new Array[Byte](length)`，随后填充随机数并编码。REST 可达时发送大长度参数即可触发。
- 影响：单次请求可申请数 GB 级数组，造成 `OutOfMemoryError`、长时间分配或服务中断。
- 静态证据：`ErgoUtilsApiRoute.scala:46-49` 的数组分配；`:56-58` 的 `IntNumber` 路由；`ErgoApp.scala:186` 的挂载。
- 验证状态：纯静态，未动态验证；参数到分配点的链路已确认。
- 修复：限制 `length` 为小范围值，不接受负数和非默认长度；增加认证或限速。
- 关联：未认证资源边界组，主编号 F-09，关联 F-10。

### F-10：未认证的费用直方图 bins 参数直接驱动大数组分配

- 严重性/置信度：高 / 高。
- 位置：`src/main/scala/org/ergoplatform/http/api/TransactionsApiRoute.scala:223-226`、`src/main/scala/org/ergoplatform/nodeView/mempool/HistogramStats.scala:7-15`、`src/main/scala/org/ergoplatform/ErgoApp.scala:198`。
- 根因与触发：`GET /transactions/poolHistogram` 从查询参数读取 `bins`，没有范围限制；`getFeeHistogram` 直接执行 `Array.fill(nBins + 1)`。REST 可达时传入大 `bins` 即可触发。
- 影响：攻击者控制堆数组大小，造成 `OutOfMemoryError`、长时间分配或服务中断；`bins=0` 还会触发除法异常。
- 静态证据：`TransactionsApiRoute.scala:223` 的参数定义；`:225-226` 的调用；`HistogramStats.scala:7-9` 的分配和除法。
- 验证状态：纯静态，未动态验证；参数无校验和分配点已确认。
- 修复：限制 `bins` 为小范围正整数并限制 `maxtime`；`0` 和负数直接返回错误；增加限速或认证。
- 关联：未认证资源边界组，主编号 F-09，关联 F-10。

### F-11：默认配置保留已知示例 API Key 哈希并监听通配地址

- 严重性/置信度：高 / 高。
- 位置：`src/main/resources/application.conf:441-453`、`src/main/resources/mainnet.conf:149-156`、`src/main/resources/testnet.conf:105-109`、`src/main/scala/org/ergoplatform/ErgoApp.scala:40-43`、`src/main/scala/scorex/core/api/http/ApiDirectives.scala:12-21`。
- 根因与触发：配置注释把 `apiKeyHash` 标为示例值，mainnet 和 testnet 保留同一值；启动只检查存在，不检查示例值；REST 默认监听通配地址。部署者未覆盖该值时可触发。
- 影响：持有示例 API Key 的远端客户端可调用认证接口，包括钱包查询、扫描、节点关闭、对端连接和认证后的区块/挖矿接口；钱包解锁状态下可访问私钥导出类接口。
- 静态证据：`application.conf:445-448` 的示例说明；`mainnet.conf:154`、`testnet.conf:109` 的同一值；`ErgoApp.scala:40-43` 的检查；`ApiDirectives.scala:12-21` 的哈希比较。
- 验证状态：纯静态，未动态验证；不记录实际 API Key 值。条件性项，依赖默认配置未被覆盖。
- 修复：移除仓库内可用的示例认证值；启动时不接受示例哈希，要求外部注入；REST 默认绑定 loopback 并终止 TLS；更换 API Key 后验证。
- 关联：默认网络暴露组，主编号 F-11，关联 F-14。

### F-12：脚本编译和全归约接口未使用 API Key 认证

- 严重性/置信度：中 / 高。
- 位置：`src/main/scala/org/ergoplatform/http/api/ScriptApiRoute.scala:38-45`、`:56-67`、`:106-119`、`src/main/scala/org/ergoplatform/ErgoApp.scala:201`。
- 根因与触发：`/script` 未使用 `withAuth`；编译接口和 `executeWithContext` 接受外部源码、命名常量和执行上下文，后者执行 `fullReduction`。REST 可达时可反复调用。
- 影响：编译和解释器归约消耗 CPU/内存；未认证请求可并发占用节点 HTTP 执行资源。资源消耗幅度未动态测量。
- 静态证据：`ScriptApiRoute.scala:38-45` 的路由和 `toStrictEntity(10.seconds)`；`:56-67` 的编译器；`:106-119` 的全归约；`ErgoApp.scala:201` 的挂载。
- 验证状态：纯静态，未动态验证；未测得单请求成本或并发配额失效。
- 修复：增加认证或本地管理边界；限制源码、上下文和树版本；设置并发、超时与速率限制。
- 关联：独立项；关联组无。

### F-13：外部矿工 solution 接口未认证，非法 solution 可清除挖矿候选

- 严重性/置信度：中 / 高。
- 位置：`src/main/scala/org/ergoplatform/http/api/MiningApiRoute.scala:77-84`、`src/main/scala/org/ergoplatform/mining/CandidateGenerator.scala:248-277`、`src/main/scala/org/ergoplatform/ErgoApp.scala:184-204`。
- 根因与触发：`/mining/solution` 没有 `withAuth`；非法 PoW 校验失败会清除 `cachedCandidate` 和 `cachedPreviousCandidate`；首个候选的回退分支使用 `cachedPreviousCandidate.get`。启用挖矿且外部矿工模式运行时提交无效 solution 可触发。
- 影响：反复清除候选区块并中断挖矿；首个候选场景可触发 `Option.get` 异常并重启 `CandidateGenerator` Actor。
- 静态证据：`MiningApiRoute.scala:77-84` 的无认证入口；`CandidateGenerator.scala:248-277` 的清理和回退；`ErgoApp.scala:204` 的条件挂载。
- 验证状态：纯静态，未动态验证；条件性项，依赖挖矿和外部矿工配置。
- 修复：增加认证或本地矿工通道；非法 solution 只返回错误，不清除有效候选；移除 `Option.get`。
- 关联：独立项；关联组无。

### F-14：CORS 配置项未被读取，响应固定为通配来源并允许凭据

- 严重性/置信度：中 / 高。
- 位置：`src/main/scala/org/ergoplatform/http/ErgoHttpService.scala:25-37`、`:64-76`、`src/main/scala/scorex/core/api/http/CorsHandler.scala:16-23`、`ergo-core/src/main/scala/org/ergoplatform/settings/Settings.scala:15-18`。
- 根因与触发：服务和 CORS 处理器固定返回通配来源和允许凭据，并允许 `api_key` 请求头；`corsAllowedOrigin` 没有业务读取点。浏览器跨域请求可触发。
- 影响：跨域读取和调用面被固定放大；默认示例 Key 下页面可读取认证响应或调用认证接口。
- 静态证据：`ErgoHttpService.scala:25-30`、`:68`；`CorsHandler.scala:16-20`；`corsAllowedOrigin` 仅在配置和设置类出现。
- 验证状态：纯静态，未动态验证；未执行浏览器跨域请求。
- 修复：读取并强制执行 `corsAllowedOrigin`，默认不允许跨域；禁止通配来源与凭据同时使用；仅允许可信来源。
- 关联：默认网络暴露组，主编号 F-11，关联 F-14。

### F-18：NiPoPoW 证明接口的 m、k 参数没有响应规模上限

- 严重性/置信度：中 / 高。
- 位置：`src/main/scala/org/ergoplatform/http/api/NipopowApiRoute.scala:69-89`、`ergo-core/src/main/scala/org/ergoplatform/modifiers/history/popow/PoPowParams.scala:24-29`、`src/main/scala/org/ergoplatform/modifiers/history/popow/NipopowProverWithDbAlgs.scala:29-33`、`:75-83`。
- 根因与触发：`m`、`k` 只有下界和总和控制，没有响应规模上限；证明构造读取 `k` 个 header 并序列化完整证明。REST 可达且链高足够时请求大 `k` 可触发。
- 影响：单请求可读取并序列化大量头部，占用 CPU、堆和网络；重复请求造成服务压力。
- 静态证据：`NipopowApiRoute.scala:69-75` 的路径参数；`PoPowParams.scala:24-26` 的检查；`NipopowProverWithDbAlgs.scala:32`、`:81-83` 的链高检查和 suffix 读取。
- 验证状态：纯静态，未动态验证；未实际请求大 `k`。
- 修复：设置 `m`、`k` 上限和证明字节上限；增加认证或限速；大请求异步化并设置超时。
- 关联：独立项；关联组无。

## 配置、构建与发布

### F-20：启动时网络配置写入系统临时目录固定文件名

- 严重性/置信度：低 / 高。
- 位置：`src/main/scala/org/ergoplatform/settings/ErgoSettingsReader.scala:105-129`。
- 根因与触发：选择网络模式时把 classpath 配置写入 `java.io.tmpdir` 下固定文件名，随后解析；没有安全临时文件创建、随机文件名或严格权限。本地进程预置符号链接或在写入与解析之间修改文件可触发。
- 影响：节点可能读取被修改的网络配置；符号链接可导致以节点权限覆盖其他可写文件。影响限于同主机。
- 静态证据：`ErgoSettingsReader.scala:107-129` 的固定路径、`FileOutputStream` 写入和关闭删除逻辑。
- 验证状态：纯静态，未动态验证；条件性项，依赖本地访问。
- 修复：直接从 classloader 解析配置内容；如需临时文件，使用安全随机名、`CREATE_NEW`、严格权限和所有权校验。
- 关联：独立项；关联组无。

### F-21：核心依赖版本、测试依赖、容器镜像和 CI action 未完全固定

- 严重性/置信度：低 / 高。
- 位置：`build.sbt:49-51`、`:64`、`:70`、`Dockerfile:1`、`:16`、`.github/workflows/ci.yml:28-40`、`:72-84`、`:114-126`、`:151-164`、`:198`、`.github/workflows/docker-publish.yml:13-33`。
- 根因与触发：`SIGMASTATE_VERSION` 可覆盖核心依赖；测试依赖使用动态版本；镜像和 action 使用可变标签。构建环境、上游标签或依赖解析变化可触发。
- 影响：核心解释器版本可偏离声明，影响共识行为；构建不可复现；镜像和 CI 行为可受上游标签变化影响。
- 静态证据：`build.sbt:49-51` 的环境覆盖；`:64`、`:70` 的动态测试版本；`Dockerfile:1`、`:16` 的镜像标签；工作流的 action 标签。
- 验证状态：纯静态，未动态验证；未拉取依赖或构建。
- 修复：锁定依赖版本和校验值，发布构建禁用或记录环境覆盖；使用镜像 digest 和 action 提交 SHA；记录 SBOM 和构建审计信息。
- 关联：构建与发布供应链组，主编号 F-21，关联 F-22。

### F-22：CI 在 PR/push 作业中自动发布 Sonatype 快照并注入发布凭据

- 严重性/置信度：中 / 中。
- 位置：`.github/workflows/ci.yml:3-11`、`:20-25`、`:54-59`、`:64`、`:98-103`、`.github/workflows/release.yml:7-8`、`:17-45`。
- 根因与触发：CI 在 `push` 和 `pull_request` 上运行；测试作业在 Sonatype 密码可用时执行快照发布并注入凭据；工作流没有受保护环境或人工审批；`GITHUB_TOKEN` 为全局环境变量。仓库 secret 可见性、分支保护和默认 token 权限决定实际影响。
- 影响：未合并代码可产生 Sonatype 快照，发布凭据暴露给测试/构建步骤；全局 token 权限若未收紧，可能被作业代码滥用。
- 静态证据：`ci.yml:3-11` 的触发；`:20`、`:64` 的 `HAS_SECRETS`；`:54-59`、`:98-103` 的发布；`:13-14` 的全局 token；工作流没有发布环境审批或显式最小权限。
- 验证状态：纯静态，未动态验证；条件性/未验证外部环境项，GitHub secret 可见性、分支保护和 token 权限未确认。
- 修复：把快照发布移到受保护分支或标签的专用工作流；配置环境和人工审批；移除全局 token，按步骤授予最小权限；禁止 PR 代码访问发布凭据。
- 关联：构建与发布供应链组，主编号 F-21，关联 F-22。

## 条件性项列表

- 疑似/规范语义：F-01。
- 条件性：F-03、F-04、F-05、F-06、F-08、F-11、F-13、F-17、F-20、F-21、F-22、F-23。
- 条件性/未验证外部环境：F-22。

## 最终编号

F-01 至 F-23，共 23 条。编号连续，未合并、未删除、未重排。
