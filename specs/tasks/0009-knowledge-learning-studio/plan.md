# 实施计划

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-01
- 确认范围：分层脑图/关系图谱、知识阅读、AI 解读、图文辅助及可保存的巩固练习。
- 依据：用户回复“好的 继续”，确认上述四阶段方案及连续实施、验证和本地提交。
- 范围变化：无。

## 阶段 1：知识导航与阅读

- 新增：`web/src/knowledge.tsx`、`web/src/knowledge-map.ts`、`web/src/knowledge-detail.tsx`、`web/scripts/test-knowledge-map.mjs`。
- 修改：`web/src/pages.tsx`、`web/src/App.tsx`、`web/src/api/client.ts`、`web/src/styles.css`、`web/package.json`、`Makefile`。
- 交付层级脑图/关系图谱切换、按需展开、搜索定位、面包屑、节点详情与关联跳转、移动端布局；不依赖 AI 即可独立使用。
- 验证：图谱纯逻辑测试、类型检查、前端构建；可用浏览器交互检查。
- 同步本任务 Markdown、审查暂存差异，提交 `feat(knowledge): add progressive knowledge navigation`。

## 阶段 2：AI 解读与图文辅助

- 新增：`server/internal/modules/study/model.go`、`repository.go`、`context.go`、`service.go`、`handler.go`、`service_test.go`、`server/internal/app/study_test.go`、`web/src/knowledge-study.tsx`、`web/src/knowledge-visual.tsx`、`web/scripts/test-knowledge-visual.mjs`。
- 新增迁移：`server/internal/migration/m20261201_0006_knowledge_study.go`（lesson、practice、attempt 及知识配图的完整快照，避免下一阶段改写已提交迁移）。
- 修改：`server/internal/modules/ai/client.go`、`server/internal/modules/ai/service_test.go`、`server/internal/modules/knowledge/model.go`、`service.go`、`handler.go`、`service_test.go`、`server/internal/app/app.go`、`server/internal/migration/migration.go`、`migration_test.go`。
- 修改：`api/openapi.yaml`、生成的 `web/src/api/schema.d.ts`、`web/src/api/client.ts`、`web/src/knowledge-detail.tsx`、`web/src/knowledge.tsx`、`web/src/pages.tsx`（维护配图表单）、`web/src/profile.tsx`（自定义知识维护）、`web/src/styles.css`、`web/package.json`、`Makefile`。
- 交付个人知识解读、模型选择、历史保存、结构化示意图、安全配图配置与按需查看；复用传输保持原有 AI 场景兼容。
- 验证：AI/knowledge/study 聚焦 Go 测试、原报告回归、迁移 up/down/up、图像安全组件测试、类型检查和构建。
- 同步任务记录、审查暂存差异，提交 `feat(study): add illustrated knowledge explanations`。

## 阶段 3：练习与复习闭环

- 新增：`server/internal/modules/study/practice.go`、`practice_test.go`、`web/src/knowledge-practice.tsx`。
- 修改：上述 study 的 model/repository/context/service/handler 与测试、`server/internal/app/app.go`、`server/internal/app/study_test.go`、`api/openapi.yaml`、`web/src/api/schema.d.ts`、`web/src/api/client.ts`、`web/src/knowledge-study.tsx`、`web/src/styles.css`。
- 交付结构化出题、服务端判分、简答自评、作答历史、错题复习及主动保存学习记录；现有掌握度保持原有评估来源。
- 验证：题型/格式校验、答案隐藏、权限隔离、客观评分、重复交卷与记账幂等、历史复习；类型检查和构建。
- 同步任务记录、审查暂存差异，提交 `feat(study): add knowledge practice and review`。

## 阶段 4：完整验证与视觉收尾

- 修改：`README.md`、`specs/README.md`、本任务全部 Markdown；前述工作台组件、图谱纯函数、样式及对应回归测试中仅处理验证发现的同范围问题。
- 执行 `make test`、`make build VERSION=test-knowledge-studio`；在隔离临时数据库完成迁移与本地 fixture 全流程检查，不读取真实密钥，不调用真实付费模型。
- 浏览器可用时验收桌面/手机逐层展开、详情/关联导航、生成/作答/错题、视角切换、配图和空错误态；不可用时列出具体限制。
- 审查暂存差异，提交 `docs(study): record knowledge studio verification`。

## 执行与回滚

- 用户确认后连续执行四阶段，每阶段验证并创建本地 commit；不推送、不部署、不发布。
- 无关修改保留；新依赖若必要需记录原因与锁文件变动，不为图谱重做替换已有框架。
- 代码按阶段提交回退；数据库回退先备份，迁移回滚不操作用户现有测试或生产数据库。
- 接入文生图、上传服务、自动知识入库或自由聊天属于另行确认的范围。

## 完成记录

- 四个检查点均完成实现、验证、文档同步和本地提交；最终提交通过 `docs(study): record knowledge studio verification` 定位。
- `make test`、完整嵌入式构建、专项 race 与旧数据迁移回归通过；本地 fixture 全流程通过。
- 浏览器连接不可用，交互/视觉验收保留明确限制；未推送、部署、发布或调用真实付费模型。
