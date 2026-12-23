# Alephium 节点静态安全审计

审计对象为 Alephium 节点参考实现的源码，基线为 `master` 分支提交 `29da7fe23ccf8e7a07e2c008aa53082c487e264c`。我以只读方式检查了交易与 UTXO、虚拟机与合约、共识与 PoLW、钱包与密钥、存储与状态树，以及 RPC/API/WS、P2P 与同步发现、启动配置和部署文件。

最终确认 20 条静态发现：6 条中危、14 条低危、0 条高危、0 条严重发现。全部发现均为“纯静态，受限未动态验证”。当前环境缺少 `java`、`sbt`、`docker`、`wsl`。动态 PoC 执行 0 条；未执行、未构建、未运行单测、未启动节点、未建立 P2P 会话、未启动容器或虚拟机。

- [审计报告](audit-report.md)
- [最终发现清单与详情](findings.md)
- [范围与基线](scope-and-baseline.md)
- [环境与验证限制](environment-and-limitations.md)
- [PoC 说明](poc.md)
- [修复建议](remediation.md)
- [交付文件清单](deliverable-manifest.md)

本包中包含的源码路径均相对项目源码根目录。报告不包含 API key、私钥、令牌、真实 IP 或本地绝对路径。
