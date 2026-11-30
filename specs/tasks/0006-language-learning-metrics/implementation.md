# 实现记录

## 当前状态

全部四个阶段已完成实现并验证通过，任务状态更新为 `verified`。

## 阶段状态

| 阶段 | 状态 | Commit |
| --- | --- | --- |
| 探索、需求澄清与方案确认 | 完成 | `18eae9b` |
| 阶段 1：数据库迁移与 `language` 领域模块 | 完成 | `18eae9b` |
| 阶段 2：OpenAPI 契约、HTTP 接口与组合根挂载 | 完成 | `6da288e` |
| 阶段 3：前端“语言学习”工作台与概览卡片 | 完成 | `5ce88fc` |
| 阶段 4：文档、单二进制构建与真实服务验收 | 完成 | `f75cd51` |

## 阶段 1 变更记录

- 新增 `server/internal/migration/m20261130_0004_language_learning.go` 并注册至 `migration.go`，创建 `language_profiles`、`language_vocab_items` 与 `language_grammar_topics` 表。
- 新增 `server/internal/modules/language/` 模块（`model.go`、`repository.go`、`presets.go`、`service.go`、`service_test.go`）：实现多语种档案、词汇本 SRS 打卡（`known`/`fuzzy`/`forgot`）、语法专题掌握度评分、六维能力指标计算（综合有效词汇量、语法均值、听说读写、CEFR 等级）以及英语（少儿 `en_kid`、成人 `en_adult`）和俄语（`ru_foundation`）预设模板。

## 阶段 2 变更记录

- 更新 `api/openapi.yaml` 并重新生成 `web/src/api/schema.d.ts`。
- 新增 `server/internal/modules/language/handler.go` 并在 `server/internal/app/app.go` 挂载 `/api/v1/language/*` 路由。
- 在 `server/internal/app/app_test.go` 扩展集成测试覆盖成人英语+俄语、少儿英语以及家庭多视角权限隔离。

## 阶段 3 变更记录

- 扩展 `web/src/api/client.ts` 增加 `/language/*` 全套类型安全客户端方法。
- 新增独立懒加载页面 `web/src/language.tsx` 并挂载到 `web/src/App.tsx` 的 `/language`（“语言学习”）菜单：
  - 支持英语（少儿/成人）与俄语（西里尔字母发音、名词六格变格、动词变位与体、高频词汇）一键导入及多语种切换。
  - 展示四大核心量化指标（综合有效词汇量与目标达成率、语法专题平均掌握度、词本掌握/待复习生词数、CEFR 等级与综合指数）、六维能力雷达图（词汇/语法/听/说/读/写）及分项评分。
  - 提供单词本管理与一键“认识 / 模糊 / 忘记”闪卡打卡复习，以及语法专题掌握度滑块打分与规则/例句卡片矩阵。
- 在 `web/src/pages.tsx` 的首页“学习概览”增加在学语种的词汇量与语法掌握度摘要卡片。

## 阶段 4 变更记录

- 完成单二进制构建（`v0.3.0-language`）、SQLite `20261130_0004_language_learning` 迁移 `up -> down -> up` 往返验证，并在运行中的本地服务上预置成人英语、成人俄语与少儿英语数据。
- 更新 `README.md`、`specs/README.md` 及本任务文档。
