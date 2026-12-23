# 范围与基线

## 项目基线

| 项目 | 结果 |
| --- | --- |
| 仓库分支 | `master` |
| 提交哈希 | `c1a69f65df2228ce26b7d1c2360b472ef79fc55c` |
| 源码差异 | `GIT_TERMINAL_PROMPT=0 git diff --name-only` 为空 |
| 项目目录 | 项目根目录 |
| 主语言 | Scala，含 Java/Scala 混合模块 |
| 构建工具 | sbt `1.11.1` |
| Scala 版本 | 默认 `2.12.20`；模块交叉版本 `2.13.18` |
| Java 目标 | 编译目标 Java 8；容器构建和运行使用 Temurin 11 |
| 主入口 | `org.ergoplatform.ErgoApp`，入口文件 `src/main/scala/org/ergoplatform/ErgoApp.scala` |

我没有修改、覆盖或删除源码文件。

## 审计范围

- 根节点程序：启动组装、节点视图、历史、UTXO/摘要状态、内存池、挖矿、P2P、REST/RPC、配置、索引、再发行和辅助服务。
- `avldb`：AVL+ 持久化适配、版本化 LevelDB、回滚、快照导出导入、manifest/subtree 序列化。
- `ergo-core`：交易与区块模型、eUTXO 验证、区块头、ADProofs、扩展、NiPoPoW、验证规则、参数和状态上下文。
- `ergo-wallet`：密钥存储、加解密、助记词、签名解释器、交易构造、地址、盒选择和资产处理。
- 配置与供应链：`src/main/resources/application.conf`、`mainnet.conf`、`testnet.conf`、`build.sbt`、`project/`、`Dockerfile`、`.dockerignore`、`.github/workflows/` 和 `ci/`。
- 只读检查源码、配置、构建声明、调用链、Git 基线和目录结构。

## 关键模块

| 范围 | 关键路径 | 作用 |
| --- | --- | --- |
| 启动与组装 | `src/main/scala/org/ergoplatform/ErgoApp.scala` | 配置读取、Actor 系统、网络控制器、节点视图、HTTP 服务、挖矿 Actor |
| 节点视图 | `src/main/scala/org/ergoplatform/nodeView/ErgoNodeViewHolder.scala` | history、state、wallet、mempool 组合与分叉回滚 |
| 历史与验证 | `src/main/scala/org/ergoplatform/nodeView/history/` | 区块头链、区块体、ADProofs、扩展、快照、裁剪和持久化 |
| UTXO 状态 | `src/main/scala/org/ergoplatform/nodeView/state/` | UTXO 集、摘要状态、ADProofs、快照和状态上下文 |
| 内存池 | `src/main/scala/org/ergoplatform/nodeView/mempool/` | 未确认交易、排序、费用统计、失效和清理 |
| 挖矿 | `src/main/scala/org/ergoplatform/mining/`、`ergo-core/src/main/scala/org/ergoplatform/mining/` | 候选区块、Autolykos、难度、外部矿工、存储租金认领 |
| P2P | `src/main/scala/org/ergoplatform/network/`、`ergo-core/src/main/scala/org/ergoplatform/network/` | 握手、消息帧、对端管理、同步、modifier 下载、快照和 NiPoPoW |
| REST/RPC | `src/main/scala/org/ergoplatform/http/` | Akka HTTP 路由、认证、CORS、脚本、交易、钱包、挖矿和节点接口 |
| 配置与安全 | `src/main/scala/org/ergoplatform/settings/`、`src/main/resources/application.conf` | 网络类型、绑定、API Key、CORS、钱包、状态模式、检查点、内存池和挖矿开关 |
| AVL+ 存储 | `avldb/src/main/scala/scorex/crypto/authds/avltree/batch/`、`avldb/src/main/scala/scorex/db/` | 版本化树存储、回滚、快照、数据库和序列化 |

## 威胁模型摘要

- **共识与验证**：头部版本和 PoW、难度、区块 section 绑定、eUTXO 规则、资产守恒、脚本证明、成本、检查点和状态模式差异。
- **P2P**：消息长度与计数、未知消息码、对端表污染、同步和惩罚、快照与 NiPoPoW 门槛、交易缓存和入站缓冲资源。
- **REST/RPC**：认证覆盖、默认 Key、绑定、CORS、请求边界、脚本执行、交易提交、挖矿 solution、钱包敏感响应和错误信息。
- **状态存储**：AVL+ 根哈希与树高、快照 manifest/subtree、ADProofs、版本化数据库、回滚、崩溃恢复和索引一致性。
- **钱包与密钥**：密钥文件选择、PBKDF2/AES-GCM、助记词清理、锁定和解锁、签名消息、交易构造、找零、资产燃烧和钱包回滚。
- **配置与依赖**：默认值、临时文件、核心依赖版本、构建工具、容器镜像、GitHub Actions 和发布凭据。

## 排除项

- 线上节点、真实网络对端、真实资金钱包、生产 RPC、生产密钥和外部基础设施。
- `sigma-state`、`scrypto`、Akka、LevelDB、Scorex 基础类和 `withAuth` 的内部实现。
- 构建产物、二进制、缓存、真实数据库和真实助记词、私钥、API Key、Token、网络地址。
- 动态行为、编译、单元测试、集成测试、引导测试、容器运行和网络交互。
- 真实 GitHub 仓库 secret 可见性、分支保护、企业权限和 CI 运行环境。

所有路径均相对项目根目录。
