# 0017 需求与验收标准

## 背景

此前「学习概览 (`DashboardPage`)」中的 4 张核心指标卡、雷达图、掌握等级环形图、到期复习列表、近期学习列表与多语种卡片均为静态展示，用户无法从概览直接点击进入对应详情页面；同时「到期复习」列表仅展示 `知识点 #{point_id}` 而非真实知识点名称，缺少上下文关联。

## 目标

1. **概览全量可点击与跳转详情**：
   - 顶部档案摘要 / 快捷按钮：支持直达 `/profile?tab=profile` 与 `/profile?tab=subjects`。
   - 4 张核心指标卡：点击分别跳转 `/mastery`、`/mastery?due=1`、`/learning`、`/graph`。
   - 领域掌握画像（雷达图 + 下方领域标签）：点击雷达图轴标签/数据点或领域芯片直达 `/graph?domain=<domain_id>`；空态按钮直达 `/profile?tab=subjects`。
   - 掌握等级（环形图 + 下方 5 级标签）：点击饼图扇区或等级芯片直达 `/mastery?level=<0..4>`，含 `level=0`（未学习知识点补集）视图。
   - 到期复习列表：展示真实知识点名称与所属领域，点击条目直达 `/graph?point=<point_id>` 并打开详情抽屉；头部「全部待复习」直达 `/mastery?due=1`。
   - 近期学习列表：点击条目直达 `/learning?log=<log_id>` 并打开该记录详情抽屉；头部「查看全部」直达 `/learning`。
   - 多语种学习衡量指标卡片：点击整卡跳转 `/language?lang=<code>`，卡内分项快捷按钮直达词本（`tab=vocab`）、待复习（`tab=vocab&due=1`）、语法（`tab=grammar`），英语额外提供 `1000h 英语`（`tab=english-1000h`）。
2. **目标页查询参数自动响应**：
   - `/graph` 支持 `?domain=<id>` 自动选定领域，并校验越权/不存在领域；兼容既有 `?point=&tab=`。
   - `/mastery` 支持 `?due=1` 与 `?level=<0..4>` 自动筛选，支持点击卡片跳往 `/graph?point=<id>` 与就地评估。
   - `/learning` 支持 `?log=<id>` 自动加载并打开该条学习记录详情抽屉，并支持有写权限时通过已有 `PUT /learning/logs/{id}` 编辑。
   - `/language` 支持 `?lang=<code>&tab=<vocab|grammar|english-1000h>&due=1`。
   - `/profile` 支持 `?tab=<profile|subjects|family>`。
3. **可达性与权限兼容**：
   - 使用语义化按钮/链接及键盘可访问焦点样式，不嵌套 `<button>`。
   - 家庭只读视角可正常点击查看与跳转详情，写操作按钮（编辑/新增评估/删除）保持按 `canWrite` 禁用或隐藏。

## 非目标

- 不新增或修改后端 API 路由、请求格式与数据库表结构。
- 不改变「后台概览 (`AdminOverviewPage`)」`.admin-metrics` 的布局与静态展示行为。

## 验收标准

1. `web/src/dashboard-navigation.ts` 单测覆盖所有 URL 生成、非法参数防御、`resolveRadarDomainId`、`resolvePieLevel`、`filterMasteriesByLevel` 与 `computeUnlearnedPoints`。
2. `pnpm -C web typecheck`、`pnpm -C web test:dashboard`、`pnpm -C web build` 与全量 `make test` 全部通过。
3. `DashboardPage` 中 7 个核心区域（标题摘要/快捷按钮、4 个 KPI、雷达图与领域标签、饼图与等级标签、到期复习、近期学习、多语种卡片与子快捷入口）均渲染真实可交互元素与准确目标路径。
