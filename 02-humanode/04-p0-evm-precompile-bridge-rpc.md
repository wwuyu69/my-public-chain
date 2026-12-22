# 04 P0：EVM、预编译、桥接与 RPC

## F-10：RPC 安全子集方法触发外部请求，默认 `auto` 在本机暴露全部方法

- 严重性：中。
- 状态：代码确认；需动态验证。
- 位置：`crates/humanode-rpc/src/lib.rs:254-394`、`crates/bioauth-flow-rpc/src/lib.rs:381-452`、`crates/author-ext-rpc/src/lib.rs:92-137`、`utils/e2e-tests/bash/fixtures/help-output/help.stdout.txt:34-56`。
- 描述：`authorExt_setKeys`、Bioauth 写方法和步骤方法有 `DenyUnsafe` 检查；FaceTec 会话令牌查询、设备参数 V2 查询、`bioauth_status`、`authorExt_getValidatorPublicKey`、EVM 方法和 `debug/trace` 方法不调用该检查。默认 `--rpc-methods=auto` 在 localhost 监听时暴露全部方法。
- 影响：若 RPC 被不可信客户端访问，外部调用方法可消耗 Robonode/FaceTec 配额；本机暴露时，具有本机访问的进程可调用本地签名和 Bioauth 写方法。CORS、反向代理和监听地址决定浏览器与远端访问范围。
- 证据：方法级 `DenyUnsafe` 调用差异；无认证中间件；默认帮助文本；Bioauth 与 AuthorExt 的本地密钥和外部请求路径。
- 验证方案：隔离环境启动测试节点，分别以 `auto`、`safe`、`unsafe` 调用上述方法，并记录本地 mock 服务的出站请求；核对生产 RPC 绑定、CORS、代理和方法白名单。
- 修复建议：为所有有副作用或外部请求的方法增加 `DenyUnsafe` 或认证；使用显式方法白名单；启用限流、访问控制和 RPC 代理；避免把本地签名方法暴露给不可信客户端。

## F-11：ngrok/本机转发与 `auto` 组合可能远端调用不安全 RPC

- 严重性：高（配置前提）。
- 状态：配置前提；需上游核对/部署确认。
- 位置：`crates/humanode-peer/src/rpc_url.rs:21-28`、`crates/humanode-peer/src/rpc_url.rs:61-124`、`crates/humanode-peer/src/qrcode.rs:20-37`、`utils/e2e-tests/bash/fixtures/help-output/help.stdout.txt:48-56`。
- 描述：节点支持从 ngrok 隧道获取 RPC URL 并放入 Web App QR Code。默认 RPC 仅监听本机，`--rpc-methods=auto` 帮助文本描述为 localhost 监听时暴露全部方法。若 ngrok agent 在本机转发到该 RPC，远端经隧道连接时，节点侧可能仍按 localhost 监听授予全部方法。
- 影响：条件同时满足时，远程客户端可调用 `authorExt_setKeys`、Bioauth 写方法等 `DenyUnsafe` 方法；`authorExt_setKeys` 会让节点使用本地 Bioauth 密钥签名提交 session 密钥。若启用 `--rpc-methods=safe`、反向代理方法白名单、认证或禁用 ngrok，问题不成立。仅节点未暴露到远端时，风险限于本机。
- 证据：ngrok URL 探测与 QR Code 路径；帮助文本的 `auto` 语义；`authorExt_setKeys` 的 `DenyUnsafe` 检查和本地签名逻辑；`qrcode` 的 info 日志输出。仓库内未见按连接来源的二次方法过滤。
- 验证方案：本地 TCP 转发器模拟 ngrok，节点监听回环并保留 `auto`，从隔离测试网段调用 `authorExt_setKeys`；对照 `safe` 与直接外网绑定。需核对上游 `auto` 判定方式。
- 修复建议：不要在 ngrok 场景使用 `auto`；使用 `--rpc-methods=safe` 并部署显式方法白名单代理；移除或禁用远程 `authorExt_setKeys`；为 RPC 增加认证和限流；避免在日志中打印包含公网 RPC URL 的 QR Code。

## F-12：CurrencySwap extrinsics 运行时权重为零

- 严重性：中。
- 状态：代码确认。
- 位置：`crates/humanode-runtime/src/lib.rs:643-648`、`crates/pallet-currency-swap/src/weights.rs:14-22`、`crates/pallet-currency-swap/src/lib.rs:97-170`。
- 描述：`pallet_currency_swap::Config::WeightInfo` 在 runtime 中配置为 `()`，两个 swap extrinsic 的权重实现返回零；调用会进行原生余额提款、EVM 余额读写、桥接 pot 更新和事务层包装。
- 影响：交易费与权重计量未反映实际数据库/状态操作，可能形成低成本的资源消耗面；实际影响取决于基础交易费、区块打包和调用频率。
- 证据：运行时配置、权重实现和 call 内部状态变化。
- 验证方案：隔离 runtime 检查 `GetDispatchInfo` 权重，执行业务路径记录实际 DB 读写，对照 `pallet_native_to_evm_swap` 的录入权重。
- 修复建议：为该 pallet 提供或接入实际 benchmark 权重，补充回归测试并检查交易费覆盖。

## F-13：debug/trace RPC 未受 `DenyUnsafe` 约束，资源边界不完整

- 严重性：中。
- 状态：代码确认；需动态验证。
- 位置：`crates/humanode-rpc/src/lib.rs:376-394`、`crates/evm-tracing-rpc/src/debug/mod.rs:53-135`、`crates/evm-tracing-rpc/src/trace/mod.rs:78-123`、`crates/evm-tracing-rpc/src/debug/handler.rs:56-180`、`crates/evm-tracing-rpc/src/debug/handler.rs:692-720`。
- 描述：Debug/Trace 模块只在 `--tracing-mode` 下注册，但注册后不调用 `DenyUnsafe`；`trace_filter` 不限制区块范围；`debug_traceCall` 直接使用调用者提供的 gas；debug 请求在取得共享 permit 前就会 spawn 任务，请求通道为无界命名通道，没有逐请求超时；`raw_max_memory_usage` 只覆盖 raw tracing，未覆盖 callTracer/Blockscout 的 call-list 路径。
- 影响：启用 tracing 且 RPC 可达时，`safe` 方法集仍可调用高成本追踪接口，造成 CPU、内存、队列或外部时间消耗。
- 证据：`DenyUnsafe` 缺失、无界区块范围、gas 未裁剪、通道与 permit 顺序、内存上限的分支差异。
- 验证方案：隔离副本启用 `evm-tracing` 和 `--tracing-mode`，使用 `safe` RPC、大范围 `trace_filter` 和大 gas `debug_traceCall`，记录许可占用、响应时间与内存；使用短超时。
- 修复建议：为所有 tracing 方法增加 `DenyUnsafe` 或独立认证；限制区块范围、gas 和输出大小；设置超时、有界队列和每请求并发上限；为 call-list 路径增加内存预算。

## F-14：EIP-2 low-`s` 检查未覆盖 pre-log 交易路径

- 严重性：中。
- 状态：疑似；需上游核对。
- 位置：`crates/humanode-runtime/src/lib.rs:965-988`、`crates/humanode-runtime/src/eth_low_s.rs:16-23`、`crates/humanode-runtime/src/tests/eth_low_s.rs:144-227`。
- 描述：本地代码在 `check_self_contained` 中对 Legacy、EIP-2930、EIP-1559 检查 low-`s`；代码注释说明 `pallet_ethereum::on_initialize` 的 pre-log 交易路径会恢复 signer 但不经过该检查。该路径是否影响交易有效性或状态，取决于 Frontier 上游。
- 影响：若 pre-log 路径可影响交易接受或状态恢复，EIP-2 的签名可塑性约束存在覆盖缺口；若该路径只处理已通过其他校验的交易日志，则影响有限。
- 证据：low-`s` 检查位置与 TODO；测试只覆盖 self-contained 路径；本地无 Frontier 源码。
- 验证方案：核对锁定 Frontier 的 pre-log 实现；在隔离副本用 high-`s` Legacy/EIP-2930/EIP-1559 交易分别走 self-contained 与 pre-log 路径，记录 signer 恢复和区块状态。
- 修复建议：把 low-`s` 校验放入统一 signer 恢复或交易校验入口，覆盖 pre-log 路径；补充跨通道路由测试。
