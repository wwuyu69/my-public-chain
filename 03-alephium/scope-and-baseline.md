# 范围与基线

## 审计对象

- 对象：Alephium 节点参考实现源码。
- 分支：`master`。
- 固定提交：`29da7fe23ccf8e7a07e2c008aa53082c487e264c`。
- 语言：Scala `2.13.18`。
- 构建工具：sbt `1.11.5`。
- Java 要求：源码说明为 Java 11+；应用容器使用 Java 17 运行时。
- 应用入口：`org.alephium.app.Boot`。
- 构建方式：Makefile 与 sbt 构建，包含 assembly、package、docker、unit-test 和 integration-test 目标。
- 构建依赖清单：`build.sbt`、`project/build.properties`、`project/plugins.sbt`、`project/Dependencies.scala`。

## 版本与配置文件

- 项目说明文件：`README.md`。
- Java 选项：`.jvmopts`、`.sbtopts`。
- 容器编排：`docker/docker-compose.yml`、`docker/docker-compose.explorer.yml`、`docker/docker-compose.gpu-miner.yml`。
- 发布镜像定义：`docker/release/Dockerfile.release`、`docker/release/Dockerfile.tools.release`。
- 节点配置模板：`flow/src/main/resources/system_prod.conf.tmpl`、`flow/src/main/resources/network_mainnet.conf.tmpl`、`flow/src/main/resources/network_testnet.conf.tmpl`。
- 钱包配置：`wallet/src/main/resources/application.conf`。

## 审计模块范围

| 模块 | 职责 | 主要源码位置 |
|---|---|---|
| 交易/UTXO/BlockFlow | 交易模板、输入输出、双花检查、内存池、区块模板 | `flow/src/main/scala/org/alephium/flow/validation/`、`flow/src/main/scala/org/alephium/flow/core/`、`flow/src/main/scala/org/alephium/flow/mempool/`、`protocol/src/main/scala/org/alephium/protocol/model/` |
| 虚拟机/合约 | 指令执行、gas、余额、合约状态、Ralph 编译 | `protocol/src/main/scala/org/alephium/protocol/vm/`、`ralph/`、`ralphc/` |
| 共识/PoW/PoLW | 工作量、难度、时间戳、区块奖励与发行 | `protocol/src/main/scala/org/alephium/protocol/mining/`、`flow/src/main/scala/org/alephium/flow/core/` |
| 钱包/密钥 | 助记词、BIP32、AES 钱包文件、解锁、路径与签名流程 | `wallet/src/main/scala/`、`crypto/src/main/scala/org/alephium/crypto/` |
| 存储/世界状态 | RocksDB、稀疏 Merkle 树、暂存、版本、状态索引 | `io/src/main/scala/`、`flow/src/main/scala/org/alephium/flow/io/`、`protocol/src/main/scala/org/alephium/protocol/vm/` |
| RPC/API/WS | 路由、API key、CORS、错误处理、WebSocket、指标 | `app/src/main/scala/org/alephium/app/`、`api/src/main/scala/`、`http/src/main/scala/`、`ws/src/main/scala/` |
| P2P/同步/发现 | TCP/UDP、握手、消息解析、邻居管理、同步与限速 | `flow/src/main/scala/org/alephium/flow/network/`、`protocol/src/main/scala/org/alephium/protocol/message/` |
| 启动/配置/部署 | 启动装配、配置解析、日志、容器与发布文件 | `app/src/main/scala/org/alephium/app/`、`flow/src/main/scala/org/alephium/flow/setting/`、`docker/`、`project/` |

## 读取方式与边界

我以只读方式检查关键入口、核心实现、配置模板、容器文件和测试辅助文件，未递归遍历完整源码树，未统计全仓库行数。对仓库之外的依赖实现、运行时服务、网络节点、镜像和发布制品没有做检查或执行。

本次审计只检查当前项目源码和本交付包内容，没有读取其他项目或发布目标目录。源码文件未做修改；审计输出仅用于本隔离交付包。

## 基线完整性

- 固定提交与分支作为全部发现的统一基线。
- 源码证据以相对项目根目录的路径和行号引用。
- 本报告不包含远程仓库地址、环境变量值、API key、私钥、令牌或真实网络地址。
- 构建与环境验证的限制见[环境与验证限制](environment-and-limitations.md)和[PoC 说明](poc.md)。
