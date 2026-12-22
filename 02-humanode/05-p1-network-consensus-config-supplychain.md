# 05 P1：网络、共识、配置与供应链

## 网络与共识基线

- `humanode-peer` 通过 `FullNetworkConfiguration::new(&config.network)` 继承 `sc-network` 配置，只追加 GRANDPA notification protocol；仓库内未见自定义 request-response protocol、peer 集合、节点发现或 peer scoring。
- P2P 身份、地址校验、节点发现、请求限流、同步队列、超时与 peer 评分由锁定的 `sc-network`/libp2p 实现提供；仓库内没有上游源码。
- 仓库帮助快照记录默认 `--out-peers 8`、`--in-peers 32`、`--max-parallel-downloads 5`、`--max-blocks-per-request 64`、`--sync` 默认 `full`。
- 网络层 P2P bootnodes 与链上 `Bootnodes` 是两套语义；开发、local 和 benchmark 链规范的网络 bootnodes 为空，链上 bootnodes 为开发账户。

## F-04：验证人容量上限之和超过共识层 `MaxAuthorities`

- 严重性：中。
- 状态：疑似；需上游核对；需部署确认。
- 位置：`crates/humanode-runtime/src/constants.rs:35-67`、`crates/humanode-runtime/src/lib.rs:313-371`、`crates/humanode-runtime/src/lib.rs:562-584`、`crates/pallet-humanode-session/src/lib.rs:242-284`。
- 描述：bootnodes 上限 16、Bioauth 上限 3072、固定集合上限 3072，去重前候选可达 6160；BABE/GRANDPA 的 `MaxAuthorities` 为 3072。`next_authorities` 没有总量截断。上游 session/BABE 对超出上限的集合是截断、返回错误还是其他行为，仓库内没有源码。
- 影响：若上游未在上层截断，集合满载时可能造成共识层与 session 层不一致、区块生产异常或其他容量问题；实际影响待上游版本确认。
- 证据：各上限常量与 `next_authorities` 串联逻辑；本地无 vendored Substrate/Frontier 源码。
- 验证方案：按锁定上游版本核对 `pallet_session`、`pallet_babe`、`pallet_grandpa` 的边界行为；隔离 runtime 中填充 3072/3073 个身份，检查 queued keys 和 authorities。
- 修复建议：将总候选数限制在共识层上限内，或使 `MaxAuthorities` 与总上限一致；增加边界测试。

## F-15：时间恢复公式未使用复活后经过时间，可能冻结或回退时间

- 严重性：中。
- 状态：代码确认；需动态验证。
- 位置：`crates/humanode-peer/src/time_warp.rs:41-65`、`crates/humanode-peer/src/service/inherents.rs:48-60`、`crates/humanode-peer/src/service/inherents.rs:80-92`、`crates/humanode-runtime/src/lib.rs:377-381`。
- 描述：`apply_time_warp` 计算 `time_since_revival`，但 `warped_timestamp` 使用 `fork_timestamp + warp_factor` 这个常量，`time_since_revival` 只进入日志。真实时间超过该常量时，函数持续返回同一时间；真实时间尚未超过时返回真实时间。该结果同时用于出块和导入 inherent。
- 影响：按现有公式，时间恢复模式下时间不会随后续时间推进，可能低于上一块时间戳，与 runtime 3 秒最小间隔和 BABE 槽位边界冲突，影响恢复链的出块和同步。
- 证据：代码公式、未使用的经过时间变量、两个 inherent 调用点、时间戳最小间隔。
- 验证方案：隔离副本用合成时间点测试复活前、复活后、超过目标时间后的返回值，检查单调性与恢复流程目标公式。
- 修复建议：明确时间恢复公式，使用复活后经过时间与 warp factor 推进；定义上界、恢复条件和回滚策略；添加单元测试和时间轴集成测试。

## F-16：默认链规范与 `--dev` 使用已知开发 Sudo/密钥并允许全部 CORS

- 严重性：中。
- 状态：配置前提；需部署确认。
- 位置：`crates/humanode-peer/src/cli/root.rs:45-53`、`crates/humanode-peer/src/chain_spec.rs:97-186`、`crates/humanode-peer/src/chain_spec.rs:204-239`、`utils/e2e-tests/bash/fixtures/help-output/help.stdout.txt:151-154`。
- 描述：空 `--chain` 与 `local` 使用 local testnet；开发、local、benchmark 规范使用预置开发账户作为 Sudo。`--dev` 设置 `--chain=dev`、`--force-authoring`、`--rpc-cors=all`、`--alice`、`--tmp`。仓库内没有生产链规范。
- 影响：生产部署若遗漏 `--chain` 或直接使用 `--dev`，会运行带已知 Sudo/开发密钥的测试链并叠加宽松 CORS；若同时暴露 RPC，风险与 F-11/F-09 叠加。
- 证据：链规范加载分支、开发链规范、帮助文本；生产链规范不在仓库。
- 验证方案：隔离环境分别以空 `--chain`、`--dev` 和显式生产规范启动，检查链类型、Sudo、开发账户、CORS 和网络绑定；生产场景需部署侧提供真实链规范。
- 修复建议：生产部署强制显式链规范与配置校验；禁止在生产启动参数中使用 `--dev`；生产链规范移除开发账户；CORS 使用明确来源列表；对启动参数进行审查。

## F-17：构建发布供应链固定不足，容器默认运行用户缺少约束

- 严重性：中。
- 状态：代码/配置确认；需部署确认。
- 位置：`Dockerfile:1-56`、`Dockerfile:64-78`、`docker-bake.hcl:1-31`、`.github/workflows/build.yml:35-152`、`.github/workflows/docker.yml:29-107`、`.github/scripts/build_env/ubuntu.sh:9-22`、`.github/scripts/protoc.sh:26-33`、`.github/workflows/code.yml:153-187`、`utils/make-release-archive:18-26`。
- 描述：基础镜像使用标签而非 digest；构建阶段下载 protoc 未校验哈希；使用 `ssh-keyscan` 与 SSH agent mount；最终镜像没有 `USER`；运行时安装 curl/jq；CI 配置使用主版本动作标签；mold、protoc 与 CI 工具下载未校验哈希；发布归档无校验和/签名；镜像 CI 配置无显式 provenance/SBOM/签名；build job 具有仓库写权限且 checkout 未显式关闭凭据持久化。
- 影响：源码之外的基础镜像、动作和工具如果被篡改，可能影响构建产物；容器默认运行用户缺少约束会放大节点进程失陷后的容器内影响；发布产物缺少可验证的完整性绑定。现有材料未发现这些路径被利用的证据。
- 证据：Dockerfile、CI、下载脚本、发布脚本与权限配置；`Cargo.lock`、工具链与 `.dockerignore` 提供部分正向约束。
- 验证方案：隔离构建环境核对基础镜像 digest、镜像 `User`、动作 SHA、下载哈希、发布归档 SHA-256/签名/SBOM、构建 job 凭据环境和容器运行参数。
- 修复建议：基础镜像按 digest 固定；动作按完整 SHA 固定；下载工具校验哈希；增加发布产物签名、SBOM、provenance；最终镜像使用非 root 用户并减少不必要工具；移除不必要的 SSH mount 和 TOFU host key；最小化构建 job 权限与 checkout 凭据持久化。

## F-18：测试资产包含硬编码测试助记词与种子

- 严重性：低。
- 状态：代码确认；需净化。
- 位置：`utils/e2e-tests/bash/tests/base/cmd-bioauth-key.sh:8-23`、`utils/e2e-tests/ts/lib/eth.ts:1-6`、`utils/e2e-tests/ts/lib/ethEthers.ts:44-57`、`utils/e2e-tests/ts/lib/ethViem.ts:89-93`。
- 描述：测试资产包含硬编码测试助记词与种子，相关测试辅助代码从中派生账户。内容为测试用途，未发现用于生产；本文件不记录具体值。
- 影响：秘密扫描器会命中，测试资产若进入发布包或共享环境会与真实凭据混淆。仓库的 Docker 构建上下文不包含 `utils`，但其他发布或同步路径仍需核对。
- 证据：测试文件引用测试助记词/种子；`utils/bioauth-test-tools/facetec-test-data` 数据目录已通过 `.gitignore` 排除。
- 验证方案：隔离环境执行自动脱敏的秘密扫描，逐项标记测试用途，核对发布上下文与归档内容；不输出匹配值。
- 修复建议：移除硬编码测试密钥，改为运行时创建临时测试账户或从测试专用受保护凭据注入；增加秘密扫描；确保测试资产不进入发布上下文。

## F-19：CI 构建环境在日志中打印完整环境变量

- 严重性：低。
- 状态：代码确认；需部署确认。
- 位置：`.github/actions/common-setup/action.yml:62-68`。
- 描述：`common-setup` 在 `set -x` 下执行 `cargo --version`、`cargo clippy --version` 和 `env`，把构建环境整体打印到日志。GitHub Actions 对已注册凭据有掩码，但对构建步骤注入的未注册环境变量、配置值或凭据可能不会自动脱敏。
- 影响：CI 日志读取者可能看到环境中的非敏感配置或未注册凭据；实际风险取决于构建环境注入内容和日志可见范围。
- 证据：日志命令与复用该 action 的 build/code 配置；仓库内无该段日志的显式过滤。
- 验证方案：隔离 CI 模拟中用合成变量执行日志步骤，比较已注册凭据与未注册变量的输出；不记录真实值。
- 修复建议：移除 `env` 输出；仅打印明确的非敏感版本信息；对需要的环境变量使用白名单与显式脱敏。
