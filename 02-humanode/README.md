# Humanode 静态安全审计交付包

## 审计对象

本包为 Humanode 仓库的纯静态安全审计成果，覆盖生物认证准入、验证人身份、运行时特权、EVM 与预编译、跨域兑换、RPC、P2P/共识、时间恢复、链规范、构建发布配置、辅助脚本和运维密钥工具。

- 代码基线：分支 `master`，提交 `aa2c8704a9dc6d3c514748c7a2c5d8eabc9cb852`。
- Rust：`nightly-2024-05-10`。
- Cargo：workspace 成员 `crates/*`，`Cargo.lock` 格式版本 3。
- Node/Yarn：Node `16`，Yarn `3.6.1`。
- 审计方式：静态代码与配置核对。
- 动态 PoC：已执行 0 条，未执行 18 条。
- 平台限制：构建与运行需要 Linux/macOS 环境；本环境未提供构建条件。

## 发现统计

最终有效候选 18 条：

- 高：2 条（F-01、F-11）。
- 中：14 条（F-03 至 F-10、F-12 至 F-17）。
- 低：2 条（F-18、F-19）。

F-02 并入 F-01，不再单独计数；F-04、F-14 保持疑似；F-18 仅记录测试资产脱敏类别，不包含测试助记词或种子原文；F-19 按低严重性和凭据暴露面记录。F-01 与 F-11 均带有明确前提，不作为无条件可利用结论。

## 文件索引

- [01-overview-and-baseline.md](01-overview-and-baseline.md)：项目概述、审计范围、基线与构建约束。
- [02-scope-and-threat-model.md](02-scope-and-threat-model.md)：范围边界、资产、信任边界与攻击面。
- [03-p0-identity-access-key-robonode-runtime.md](03-p0-identity-access-key-robonode-runtime.md)：身份、准入、密钥、Robonode 与运行时特权。
- [04-p0-evm-precompile-bridge-rpc.md](04-p0-evm-precompile-bridge-rpc.md)：EVM、预编译、桥接资产与 RPC。
- [05-p1-network-consensus-config-supplychain.md](05-p1-network-consensus-config-supplychain.md)：网络/共识、时间恢复、链规范与供应链。
- [06-findings-summary.md](06-findings-summary.md)：发现汇总、严重性与复核处理。
- [07-audit-report.md](07-audit-report.md)：完整审计报告。
- [08-verification-status-and-plan.md](08-verification-status-and-plan.md)：验证状态与可复现验证方案。
- [09-assumptions-and-open-items.md](09-assumptions-and-open-items.md)：假设核销与待确认事项。
- [10-remediation-guidance.md](10-remediation-guidance.md)：分项修复建议。

## 验证状态

18 条发现均只有静态证据，均未执行 PoC；其中 15 条需隔离的 Linux/Rust/Docker 环境（不含 F-09），4 条需上游源码核对，14 条需部署侧确认（含 F-04），1 条需测试资产净化。分类可以重叠；隔离环境统计按逐项状态标签计数，判定口径见 08-verification-status-and-plan.md。

## 使用限制

本包不包含生产链规范、生产 root 治理、实际 RPC/代理/TLS 配置、日志留存、容器运行参数或发布凭据。涉及上游 Substrate/Frontier、生产部署和动态运行行为的结论，均标注为需核对、需部署确认或需动态验证。

本包未包含运行中的漏洞利用结果，不将静态推断写成动态验证结论。
