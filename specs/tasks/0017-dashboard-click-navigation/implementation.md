# 0017 实现记录

## 进度总览

- [x] Checkpoint 1：规格建立、纯函数导航模块、单测及目标页查询参数联动
- [ ] Checkpoint 2：`DashboardPage` 全量可点击改造与响应样式
- [ ] Checkpoint 3：验证证据归档与规格状态更新

## 检查点日志

### Checkpoint 1
- 创建 `specs/tasks/0017-dashboard-click-navigation/` 规格文档、`web/src/dashboard-navigation.ts`、`web/scripts/test-dashboard-navigation.mjs`。
- 更新 `web/src/api/client.ts`（补充 `api.log` 与 `api.updateLog`）、`web/package.json`、`Makefile`。
- 为 `/graph`（`?domain=`）、`/profile`（`?tab=`）、`/language`（`?lang=&tab=&due=`）、`/learning`（`?log=` 抽屉与编辑）、`/mastery`（`?due=1&level=0..4` 与未学习差集视图）完成查询参数联动。
- 验证通过：`pnpm -C web typecheck`、`pnpm -C web test:dashboard`（4/4）、`pnpm -C web test:knowledge`（7/7）、`pnpm -C web test:study-plan`（4/4）。
