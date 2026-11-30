# 实现记录

## 当前状态

任务进入 `in_progress` 阶段，正在按四阶段计划推进。

## 阶段状态

| 阶段 | 状态 | Commit |
| --- | --- | --- |
| 探索、需求澄清与方案确认 | 完成 | `18eae9b` |
| 阶段 1：数据库迁移与 `language` 领域模块 | 完成 | `18eae9b` |
| 阶段 2：OpenAPI 契约、HTTP 接口与组合根挂载 | 完成 | 待记录 |
| 阶段 3：前端“语言学习”工作台与概览卡片 | 进行中 | - |
| 阶段 4：文档、单二进制构建与真实服务验收 | 待开始 | - |

## 阶段 1 变更记录

- 新增 `server/internal/migration/m20261130_0004_language_learning.go` 并注册至 `migration.go`，创建 `language_profiles`、`language_vocab_items` 与 `language_grammar_topics` 表。
- 新增 `server/internal/modules/language/` 模块（`model.go`、`repository.go`、`presets.go`、`service.go`、`service_test.go`）：实现多语种档案、词汇本 SRS 打卡（`known`/`fuzzy`/`forgot`）、语法专题掌握度评分、六维能力指标计算（综合有效词汇量、语法均值、听说读写、CEFR 等级）以及英语（少儿 `en_kid`、成人 `en_adult`）和俄语（`ru_foundation`）预设模板。

## 阶段 2 变更记录

- 更新 `api/openapi.yaml` 并重新生成 `web/src/api/schema.d.ts`。
- 新增 `server/internal/modules/language/handler.go` 并在 `server/internal/app/app.go` 挂载 `/api/v1/language/*` 路由。
- 在 `server/internal/app/app_test.go` 扩展集成测试覆盖成人英语+俄语、少儿英语以及家庭多视角权限隔离。
