# Pactus 审计复核、PoC 与动态验证说明

- 基线：`main` / `04849a35496d8d852e47b73996dec8f05f899fcf`
- 审计对象：`01-pactus`
- 验证结果：2026-12-21 在 Go 1.27.5（`windows/amd64`）下执行 9 条 Go 测试，9 条通过，0 条失败，0 条超时；执行记录见 `poc-run.log`。
- 验证范围：静态审查、去重校准、PoC 复现步骤和动态结果。

## 1. 复核结论

有效发现共 **8 条**：

| 级别 | 数量 | 编号 |
| --- | --- | --- |
| High | 5 | F-01、F-02、F-03、M2-01、M2-03 |
| Medium | 2 | M2-02、M2-04 |
| Low | 1 | M2-05 |
| Info | 1（不计入有效发现） | INFO-01 |

K-01 作为上游已登记问题记录，不计入有效发现。没有新增未登记问题，没有删除或合并已有有效发现。

复核确认：

1. F-01：`ProposalMessage.ProtocolVersion` 位于 `Proposal` 签名范围外；未来高度提案绕过当前高度签名检查，`handler_proposal.go` 在 `SetProposal` 后无条件更新目标 validator 的协议版本。证据链成立。
2. F-02：Hello 使用 BLS basic 模式聚合公钥，缺少逐键 proof-of-possession；`PublicKeyAggregate` 可被 rogue-key 列表满足，处理器逐项调用协议版本更新。数学条件和调用链成立。
3. F-03：75% 委员会支持率只在 `state.proposeBlockVersion()` 中检查；`validateBlock()`/`commitBlock()` 只检查版本上下界并推进 `params.BlockVersion`。`anchor_activation_test.go:199-205` 明确接受当前版本 4 下的版本 5 区块。识别为验证/提交端门控缺口，证据链成立。
4. M2-01：未绑定下载会话的 `BlocksResponse` 可以把结构可解码区块写入同步缓存。最小静态链为**三次响应**：先写 H+1（缓存其 PrevCertificate 高度 H 的假证书），再写 H（提交失败后清掉 H 区块和 H 证书），最后再写 H（保留 H，同时 H+1 仍被伪区块占位）。此时合法 H/H+1 公告都走缓存提前返回，H 无证书、H+1 伪区块未清理。证据链成立。
5. M2-02：交易池在 `checkTx` 的 `CheckAndExecute` 失败、以及 `checkFee` 失败后，均未回滚共享 `p.sbx`；`MakeNewAccount`/`MakeNewValidator` 在 `Check` 前写入。影响集中在交易池，区块构造使用新 sandbox 并重新严格检查。证据链成立。
6. M2-03：`TransactionsMessage.BasicCheck` 没有消息内交易数量上限或 ID 去重；每个解码后的交易副本分别调用 `tx.BasicCheck`。消息级限流只处理外层计数，超出限速后的 `DropButConsume` 继续本地处理。证据链成立。
7. M2-04：当前高度伪造投票在每秒 100 条预算内由防火墙验证并 `Drop`；预算超出后 `AllowConsensusRequest` 返回 `DropButConsume`，但 `network/gossip.go:234-240` 继续送入本地，`handler_vote`/consensus 再次验签。`consensus_topic` 默认 `0` 放大该资源问题；主因是本地处理路径没有入口限速。证据链成立。
8. M2-05：Testnet 默认监听所有接口且 BasicAuth 为空，钱包服务默认关闭；开启钱包后没有强制认证/回环检查。无需钱包密码的方法可达，助记词/私钥/签名方法仍要求钱包密码。证据链成立，风险依赖配置。

## 2. 证据链复核表

| 发现 | 触发前提 | 关键证据 | 影响边界 | 复核结果 |
| --- | --- | --- | --- | --- |
| F-01 | peer 发布未来高度 `ProposalMessage`，外层协议版本任意 | `sync/bundle/message/proposal.go:10-34`、`sync/handler_proposal.go:19-28`、`sync/firewall/consensus_check.go:85-101`、`state/state.go:893-901` | 本地协议版本内存状态；重启重置；账本保持不变 | 成立 |
| F-02 | peer 构造含目标公钥和 rogue 补点的 Hello 聚合签名 | `sync/bundle/message/hello.go:50-87`、`sync/handler_hello.go:176-192`、`crypto/bls/bls.go:29-92` | 本地协议版本内存状态；权重和账本保持不变 | 成立 |
| F-03 | 委员会支持率不足 75%，恶意 proposer 提交更高版本区块 | `state/state.go:474-484`、`state/validation.go:13-19`、`state/state.go:603-608`、`state/anchor_activation_test.go:199-205` | 绕过升级协调门控；当前最高只到已实现的版本 5，实际链状态未查询 | 成立，协议意图需维护者确认 |
| M2-01 | 无会话绑定的 `BlocksResponse` 三步注入 H+1/H/H | `sync/handler_blocks_response.go:20-49`、`sync/cache/cache.go:96-106`、`sync/handler_block_announce.go:25-34`、`sync/sync.go:589-625` | 非当前委员会节点/同步节点停滞；链状态保持不变 | 成立 |
| M2-02 | 失败交易创建新账户/validator 后 Check 失败；低费交易 Check 成功但 checkFee 失败 | `txpool/txpool.go:143-183`、`execution/executor/*.go`、`sandbox/sandbox.go:127-147`、`sandbox/sandbox.go:219-236` | 交易池临时状态；区块状态不受影响 | 成立 |
| M2-03 | 单个 1 MiB gossip 消息重复装入签名交易 | `sync/bundle/message/transactions.go:22-35`、`types/tx/tx.go:142-155`、`network/gossip.go:228-243` | 远程 CPU；账本状态保持 | 成立 |
| M2-04 | peer 发送超过每 peer 每秒 100 条的当前高度伪造投票 | `sync/firewall/firewall.go:305-327`、`network/gossip.go:228-243`、`consensus/consensus.go:286-333` | validator 节点 CPU 和同步/共识处理延迟；投票集保持不变 | 成立 |
| M2-05 | Testnet 保持默认监听并开启钱包，BasicAuth 为空；或访问 GUI 内部 gRPC | `config/config.go:220-228`、`www/grpc/config.go:10-37`、`www/grpc/server.go:79-112`、`node/node.go:250-274` | 配置依赖的钱包管理面；私钥/助记词仍受钱包密码保护 | 成立，前提明确 |

## 3. 去重与严重级别校准

| 发现 | 复核后级别 | 是否调整 | 判定依据 |
| --- | --- | --- | --- |
| F-01 | High | 保持 | 无密钥 peer 可直接写本地 validator 协议版本；与 F-02 共享影响但根因不同 |
| F-02 | High | 保持 | rogue-key 聚合签名可让 Hello 通过并在 F-01 修复后仍可用 |
| F-03 | High | 保持 | 升级协调门控不参与验证/提交；恶意 proposer 可切换区块版本；协议意图说明列作验证前提 |
| M2-01 | High | 保持 | 三步无会话消息可占位 H/H+1，阻断正常公告链；影响同步节点可用性 |
| M2-02 | Medium | 保持 | 远程可污染交易池、阻断首笔 bond；出块使用新 sandbox，链上守恒未见破坏 |
| M2-03 | High | 保持 | 单消息多副本触发大量签名验证，消息级限流未限制内容数量 |
| M2-04 | Medium | 保持 | 依赖当前委员 validator 及活跃 consensus 实例；主要影响 CPU/延迟 |
| M2-05 | Low | 保持 | 钱包默认关闭，私钥/助记词受密码保护；问题成立但依赖配置 |
| INFO-01 | Info | 不计入 | `consensusv2` 当前不可达，没有攻击路径 |
| K-01 | 已知问题 | 不计入 | 已有 `t.Skip` 和上游注释；修复涉及协议版本 |

去重结论：

- F-01 与 F-02 的最终影响相同（改写本地协议版本），但攻击原语、入口和修复点不同：F-01 是未签名字段，F-02 是聚合公钥 PoP 缺失。两条独立计数，并在详情中互指。
- F-03 是验证/提交端门控缺失，F-01/F-02 是客户端状态输入被篡改；F-03 不依赖 F-01/F-02 即可由恶意 proposer 触发，三条分别计数。
- M2-04 只分析当前高度投票的预算耗尽后本地处理路径，不依赖 F-01 的未来高度提案字段；与 F-01 共享同一防火墙模块和 Topic 限速机制，但根因、消息类型、触发条件、修复点不同。M2-04 记录关联，不重复计入 F-01。
- M2-03 与 M2-04 都是验签资源放大，但 M2-03 是单条交易消息内的重复交易副本，M2-04 是共识消息超出 peer 预算后继续进入 consensus；分别修复，分别计数。
- M2-05 与 F-02 都涉及公钥/钱包相关信任边界，但对象和影响不同，独立计数。

## 4. 排除项复核

### 4.1 F-01～F-03、INFO-01 相关排除项

| 编号 | 复核结论 | 依据 |
| --- | --- | --- |
| E-01 | 维持排除 | Hello 对空列表、nil 公钥、超过 32 个公钥有 BasicCheck |
| E-02 | 维持排除 | `PublicKeyAggregate` 逐点解码，`PointG2` 排除非子群点和无穷远点 |
| E-03 | 维持排除 | 签名缺失、聚合失败返回错误；Bundle 检查在处理器前 |
| E-04 | 维持排除 | 只更新已存在 validator 的协议版本，不新增成员，权重保持不变 |
| E-05 | 维持排除 | `ProtocolVersion` 是内存字段，不在区块和 validator 序列化数据中 |
| E-06 | 维持排除 | Hello 签名包含 PeerID，处理器校验 PeerID 与连接一致 |
| E-07 | 维持排除 | 重复公钥只造成同一地址重复更新同一字段，不增加成员/权重；可作为去重加固 |
| E-08 | 维持排除 | V2 未被选择，未收到消息，未推进高度 |
| E-09 | 维持排除 | 当前高度伪造提案由防火墙验签并 Drop；F-01 使用未来高度/未签名外层字段 |

### 4.2 M2-01～M2-05 相关排除项

| 编号 | 复核结论 | 依据 |
| --- | --- | --- |
| E2-01 | 维持排除 | gossip 1 MiB、stream 8 MiB，stream 限长读取，超限数据不进入解码 |
| E2-02 | 维持排除 | 解压后读取受 maxSize 限制，超限返回错误 |
| E2-03 | 维持排除 | strict CBOR 禁止未定长/tag/重复 map key，数组/map 上限 65536，尾随字节检查 |
| E2-04 | 维持排除 | BlocksRequest 有高度上界、session 分块和 peer 级请求限速 |
| E2-05 | 维持排除 | CommitBlock 仍验证证书、前驱哈希、状态根、交易执行和区块规则；M2-01 仅影响缓存可用性 |
| E2-06 | 维持排除 | 当前高度伪造投票/提案会在防火墙验签；M2-04 是预算耗尽后本地验证的资源问题 |
| E2-07 | 维持排除 | gRPC 方法均为 unary，BasicAuth 拦截器覆盖；HTTP/JSON-RPC 仍经同一 gRPC 后端 |
| E2-08 | 维持排除 | Wallet 启动检查加密钱包；助记词、私钥、签名方法要求钱包密码 |
| E2-09 | 维持排除 | HTTP CORS 默认关闭，JSON-RPC origins 为空，HTML/pprof 默认关闭 |
| E2-10 | 维持排除 | 重复公钥/公告不会改变委员会成员和权重；Hello 重复因素已在 F-02 中覆盖 |

排除理由足以支撑本报告结论。未发现推翻 E-01～E-09 或 E2-01～E2-10 的新证据。

## 5. PoC 与动态验证结果

测试文件位于 `poc/`；2026-12-21 使用 Go 1.27.5 逐条执行，执行记录见 `poc-run.log`。

| 发现 | 测试文件 | 所在包 | 验证重点 | 结果 |
| --- | --- | --- | --- | --- |
| F-01 | `poc/F-01_handler_proposal_test.go` | `sync` | 未来高度提案是否仍调用 `UpdateValidatorProtocolVersion` | 动态验证通过 |
| F-01 | `poc/F-01_firewall_future_proposal_test.go` | `sync/firewall` | 未来高度、签名不匹配的提案是否得到 `Propagate` | 动态验证通过 |
| F-02 | `poc/F-02_hello_rogue_key_test.go` | `sync` | rogue-key Hello 是否通过 `BasicCheck` 并触发目标地址更新 | 动态验证通过 |
| F-03 | `poc/F-03_block_version_gate_test.go` | `state` | 支持率不足时高版本区块是否通过验证和提交 | 动态验证通过 |
| M2-01 | `poc/M2-01_blocks_response_cache_poison_test.go` | `sync` | H+1/H/H 三步后 H/H+1 缓存占位与合法公告忽略 | 动态验证通过 |
| M2-02 | `poc/M2-02_txpool_sandbox_rollback_test.go` | `txpool` | 失败 bond 后首笔正常 bond 是否被 `ErrPublicKeyAlreadySet` 阻断 | 动态验证通过 |
| M2-03 | `poc/M2-03_duplicate_transactions_test.go` | `sync/bundle/message` | 1000 个独立交易副本是否全部通过 `BasicCheck` | 动态验证通过 |
| M2-04 | `poc/M2-04_consensus_budget_test.go` | `sync/firewall` | 100 条 `Drop` 后是否返回 `DropButConsume` | 动态验证通过 |
| M2-04 | `poc/M2-04_drop_but_consume_test.go` | `network` | `DropButConsume` 是否仍将消息送入本地队列 | 动态验证通过 |

### 5.1 High/Medium 最小复现步骤与动态结果

1. **F-01**
   - 构造高度为 `lastHeight+2` 的提案，`Block.ProposerAddress` 指向目标 validator，`ProposalMessage.ProtocolVersion` 设为最新版本。
   - 测试检查防火墙返回 `Propagate`，并检查处理器调用 `UpdateValidatorProtocolVersion`。
   - 动态结果：通过。处理器测试 1.61s，防火墙测试 0.03s。
2. **F-02**
   - 选择攻击者标量 `x`，取 `P' = x·G2 - P_victim`；`PublicKeys = [P_victim, P']`，用 `x` 签 Hello。
   - 测试确认 `HelloMessage.BasicCheck()` 通过，并断言处理器向 `P_victim` 地址写入版本。
   - 动态结果：通过。测试 1.61s。
3. **F-03**
   - 在 `BlockVersion=4`、支持率低于 75% 的本地状态下，构造版本 5 的区块和有效证书。
   - 核对 `SupportProtocolVersion(5)==false`，调用 `ValidateBlock` 与 `CommitBlock`，断言 `params.BlockVersion` 变为 5。
   - 动态结果：通过。测试 0.13s；运行日志出现 `block version updated ... from=4 to=5`。
   - 仍需要维护者确认 PIP-51 中“仅 proposer 策略”和“验证层必须强制”的边界。
4. **M2-01**
   - 本地 FakeState 高度为 H-1，设置 `CommitBlock` 返回错误以模拟真实状态对假证书的校验失败。
   - 按顺序发送 H+1、H、H 三个无会话 `BlocksResponse`；访问缓存中 H 区块/H 证书/H+1 区块。
   - 发送合法 H 和 H+1 公告，确认仍保留伪区块。
   - 动态结果：通过。测试 1.67s；日志出现提交失败清理后缓存被重新占位，合法公告未替换伪区块。
   - 覆盖边界：`CommitBlock` 失败由包装状态模拟；真实状态判定假证书无效的过程由静态调用链支撑。
5. **M2-02**
   - 使用真实 sandbox 的 txpool 测试；发送 stake 0 的已签名 bond，确认失败后 `p.sbx` 有 validator。
   - 发送同公钥、正常 stake 的 bond，确认得到 `ErrPublicKeyAlreadySet`。
   - 重置 sandbox 后重试同一笔正常 bond，确认进入交易池。
   - 动态结果：通过。测试 0.03s；日志出现正常 bond 被已有公钥阻断，重置后可进入交易池。
6. **M2-03**
   - 构造一笔合法签名交易，序列化后反复反序列化为独立 `*tx.Tx` 对象。
   - 构造 `TransactionsMessage` 并调用 `BasicCheck`，确认 1000 个副本全部处理。
   - 动态结果：通过。测试 3.27s；单副本基准和每百副本阶梯耗时未测。
7. **M2-04**
   - 在防火墙层发送 100 条当前高度、signer 属于委员会、签名不匹配的投票，确认前 100 条为 `Drop`。
   - 第 101 条确认返回 `DropButConsume`。
   - 在 network 层使用 `DropButConsume` validator 观察 `networkPipe` 收到 `GossipMessage`，说明本地处理继续发生。
   - 动态结果：通过。防火墙测试 0.38s，network 测试 0.05s。真实 consensus 多实例的 `verifyVote` 计数未做基准测量，保留为覆盖边界。

### 5.2 Low/Info 确认方式

- **M2-05（Low）**：采用手动确认。在本地 Testnet 配置中设置 `grpc.enable_wallet=true`，`grpc.basic_auth` 留空；调用 `ListWallets`/`GetWalletInfo`/`SetDefaultFee`，再调用 `GetMnemonic`。无密码管理方法可达，密钥读取方法要求密码。GUI 内部端口用同机进程重复。
- **INFO-01（Info）**：静态核对 `consensus/consensus.go:562-564` 与 `consensusv2/consensus.go:551-553` 均返回 `false`，`node/node.go:133-153` 始终选择 V1；不是有效发现。
- **K-01（上游已知问题）**：核对 `state/known_issues_test.go:15-24` 的 `t.Skip` 和注释即可，已有上游记录；不计入有效发现。

## 6. 动态验证与覆盖范围

- 在 Go 1.27.5 下执行 9 条测试，9 条通过，0 条失败，0 条超时；执行记录见 `poc-run.log`。
- 测试依赖现有测试辅助函数（如 `setup`、`setupRealExecution`、`setupCommitteeCheck`），在 Go 1.27.5 下编译通过。
- F-02 的 BLS 点运算测试编译并通过，生产代码未修改。
- M2-01 测试用包装状态让 `CommitBlock` 返回错误，隔离验证缓存投毒与公告忽略；真实状态判定假证书无效的过程由静态代码路径支撑。
- M2-04 的动态测试覆盖防火墙预算返回和 network 本地入队；consensus 多活跃实例的 `verifyVote` 次数和耗时未做基准测量。
- M2-05 为 Low 配置项，采用手动确认，步骤见 5.2。
- 未查询主网/测试网实时参数、当前 BlockVersion、委员会支持率或真实 Peer 状态。
- 未审计第三方 libp2p、SQLite、LevelDB、gnark-crypto 内部实现。
- 有效发现为 8 条：High 5、Medium 2、Low 1；动态结果未推翻静态判断，级别未调整。
