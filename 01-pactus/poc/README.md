# Pactus PoC 测试说明

- 复现环境要求：`go.mod` 锁定 Go 1.27.3，应使用 Go 1.27.3 或更高版本。
- 验证结果：2026-12-21 在 Go 1.27.5（`windows/amd64`）下执行 9 条测试，9 条通过，0 条失败，0 条超时。
- 执行记录：交付根目录的 `poc-run.log`。
- 测试只使用本地合成节点或单元测试数据，不连接公开网络。
- 测试文件名中的 `F-01`、`M2-01` 等编号与最终报告一致；文件内的 `TestM3...` 为测试函数名。

## 测试文件与结果

| 发现 | 文件 | 所在包 | 验证重点 | 结果 |
| --- | --- | --- | --- | --- |
| F-01 | `F-01_handler_proposal_test.go` | `sync` | 未来高度提案仍调用 `UpdateValidatorProtocolVersion` | 通过（1.61s） |
| F-01 | `F-01_firewall_future_proposal_test.go` | `sync/firewall` | 未来高度、签名不匹配的提案得到 `Propagate` | 通过（0.03s） |
| F-02 | `F-02_hello_rogue_key_test.go` | `sync` | rogue-key Hello 通过 `BasicCheck`，处理器写入目标地址 | 通过（1.61s） |
| F-03 | `F-03_block_version_gate_test.go` | `state` | 支持率不足时版本 5 区块通过验证并推进参数 | 通过（0.13s） |
| M2-01 | `M2-01_blocks_response_cache_poison_test.go` | `sync` | 三步响应后 H/H+1 缓存被占位，合法公告被忽略 | 通过（1.67s） |
| M2-02 | `M2-02_txpool_sandbox_rollback_test.go` | `txpool` | 失败 bond 留下幻影 validator，阻断正常首笔 bond | 通过（0.03s） |
| M2-03 | `M2-03_duplicate_transactions_test.go` | `sync/bundle/message` | 1000 个独立交易副本全部通过 `BasicCheck` | 通过（3.27s） |
| M2-04 | `M2-04_consensus_budget_test.go` | `sync/firewall` | 100 条 `Drop` 后返回 `DropButConsume` | 通过（0.38s） |
| M2-04 | `M2-04_drop_but_consume_test.go` | `network` | `DropButConsume` 结果下消息仍进入本地队列 | 通过（0.05s） |

## 复现方式

测试文件位于本目录 `poc/`，需要在 Pactus 基线提交 `04849a35496d8d852e47b73996dec8f05f899fcf` 的源码中运行。将测试文件复制到对应 Go 包的目录（例如 `F-01_handler_proposal_test.go` 放入 `sync/`，`F-03_block_version_gate_test.go` 放入 `state/`），在 Pactus 源码根目录执行：

```text
go test -mod=readonly -run '^TestM3F01FutureProposalUpdatesProtocolVersion$' -count=1 -timeout 60s -v ./sync
go test -mod=readonly -run '^TestM3F01FutureProposalPassesFirewall$' -count=1 -timeout 60s -v ./sync/firewall
go test -mod=readonly -run '^TestM3F02RogueKeyHelloUpdatesVictim$' -count=1 -timeout 60s -v ./sync
go test -mod=readonly -run '^TestM3F03BlockVersionUpgradeBypass$' -count=1 -timeout 60s -v ./state
go test -mod=readonly -run '^TestM3M2_01BlocksResponseCachePoison$' -count=1 -timeout 60s -v ./sync
go test -mod=readonly -run '^TestM3M2_02FailedBondPollutesTxPoolSandbox$' -count=1 -timeout 60s -v ./txpool
go test -mod=readonly -run '^TestM3M2_03DuplicateTransactionsPassBasicCheck$' -count=1 -timeout 120s -v ./sync/bundle/message
go test -mod=readonly -run '^TestM3M2_04ConsensusBudgetReturnsDropButConsume$' -count=1 -timeout 60s -v ./sync/firewall
go test -mod=readonly -run '^TestM3M2_04DropButConsumeQueuesLocalMessage$' -count=1 -timeout 60s -v ./network
```

## Low 与 Info 的确认方式

- **M2-05（Low）**：采用手动确认。在本地 Testnet 配置中设置 `grpc.enable_wallet=true`，保持 `grpc.basic_auth` 为空，启动节点后调用 `ListWallets`、`GetWalletInfo`、`SetDefaultFee`，再调用 `GetMnemonic`。无密码管理方法可达，密钥读取方法要求钱包密码。GUI 内部端口用同机进程重复。
- **INFO-01（Info）**：静态确认 `consensus/consensus.go` 与 `consensusv2/consensus.go` 的 `IsDeprecated()` 都返回 `false`，以及 `node/node.go` 的选择逻辑；不计入有效发现。
- **K-01（上游已知问题）**：`state/known_issues_test.go:15-24` 的 `t.Skip` 与注释说明了 subsidy 重复收款人条件；不计入有效发现。

## 执行记录

实际环境、测试命令、退出码和通过摘要见交付根目录的 `poc-run.log`。
