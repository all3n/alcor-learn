# 实施计划

## 用户确认

- 状态：confirmed。
- 确认日期：2026-12-01。
- 确认范围：AI 定向计划、每日预算校验、知识工作台衔接与历史兼容，三个本地提交检查点。
- 依据：呈现具体方案后，用户回复“好的推进”。
- 范围变化：无。

- 测试组织补充：知识权限与记账关联的窄接口测试独立放在 `server/internal/modules/ai/plan_context_test.go`，属于检查点 1。

## 检查点 1：计划协议与服务端

- 修改：`server/internal/modules/ai/model.go`、`context.go`、`service.go`、`client.go`、`repository.go`、`service_test.go`；`server/internal/app/app.go`、`ai_test.go`。
- 新增：`server/internal/modules/ai/plan.go`、`plan_test.go`；`server/internal/migration/m20261201_0007_targeted_ai_plans.go`。
- 修改：`server/internal/migration/migration.go`、`migration_test.go`、`api/openapi.yaml`、生成的 `web/src/api/schema.d.ts`。
- 交付目标/知识范围/每日预算、受限上下文、模型输出校验、设置保存和合法知识关联记账；旧 API 兼容。
- 验证：AI 聚焦 Go 测试、权限/模型伪造输出/每日总时长/重复记账回归、迁移 up/down/up；更新本任务 Markdown 并审查暂存差异。
- 本地提交：`feat(ai): support targeted study plan constraints`。

## 检查点 2：表单与学习入口

- 新增：`web/src/ai-plan.tsx`、`web/src/study-plan.ts`、`web/scripts/test-study-plan.mjs`。
- 修改：`web/src/ai.tsx`、`knowledge-detail.tsx`、`knowledge.tsx`、`api/client.ts`、`styles.css`、`web/package.json`、`Makefile`。
- 交付目标/知识选择/预算表单、知识点预填入口、每日任务分组、任务跳转、历史设置及视角切换隔离。
- 验证：预算与分组/URL 解析/旧计划回归测试，API 类型生成、TS 检查和前端构建；更新本任务 Markdown 并审查暂存差异。
- 本地提交：`feat(web): connect AI plans to knowledge learning`。

## 检查点 3：端到端验证与文档

- 修改：`README.md`、`specs/README.md`、本任务六份 Markdown；前述文件中仅修复本范围验收发现的问题。
- 执行 `make test`、`make build VERSION=test-targeted-ai-plans`，使用隔离临时库与 fixture 模型验证生成、重开、知识导航目标、完成记账和旧计划兼容。
- 浏览器可用时验证桌面/移动端操作、跨视角状态、只读家庭视角和错误态；不可用时明确留下未验证项，HTTP/SSR 不能替代点击验收。
- 本地提交：`docs(ai): record targeted study plan verification`。

## 执行规则

确认后连续执行三个检查点，每个检查点验证、同步文档、审查精确暂存差异并 commit，再进入下一阶段。保留无关改动，不推送、不部署、不调用真实付费模型。涉及范围外的自动重排/后台调度需另行设计确认。

## 完成记录

- 检查点 1：`b4b5492 feat(ai): support targeted study plan constraints`，AI/迁移/API 聚焦测试通过。
- 检查点 2：`c428743 feat(web): connect AI plans to knowledge learning`，4 项计划回归和前端构建通过。
- 检查点 3：全量测试、嵌入式构建、AI race 与独立进程 fixture HTTP 全流程通过；文档提交标题为 `docs(ai): record targeted study plan verification`。
- 浏览器按约定尝试检查但连接不可用，未执行真实点击/视觉验收；未拓展到自动重排、后台提醒或真实模型效果评估。
