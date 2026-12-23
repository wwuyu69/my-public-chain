# 环境与限制

我核查了本机工具环境，并记录静态审计的限制和依赖边界。

## 检查环境

| 项目 | 结果 |
| --- | --- |
| 操作系统 | Windows NT `10.0.19041.0`，`AMD64` |
| Git | `2.56.1.windows.2` |
| JDK / javac | 未在 PATH 中发现；`JAVA_HOME`、`JDK_HOME` 未设置 |
| sbt | 未在 PATH 中发现；`SBT_HOME` 未设置 |
| Scala / scalac | 未在 PATH 中发现 |
| Coursier | 未在 PATH 中发现 |
| Docker | 未在 PATH 中发现；Docker Desktop 默认 CLI 位置未见 |
| Podman | 未在 PATH 中发现 |
| WSL | 未在 PATH 中发现；系统位置 `wsl.exe` 不存在 |
| 容器或虚拟机 | 未启动 |
| 网络 | 未使用 |
| 工具安装 | 未执行 |

## 静态审计限制

- 未编译项目，未执行单元测试、属性测试、集成测试和引导测试。
- 未启动节点，未运行钱包，未连接 P2P 对端，未调用 REST/RPC。
- 未执行动态 PoC，动态 PoC 数量为 0 条。
- 未进行内存测量、崩溃复现、时序竞争测试、真实网络交互或实际响应大小验证。
- 未审计 `sigma-state`、`scrypto`、Scorex 基础类、Akka、LevelDB 和 `withAuth` 内部实现。
- 未检查真实 GitHub 仓库的 secret 可见性、分支保护、组织权限和 CI 运行环境；F-22 因此标记为条件性/未验证外部环境。
- 未检查生产节点、真实钱包、真实密钥、真实 API Key、Token、主机或网络地址。敏感值在本交付包中使用 `<REDACTED>` 表示。

## 依赖边界

| 依赖 | 版本 | 边界 |
| --- | --- | --- |
| `sigma-state` | `6.0.7` | ErgoScript/Sigma AST、解释器和序列化；仅检查仓库内调用点和版本声明 |
| `akka` | `2.6.10` | Actor 和 HTTP 运行基础；未审计内部实现 |
| `akka-http` | `10.2.4` | HTTP 路由与实体处理；未审计内部实现 |
| `circe` | `0.14.15` | JSON 编解码；未审计内部实现 |
| `scrypto` | `3.1.1` | AVL+ 和哈希基础；`avldb` 重点检查仓库内包装 |
| `leveldbjni-all` / `org.iq80.leveldb` | `1.18.3` / `0.12` | 数据库实现；检查仓库内版本化存储和写入边界 |
| `logback-classic` | `1.3.5` | 日志输出；未审计内部实现 |

构建声明中，`SIGMASTATE_VERSION` 可覆盖核心 `sigma-state` 版本；测试依赖使用 `scalacheck 1.14.+` 和 `async-http-client 2.6.+`。这些问题见 F-21。

## 条件性判断

- F-01 的协议语义需要与规范和其他实现交叉确认。
- F-03、F-04、F-05、F-06、F-08、F-11、F-13、F-17、F-20、F-21、F-22、F-23 依赖故障、特定配置、本地环境或外部环境。
- F-22 明确标记为条件性/未验证外部环境，不作为已确认事实。
- F-09、F-10、F-11、F-12 的请求入口均已静态定位；F-09、F-10 的直接分配链和 F-11 的默认认证路径证据充分，F-12 的资源耗尽幅度未动态验证并因此降为中危。
- F-02 的递归解析和异常传播链已静态定位，未动态触发 `StackOverflowError`。

## 脱敏

本交付包不包含真实私钥、助记词、API Key、Token、Cookie、真实 IP、环境变量值或认证请求头。需要表示敏感内容时使用 `<REDACTED>`。所有源码路径均相对项目根目录。
