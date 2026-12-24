# Rusk 节点项目交付 README

## 项目

- 项目：`05-dusk-rusk`
- 对象：Rusk / Dusk 节点与智能合约栈
- 基线：`master` 分支，提交 `311cc64df1018a9960babd19bc2b6d2e7bc3d4f3`
- 报告状态：最终

## 审计范围

- Rust workspace 中的节点、网络、共识、VM、钱包、数据驱动和证明相关模块。
- HTTP、RUES、WebSocket、GraphQL、静态资源路由和访问策略。
- UDP/Kadcast、消息解析、DataBroker、节点链服务。
- 归档模式的历史查询、SQLite/RocksDB 使用边界。
- 配置、TLS、默认监听面、Dockerfile、构建入口和预编译 WASM 资产。

未纳入范围：未展开的 `contracts` 子模块、外部 registry crate 源码、浏览器前端、真实节点和真实链状态。

## 静态审计限制

本次审计为纯静态审阅，未安装 Rust/Cargo、Make、Clang/GCC、Docker、WSL 或 Deno，未构建、未测试、未启动节点或容器、未连接真实网络。动态 PoC 数量为 0。

## 发现统计

| 项目 | 数量 |
| --- | --- |
| 有效发现 | 13 |
| 高危 | 2 |
| 中危 | 7 |
| 低危 | 4 |
| 条件性/疑似 | 1 |
| 排除 | 0 |
| 待验证线索 | 1 |

高危项集中在数据驱动 Wasmtime 资源控制和 UDP `GetResource` 反射/放大路径。中危项覆盖主 HTTP 的 TLS 配置降级、构建输入与预编译资产绑定、流式 feeder、WebSocket 生命周期、GraphQL 查询限制、归档历史查询和 ACL 覆盖范围。

## 报告入口

- [完整审计报告](audit-report.md)

报告包含逐条发现、条件性问题、待验证线索、已核查无问题点和静态验证限制。
