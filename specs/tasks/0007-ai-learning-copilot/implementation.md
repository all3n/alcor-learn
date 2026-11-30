# 实现记录

## 当前状态

任务进入 `in_progress` 阶段，正在按五阶段计划推进。

## 阶段状态

| 阶段 | 状态 | Commit |
| --- | --- | --- |
| 探索、需求澄清与方案确认 | 完成 | 待记录 |
| 阶段 1：配置文件、`config.secret` 与 `${env:KEY}` 解析及 LLM Provider 配置 | 完成 | 待记录 |
| 阶段 2：数据库迁移与 `ai` 模块（Profile 上下文组装、LLM 调用与持久化） | 进行中 | - |
| 阶段 3：OpenAPI 契约与 HTTP 接口 | 待开始 | - |
| 阶段 4：前端“AI 导师与报告”工作台 | 待开始 | - |
| 阶段 5：文档、单二进制构建与端到端验证 | 待开始 | - |

## 阶段 1 变更记录

- 扩展 `server/internal/config/config.go`：
  - 支持默认发现 `~/.config/alcor-learn/config.yaml`（非测试模式下未指定 `--config` 时自动加载）。
  - 实现 `ParseSecretFile` 与 `InterpolateSecrets`：读取 `~/.config/alcor-learn/config.secret`（及自定义 config 同目录 `config.secret`）的 `KEY=VALUE` 条目，对 YAML 中的 `${env:KEY}` 先查系统环境变量、再查 `config.secret`，两者均未定义或为空时立即返回错误并终止启动；严格不打印任何 secret 值。
  - 支持 `llm` 下第一层为 `provider`（如 `deepseek`、`openai`）的多模型解析，统一输出 `provider/model` 描述。
- 在 `server/internal/config/config_test.go` 新增 `TestSecretInterpolationAndLLMProviders` 单测。
