# 交付清单

我整理以下 8 个 Markdown 文件作为 04-ergo 静态审计交付包。所有文件位于同一交付目录，文件内路径相对项目根目录。

| 文件 | 内容 |
| --- | --- |
| [README.md](README.md) | 项目、审计口径、最终分布、主题分组和文件导航 |
| [audit-report.md](audit-report.md) | 审计范围、方法、最终发现、重点风险和证据充分性 |
| [findings.md](findings.md) | F-01 至 F-23 的完整最终有效发现 |
| [scope-and-baseline.md](scope-and-baseline.md) | 分支、提交、模块、范围、排除项和威胁模型 |
| [environment-and-limitations.md](environment-and-limitations.md) | 工具环境、静态限制、依赖边界和脱敏 |
| [poc.md](poc.md) | 动态 PoC 口径和静态验证记录 |
| [remediation.md](remediation.md) | 按主题和优先级整理的修复建议 |
| [deliverable-manifest.md](deliverable-manifest.md) | 本交付清单 |

## 最终统计

- 最终有效发现：23 条，F-01 至 F-23 连续。
- 高危：4 条，F-02、F-09、F-10、F-11。
- 中危：12 条，F-01、F-03、F-04、F-05、F-12、F-13、F-14、F-15、F-16、F-17、F-18、F-22。
- 低危：7 条，F-06、F-07、F-08、F-19、F-20、F-21、F-23。
- 条件性/疑似项：F-01、F-03、F-04、F-05、F-06、F-08、F-11、F-13、F-17、F-20、F-21、F-22、F-23。
- 动态 PoC：0 条，未执行。

## 验证口径

纯静态审计，受限未动态验证。未编译，未执行单元测试、属性测试、集成测试、引导测试，未启动节点，未执行动态 PoC。环境缺少 JDK 11、sbt 1.11.1、Docker、WSL；未安装、未联网、未拉取依赖、未构建、未启动容器或虚拟机。

## 脱敏

文件和清单中不包含真实私钥、助记词、API Key、Token、Cookie、网络地址、环境变量值或认证请求头。需要表示敏感内容时使用 `<REDACTED>`。所有源码路径均相对项目根目录。
