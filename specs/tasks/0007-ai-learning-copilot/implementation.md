# 实现记录

## 当前状态

任务进入 `in_progress` 阶段，正在按五阶段计划推进。

## 阶段状态

| 阶段 | 状态 | Commit |
| --- | --- | --- |
| 探索、需求澄清与方案确认 | 完成 | 待记录 |
| 阶段 1：配置文件、`config.secret` 与 `${env:KEY}` 解析及 LLM Provider 配置 | 完成 | `1b320c6` |
| 阶段 2：数据库迁移与 `ai` 模块（Profile 上下文组装、LLM 调用与持久化） | 完成 | `a065e7a` |
| 阶段 3：OpenAPI 契约与 HTTP 接口 | 完成 | `4dd7df6` |
| 阶段 4：前端“AI 导师与报告”工作台 | 完成 | `d7222da` |
| 阶段 5：文档、单二进制构建与端到端验证 | 进行中 | 安全复核提交及最终证据提交 |

## 阶段 1 变更记录

- 扩展 `server/internal/config/config.go`：
  - 支持默认发现 `~/.config/alcor-learn/config.yaml`（非测试模式下未指定 `--config` 时自动加载）。
  - 实现 `ParseSecretFile` 与 `InterpolateSecrets`：读取 `~/.config/alcor-learn/config.secret`（及自定义 config 同目录 `config.secret`）的 `KEY=VALUE` 条目，对 YAML 中的 `${env:KEY}` 先查系统环境变量、再查 `config.secret`，两者均未定义或为空时立即返回错误并终止启动；严格不打印任何 secret 值。
  - 支持 `llm` 下第一层为 `provider`（如 `deepseek`、`openai`）的多模型解析，统一输出 `provider/model` 描述。
- 在 `server/internal/config/config_test.go` 新增 `TestSecretInterpolationAndLLMProviders` 单测。

## 阶段 2 变更记录（2026-12-01）

- 接续工作区已有的 V5 迁移，增加 AI 报告、学习计划与任务状态的持久化。
- 通过窄接口组装去除邮箱、认证等无关字段的画像，包含学习汇总、薄弱知识点名称、到期复习和语言语法指标。
- OpenAI 兼容调用限制并发、超时及响应体大小，拒绝未配置模型，不透传上游错误正文或凭据；报告校验失败不写库。
- 学习计划校验完整天数及任务时长，清除模型提供的完成状态和记录 ID；任务转学习记录与状态保存处于同一事务，重复点击复用已有记录。
- 验证：`cd server && go test ./internal/modules/ai ./internal/migration` 通过，覆盖四类生成、画像注入、计划解析、错误脱敏、归属隔离及重复记账。
- 后续：阶段 3 接入 HTTP 和家庭视角，阶段 4 实现工作台，阶段 5 执行全量验收；尚未进行真实模型调用。

## 阶段 3 变更记录（2026-12-01）

- 注册 `/ai/models`、`context-preview`、`generate` 以及报告列表、详情、删除、计划项更新接口；完整复用家庭视角鉴权与只读权限限制。
- OpenAPI 描述模型、上下文、报告、分页、计划项输入输出，重新生成前端类型。
- 集成测试使用本地模拟 Provider，经真实 HTTP 路由验证少儿画像、模型配置不泄露、跨视角报告隔离、任务幂等记账及删除。
- 验证：`pnpm -C web gen:api`、`cd server && go test ./internal/app ./internal/modules/ai`。

## 阶段 4 变更记录（2026-12-01）

- 新增懒加载 `/ai` 工作台和导航、强类型客户端调用，提供画像摘要、provider/model 选择、四类生成及 7/14/30 天计划。
- 历史列表支持类型筛选和分页、详情和删除；任务支持完成勾选及记入学习记录。
- 家庭视角变化重新挂载工作台，查询键包含用户身份；陪伴只读视角禁用生成与修改。
- 模型未配置、请求失败和生成等待均显示明确状态；模型正文以纯文本展示，避免执行模型返回的 HTML。
- 验证：`pnpm -C web typecheck` 和 `pnpm -C web build` 通过，AI 页面独立 chunk 约 7 kB；已有主包大小警告仍存在。

## 阶段 5 安全与兼容复核

- 修正配置文本直接插值的结构注入风险：先解析 YAML，再对字符串标量插值；配置类型错误不回显替换后的值。环境变量满足全部引用时不读取密钥文件。
- 补充默认用户配置发现、同目录与默认目录密钥优先级、空环境值回退及含引号/换行密钥的测试，全部使用临时目录及模拟值。
- 默认模型接口与生成统一使用 `DefaultModelID()`；HTTP 写超时默认 120 秒，示例同步更新；模型超时遵循 `llm.timeout`。
- 任务标题限制为 128 个字符，与学习记录接口一致；报告标题限制为 256 个字符。模型提前完成标记和伪造学习记录 ID 不会被接受。
- 新增成人英语/俄语画像注入、家庭陪伴只读权限、取消、过大响应、截断响应及不完整计划拒绝的验证。
- `.gitignore` 排除 `config.secret`，README 和示例说明 Provider 配置、数据传送范围与安全限制。
- 已通过全量测试、静态检查、单二进制构建和真实进程模拟 Provider 验收；最终代码检查后重新构建并记录证据。
- 可复用的 YAML 标量插值经验已写入 dev-wiki，lint 通过。
