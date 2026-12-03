# 0017 模块与接口设计

## URL 契约映射

| 来源区域 | 目标路由与参数 | 目标页响应 |
| --- | --- | --- |
| 档案摘要 / 个人档案 | `/profile?tab=profile` | `ProfileFamilyPage` 激活 `profile` 标签 |
| 关注领域快捷入口 / 雷达图空态 | `/profile?tab=subjects` | `ProfileFamilyPage` 激活 `subjects` 标签 |
| 平均掌握度 / 全部掌握度 | `/mastery` | `MasteryPage` 展示全部掌握度 |
| 待复习 KPI / 全部待复习 | `/mastery?due=1` | `MasteryPage` 自动勾选「仅看待复习」 |
| 掌握等级饼图扇区 / 等级标签 | `/mastery?level=<0..4>` | `MasteryPage` 自动筛选对应等级；`level=0` 通过全量掌握记录与可选知识点做补集 |
| 本周学习 KPI / 查看全部学习 | `/learning` | `LearningPage` 展示完整学习记录列表 |
| 近期学习条目 | `/learning?log=<log_id>` | `LearningPage` 查询 `GET /learning/logs/{id}` 并打开详情抽屉（支持跳图谱或编辑） |
| 已覆盖知识点 KPI / 打开图谱 | `/graph` | `KnowledgeWorkspace` 展示全量图谱 |
| 领域雷达轴/数据点/领域标签 | `/graph?domain=<domain_id>` | `KnowledgeWorkspace` 自动选择对应领域过滤图谱 |
| 到期复习条目 | `/graph?point=<point_id>` | `KnowledgeWorkspace` 自动展开路径并打开右侧详情抽屉 |
| 多语种卡片 | `/language?lang=<code>` | `LanguageWorkspace` 切到对应语种 |
| 多语种分项入口 | `/language?lang=<code>&tab=vocab\|grammar\|english-1000h&due=1` | `LanguageWorkspace` 切换语种与子标签，按需开启待复习筛选 |

## 关键技术决策

1. **纯函数隔离与零后端改动**：所有参数构造、严格正则校验（拒绝负值、科学计数法、超安全整数或非法标签）以及 ECharts 事件解析集中在 `web/src/dashboard-navigation.ts`，便于在 Node SSR 环境下直接单元测试。
2. **ECharts 雷达图与环形图交互**：
   - 雷达图开启 `radar.triggerEvent = true`，使得点击指标文字标签也能触发 ECharts `click` 事件并通过 `resolveRadarDomainId` 精确解析 `domain_id`；同时在图下方渲染领域芯片列表保证触控与键盘用户均可一次直达。
   - 环形图每项数据附带 `level`（`0..4`），下方配 5 个等级芯片按钮。
3. **`未学习 (level=0)` 准确计算**：`MasteryPage` 在筛选 `level === 0` 时基于全量掌握度列表（`api.masteries(false)`，而非 `dueOnly=true`）与 `api.pointOptions()` 计算差集，避免将非到期已学知识点误判为未学习。
4. **嵌套可交互元素安全**：多语种卡片外层使用带 `role="link"`、`tabIndex={0}`、`onKeyDown` 的 `<Card hoverable>`，内部子快捷按钮使用原生 `<Button>` 并调用 `e.stopPropagation()`，避免 `<button>` 嵌套 `<button>` 违反 HTML 规范。
5. **后台指标样式隔离**：为概览指标卡新增 `.metric-card` 类，保留原有 `.metric-grid .ant-statistic` 与 `.admin-metrics` 规则不变。
