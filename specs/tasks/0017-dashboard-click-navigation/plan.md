# 0017 实施计划与确认

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-03
- 确认范围：按「学习概览全量可点击并带查询参数跳转对应详情页」方案改造 `DashboardPage`、5 个目标页查询参数联动、导航纯函数与单测及样式，不改动后端与数据库，完成 3 个阶段提交检查点。
- 依据：用户明确回复“确认”。
- 范围变化：无。

## 实施阶段与提交检查点

1. **Checkpoint 1 — 规格文档、导航纯函数、单测与目标页深链参数联动**
   - 文件：`specs/tasks/0017-dashboard-click-navigation/*`、`web/src/api/client.ts`、`web/src/dashboard-navigation.ts`、`web/scripts/test-dashboard-navigation.mjs`、`web/package.json`、`Makefile`、`web/src/knowledge.tsx`、`web/src/language.tsx`、`web/src/profile.tsx`、`web/src/pages.tsx`（`LearningPage`、`MasteryPage`）。
   - 验证：`pnpm -C web typecheck && pnpm -C web test:dashboard && pnpm -C web test:knowledge && pnpm -C web test:study-plan`
   - 提交：`feat(web): add dashboard navigation helpers and target page deep-link filters`
2. **Checkpoint 2 — `DashboardPage` 全量可点击改造与样式验证**
   - 文件：`web/src/pages.tsx`（`DashboardPage`）、`web/src/styles.css`。
   - 验证：`pnpm -C web build && make test`
   - 提交：`feat(web): make all learning overview dashboard widgets clickable to detail views`
3. **Checkpoint 3 — 验证记录完善与规格索引同步**
   - 文件：`specs/tasks/0017-dashboard-click-navigation/{README,implementation,verification}.md`、`specs/README.md`。
   - 验证：`git status --short` 干净。
   - 提交：`docs(dashboard): document clickable dashboard navigation spec and verification`
