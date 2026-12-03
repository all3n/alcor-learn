# 0017 实现记录

## 进度总览

- [x] Checkpoint 1：规格建立、纯函数导航模块、单测及目标页查询参数联动
- [x] Checkpoint 2：`DashboardPage` 全量可点击改造与响应样式
- [x] Checkpoint 3：验证证据归档与规格状态更新

## 检查点日志

### Checkpoint 1 (`5e5c9bc`)
- 创建 `specs/tasks/0017-dashboard-click-navigation/` 规格文档、`web/src/dashboard-navigation.ts`、`web/scripts/test-dashboard-navigation.mjs`。
- 更新 `web/src/api/client.ts`（补充 `api.log` 与 `api.updateLog`）、`web/package.json`、`Makefile`。
- 为 `/graph`（`?domain=`）、`/profile`（`?tab=`）、`/language`（`?lang=&tab=&due=`）、`/learning`（`?log=` 抽屉与编辑）、`/mastery`（`?due=1&level=0..4` 与未学习差集视图）完成查询参数联动。
- 验证通过：`pnpm -C web typecheck`、`pnpm -C web test:dashboard`（4/4）、`pnpm -C web test:knowledge`（7/7）、`pnpm -C web test:study-plan`（4/4）。

### Checkpoint 2 (`6788653`)
- 升级 `web/src/pages.tsx` 中的 `DashboardPage`：
  - 档案摘要与右上角「个人档案」「关注领域」支持跳转 `/profile?tab=profile` 与 `/profile?tab=subjects`；
  - 4 张核心指标卡改造为语义化按钮跳转 `/mastery`、`/mastery?due=1`、`/learning`、`/graph`；
  - 领域雷达图启用 `radar.triggerEvent = true` 并增加领域芯片直达 `/graph?domain=<id>`，空态按钮跳 `/profile?tab=subjects`；
  - 掌握等级环形图与 5 个等级芯片支持点击跳转 `/mastery?level=<0..4>`；
  - 到期复习列表补全真实知识点名称与领域名，点击条目直达 `/graph?point=<id>`；
  - 近期学习列表点击条目直达 `/learning?log=<id>`；
  - 多语种卡片支持整卡跳转 `/language?lang=<code>`，并附带「词本与背词」「待复习」「语法矩阵」「1000h 英语（仅 en）」快捷按钮直达对应子标签。
- 更新 `web/src/styles.css`：新增 `.metric-card`、`.compact-list-item`、`.dashboard-chip`、`.lang-overview-card` 悬停及焦点态样式，同时保留后台 `.admin-metrics .ant-statistic` 布局不变。
- 验证通过：`pnpm -C web build && make test` 全量通过。

### Checkpoint 3
- 补充 `verification.md`，将任务状态置为 `verified`，并同步更新 `specs/README.md` 索引。
