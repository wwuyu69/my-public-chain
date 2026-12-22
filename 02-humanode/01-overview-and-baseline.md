# 01 项目概述与基线

## 1. 项目概述

Humanode 以生物特征活体认证作为 Sybil 抵抗基础。节点基于 Substrate，运行时集成 Frontier EVM、原生与 EVM 资产兑换、验证人 session 集合、Bioauth 准入和 Robonode 生物认证服务。

审计对象包括：

- 节点程序 `humanode-peer` 及其 CLI、服务装配、链规范和网络配置。
- Substrate 运行时、EVM/Frontier 配置、验证人 session 集合、Bioauth pallet 与资产相关 pallet。
- Robonode 服务、Robonode 客户端、生物认证与 FaceTec 客户端、签名与票据原语。
- 自定义 precompile、EVM 账户映射、余额、桥接、兑换、领取和归属逻辑。
- RPC 暴露面、追踪接口、辅助脚本、e2e 测试资产和运维密钥工具。
- 构建、容器、CI 与发布配置。

## 2. 审计基线

| 项目 | 基线值 |
| --- | --- |
| 分支 | `master` |
| 提交 | `aa2c8704a9dc6d3c514748c7a2c5d8eabc9cb852` |
| Rust | `nightly-2024-05-10` |
| Rust target | 包含 `wasm32-unknown-unknown` |
| Cargo workspace | `members = ["crates/*"]`，resolver 2 |
| `Cargo.lock` | 格式版本 3 |
| Substrate fork | 标签 `locked/polkadot-v0.9.43-2025-03-22`，lockfile 固定提交 `8afcafd721d31939e4dee7b779f152ab9eb1c8be` |
| Frontier fork | 标签 `locked/polkadot-v0.9.43-2025-03-22`，lockfile 固定提交 `ff7ccb16c96b3fab014b4d9fbd4561dcdd794c0b` |
| Node | `.node-version` 为 `16` |
| Yarn | `yarn@3.6.1` |
| 构建入口 | `cargo run -- --dev`；`cargo build --locked --workspace --release`；容器内 `cargo build --release --locked --workspace` |
| 支持平台 | README 标注 Linux/macOS；CI 将 Windows 标为 `isBroken: true` 并过滤 |
| 容器产物 | `humanode-peer`、`robonode-server`、`robonode-keygen` |
| EVM chain id | 5234 |
| EVM gas 上限 | 每块 60,000,000 gas |
| EVM 固定 gas price | `715_000_000_000_000` |
| 验证人上限 | `MAX_AUTHENTICATIONS = 3072`；`MAX_AUTHORITIES = 3072`；`MaxBootnodes = 16` |
| 认证有效期 | 7 天 |
| 预编译 | 24 个注册地址，对应 6 个预编译相关 crate（其中 1 个为工具库） |
| 根 crate 数量 | 68 |

## 3. 构建与依赖约束

- 发布 CI 配置与容器构建使用 `--locked` 语义；依赖解析由 `Cargo.lock` 固定。
- 容器构建阶段为 Rust 镜像，运行阶段为 Debian 镜像；构建阶段会下载 protoc，并配置 SSH agent mount。
- 发布 CI 配置默认不启用 `runtime-benchmarks`、`try-runtime`、`evm-tracing`。
- 开发配置和测试配置会使用预置开发账户、Sudo 账户和已知开发密钥；生产链规范不在仓库中。
- `utils/checks/require-fork-deps` 检查依赖是否直接指向 paritytech 仓库，用于约束 fork 依赖来源。

## 4. 审计方法与限制

- 本包基于静态代码、清单、配置、脚本和仓库内帮助快照。
- 未构建、未安装依赖、未联网、未拉取代码、未启动容器或虚拟机。
- 未执行动态 PoC；所有动态验证均标注为未执行。
- 上游 Substrate/Frontier 源码未在仓库内 vendored，涉及网络队列、共识容量、EIP 交易路径和 RPC 行为的结论需要锁定版本源码核对。
- 生产链规范、实际 RPC/代理/TLS、root 治理、日志、容器运行参数和发布凭据不在本包可见范围内。
