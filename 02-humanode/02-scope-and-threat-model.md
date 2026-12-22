# 02 审计范围与威胁模型

## 1. 范围

纳入范围：

- Humanode 自有的节点、运行时、pallet、precompile、EVM 集成、RPC 扩展与校验逻辑。
- Bioauth 准入、AuthTicket、nonce、验证人切换和 Robonode 交互。
- 节点密钥、session key、keystore、CLI 密钥命令与 Robonode 签名密钥管理。
- EVM 账户映射、原生与 EVM 余额、桥接 pot、1:1 兑换、领取和 vesting。
- RPC 默认值、方法级权限检查、ngrok/QR Code、EVM tracing 资源边界。
- P2P/共识装配、时间恢复、链规范、开发配置、构建与发布配置、辅助脚本和测试资产。

未纳入逐文件范围：

- 未修改的 Substrate/Frontier 上游实现。
- 生产链规范、生产节点部署、生产 RPC/代理/TLS、HSM/多签治理和发布凭据。
- 动态运行、链上压力测试和真实生物认证数据。

## 2. 资产

- 验证人 Bioauth 密钥、BABE/GRANDPA/ImOnline session 密钥、keystore 与签名能力。
- Robonode Ed25519 签名密钥和链上认可的公钥。
- 活体数据、FaceScan、Audit Trail 图像、FaceMap 加密材料、FaceTec 会话与设备凭据。
- AuthTicket、nonce、消耗记录、active 认证及验证人集合。
- 原生余额、EVM 余额、账户映射、桥接 pot、兑换状态、领取与归属状态。
- `Sudo`、root 调用、runtime WASM、链 ID、费用参数和验证人集合更新能力。
- P2P 节点身份、RPC 控制面、QR Code 中的连接地址、构建与发布产物。

## 3. 信任边界

1. 移动端/浏览器到节点 RPC：提交活体数据、调用 Bioauth 步骤、读取状态。
2. 节点到 Robonode：HTTP JSON、AuthTicket 签名、FaceTec 会话传递。
3. Robonode 到 FaceTec：出站请求、设备凭据、生物特征和数据库结果。
4. 外部客户端到 RPC：`DenyUnsafe`、监听地址、CORS、代理、ngrok 和 tracing 接口。
5. 验证人/root 到 runtime：root 调用、runtime 升级、固定验证人、封禁和桥接初始化。
6. 原生账本与 EVM：账户映射、余额、precompile、兑换和桥接 pot。
7. 源码到发布产物：依赖锁定、工具链、基础镜像、CI 动作、下载工具、签名和容器权限。

## 4. 主要攻击面

- AuthTicket 没有有效期、链标识和域标签，且 runtime 升级会清理旧 generation 的已消耗 nonce。
- 验证人集合由 bootnodes、Bioauth 和固定集合组合；固定验证人 ban 过滤不完整。
- Robonode HTTP 路由无认证、限流和出站超时，FaceTec 响应完整性依赖 TLS。
- RPC 方法级权限检查不一致；默认 `auto` 在本机监听时暴露全部方法。
- ngrok 或本机 TCP 转发器可能把本机 RPC 暴露给远端，并与 `auto` 组合。
- `Sudo`、root 存储修改与 `set_code` 没有运行时层的延时或多重控制。
- EVM tracing、`trace_filter` 和 debug 请求存在资源边界不完整。
- 默认链规范、开发模式和 `--dev` 使用预置开发账户及宽松 CORS。
- 构建与发布链的基础镜像、CI 动作、下载工具和发布产物固定不足。
- 测试资产包含测试助记词与种子，CI 日志会打印构建环境。
