# 实施计划

## 阶段 1：配置文件、`config.secret` 与 `${env:KEY}` 解析及 LLM Provider 配置

- 扩展 `server/internal/config/config.go`：
  - 支持默认发现 `~/.config/alcor-learn/config.yaml`（仅在实际运行未指定路径时生效，测试模式隔离）。
  - 实现 `config.secret`（`KEY=VALUE`）加载与 `${env:KEY}` 占位符替换：环境变量优先，未定义则取 `config.secret`，仍未定义则直接返回错误并退出；严格不打印任何 secret 值。
  - 支持 `llm` 第一层为 `provider` 的配置解析，生成统一的 `provider/model` 列表。
- 完成条件：单元测试覆盖环境变量优先、`config.secret` 回退、缺失变量报错退出、多 provider/model 解析与防泄露检查。
- Commit：`feat(config): support user config dir, secret interpolation and llm providers`

## 阶段 2：数据库迁移与 `ai` 模块（Profile 上下文组装、LLM 调用与报告/计划持久化）

- 新增 `server/internal/migration/m20261130_0005_ai_artifacts.go` 创建 `ai_artifacts` 表并支持回滚。
- 新增 `server/internal/modules/ai/`：
  - 组装当前视角用户的完整 Profile（年龄、阶段、年级/职业、学习目标）、知识掌握度、到期复习、语言学习衡量指标（英语/俄语词汇量、语法掌握度）与近期学习投入。
  - 实现 OpenAI 兼容 Chat Completions 客户端，支持 `personal_report`（个人学情诊断报告）、`study_plan`（智能阶段学习计划 + 结构化任务清单）、`language_coach`（英语/俄语语言专项提升方案）和 `custom_analysis`（自定义 AI 分析）。
- 完成条件：单元测试使用本地 `httptest.Server` 模拟 LLM Provider，验证 Profile 注入、模型名 `provider/model` 记录、计划任务项解析和错误处理。
- Commit：`feat(ai): add profile-aware personal report and study plan generator`

## 阶段 3：OpenAPI 契约与 HTTP 接口

- 更新 `api/openapi.yaml` 并重新生成 `web/src/api/schema.d.ts`。
- 在 `server/internal/modules/ai/handler.go` 与 `server/internal/app/app.go` 挂载 `/api/v1/ai/*` 接口。
- 完成条件：集成测试覆盖 `/ai/models`（返回 `provider/model`）、`/ai/context-preview`、`/ai/generate`、计划项勾选更新与家庭子账号视角隔离。
- Commit：`feat(api): expose ai models, personal reports and study plans`

## 阶段 4：前端“AI 导师与报告”工作台

- 新增独立懒加载页面 `web/src/ai.tsx` 并挂载到侧边栏 `/ai`（“AI 导师与计划”）：
  - 顶部显式展示并可切换 `provider/model`（如 `deepseek/deepseek-chat`），同时展示当前视角用户的 Profile 摘要卡片（姓名、年龄、阶段、目标、掌握度、英语/俄语词汇量与语法得分）。
  - 一键生成：**个人学情诊断报告**、**智能学习计划（7天/14天/30天可执行清单）**、**多语种（英语/俄语）词汇语法突破方案**、**自定义目标分析**。
  - 结构化学习计划可执行清单：支持勾选任务完成状态，并支持一键将某项计划任务转为“学习记录”。
  - 历史报告与学习计划管理（按类型筛选、查看完整报告内容、删除）。
- 完成条件：`pnpm -C web typecheck` 与 `pnpm -C web build` 通过。
- Commit：`feat(web): add ai copilot workspace with provider/model selector`

## 阶段 5：文档、单二进制构建与端到端验证

- 更新 `config.example.yaml`、`README.md`、`specs/README.md` 及本任务 `implementation.md`、`verification.md`。
- 执行全量测试、单二进制构建、SQLite 迁移 `up/down/up` 往返验证，并重启本地服务验证 `~/.config/alcor-learn/config.yaml` 加载与 AI 接口响应。
- Commit：`docs(ai): complete ai copilot delivery evidence`

## 预计文件范围

- 修改 `server/internal/config/config.go`、`server/internal/config/config_test.go`
- 新增 `server/internal/migration/m20261130_0005_ai_artifacts.go`
- 修改 `server/internal/migration/migration.go`、`server/internal/migration/migration_test.go`
- 新增 `server/internal/modules/ai/`（`model.go`、`repository.go`、`client.go`、`service.go`、`handler.go`、`service_test.go`）
- 修改 `server/internal/app/app.go`、`server/internal/app/app_test.go`
- 修改 `api/openapi.yaml`、`web/src/api/schema.d.ts`、`web/src/api/client.ts`
- 新增 `web/src/ai.tsx`，修改 `web/src/App.tsx`
- 修改 `config.example.yaml`、`README.md`、`specs/README.md`、`specs/tasks/0007-ai-learning-copilot/*.md`
- 安全复核补充 `.gitignore`（排除 `config.secret`）；AI 模块增加 `context.go`（窄接口上下文组装），应用集成用例独立放在 `server/internal/app/ai_test.go`，均属于已确认功能范围。

## 回滚

- 数据库可通过 `./bin/alcor migrate down` 回滚 `20261130_0005_ai_artifacts`。

## 用户确认

- 状态：confirmed
- 确认日期：2026-11-30
- 确认范围：实施 `~/.config/alcor-learn/config.yaml` 与 `config.secret` (`${env:KEY}`) 解析、LLM 第一层 provider 与 `provider/model` 展示、以及结合账户 Profile 的个人学情报告、智能学习计划（含可勾选任务与转学习记录）、语言专项提升与自定义分析。
- 依据：用户在需求澄清问答中全部确认推荐选项，并明确选择“确认同意该五阶段计划，请直接持续推进直到完成（严格不读取/不打印真实 config.secret）”。
- 范围变化：无
