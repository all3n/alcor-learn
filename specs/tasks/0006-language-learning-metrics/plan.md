# 实施计划

## 阶段 1：数据库迁移与 `language` 领域模块

- 新增 `server/internal/migration/m20261130_0004_language_learning.go` 并注册到 `migration.go`，创建 `language_profiles`、`language_vocab_items`、`language_grammar_topics` 三张表并支持无损回滚。
- 实现 `server/internal/modules/language/`（Model、Repository、Service、内置英语/俄语词库与语法模板、词汇 SRS 复习算法与六维指标聚合计算）。
- 完成条件：单元测试覆盖英语/俄语档案创建、模板导入、词汇打卡升级/降级、语法掌握度聚合、六维指标计算与迁移往返。
- Commit：`feat(language): add multilingual profiles, vocabulary SRS and grammar metrics`

## 阶段 2：OpenAPI 契约、HTTP 接口与组合根挂载

- 更新 `api/openapi.yaml` 并重新生成 `web/src/api/schema.d.ts`。
- 实现 `server/internal/modules/language/handler.go` 并在 `server/internal/app/app.go` 挂载 `/api/v1/language/*` 路由。
- 完成条件：集成测试覆盖英语与俄语学习闭环、词汇与语法指标更新、以及 `X-Act-As-User` 家庭视角切换下的读写隔离。
- Commit：`feat(api): expose multilingual learning and proficiency metric endpoints`

## 阶段 3：前端“语言学习”工作台与概览卡片

- 新增独立懒加载模块 `web/src/language.tsx` 并挂载到侧边栏 `/language`（“语言学习”）：
  - 顶部语种切换标签页（英语 English、俄语 Русский、新增语种）与一键导入英语/俄语模板按钮。
  - 核心衡量指标卡片区：**综合有效词汇量（基线 + 词本掌握 / 目标进度）**、**语法掌握度均值**、**待复习单词数**、**CEFR 等级（当前 → 目标）与听说读写沉浸时长**。
  - 语言能力六维雷达图（词汇、语法、听力、口语、阅读、写作）与能力评分调节抽屉/弹窗。
  - **词汇本与闪卡复习**面板：支持按状态（生词/学习中/熟悉/已掌握/待复习）筛选、新增单词、以及一键“认识 / 模糊 / 忘记”打卡更新词汇量。
  - **语法掌握度矩阵**面板：按语法分类（如英语时态/从句，俄语名词六格/动词变位/运动动词）展示掌握进度条、规则摘要、例句笔记与快速打分滑块。
- 在首页 `DashboardPage` 增加在学语种的指标摘要展示。
- 完成条件：`pnpm -C web typecheck` 与 `pnpm -C web build` 通过。
- Commit：`feat(web): add multilingual learning workspace with vocab and grammar metrics`

## 阶段 4：文档、单二进制构建与真实服务验收

- 更新 `README.md`、`specs/README.md` 及本任务 `implementation.md`、`verification.md`。
- 执行全量测试、单二进制构建、SQLite 迁移 `up/down/up`，并在运行中的本地服务上为成人账号（英语 + 俄语）和小孩账号（少儿英语）预置语言学习档案、词汇与语法指标数据进行端到端验证。
- Commit：`docs(language): complete multilingual learning delivery evidence`

## 预计文件范围

- 新增 `server/internal/migration/m20261130_0004_language_learning.go`
- 修改 `server/internal/migration/migration.go`、`server/internal/migration/migration_test.go`
- 新增 `server/internal/modules/language/`（`model.go`、`repository.go`、`service.go`、`presets.go`、`handler.go`、`service_test.go`）
- 修改 `server/internal/app/app.go`、`server/internal/app/app_test.go`
- 修改 `api/openapi.yaml`、`web/src/api/schema.d.ts`、`web/src/api/client.ts`
- 新增 `web/src/language.tsx`，修改 `web/src/App.tsx`、`web/src/pages.tsx`
- 修改 `README.md`、`specs/README.md`、`specs/tasks/0006-language-learning-metrics/*.md`

## 回滚

- 数据库可通过 `./bin/alcor migrate down` 回滚 `20261130_0004_language_learning`，删除三张语言学习表，不影响既有学习记录和知识库。

## 用户确认

- 状态：confirmed
- 确认日期：2026-11-30
- 确认范围：实施多语种学习模块（内置英语少儿/成人模板、俄语发音格位变位模板及自定义语种扩展）、六维语言能力衡量指标（词汇量+语法掌握度+听说读写+CEFR等级）、词汇本 SRS 打卡复习与语法专题矩阵。
- 依据：用户在需求澄清问答中全部确认推荐选项，并明确选择“确认同意该四阶段计划，请直接持续推进直到完成”。
- 范围变化：无
