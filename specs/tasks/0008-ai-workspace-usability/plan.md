# 实施计划

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-01
- 确认范围：AI 工作台缓存同步、历史操作和安全 Markdown 阅读体验。
- 依据：用户明确回复“好的 按推荐推进”，授权按推荐三阶段方案持续实施、验证及本地提交。
- 范围变化：无。

## 阶段 1：状态与操作反馈

- 文件：`web/src/ai.tsx`。
- 修复学习记录查询失效键，区分任务勾选与记账刷新；完善生成后的筛选与页码、删除后的详情保留和页码回退。
- 验证：`pnpm -C web typecheck`、`pnpm -C web build`；浏览器可用时验证生成、删除、跨页面记录刷新与家庭视角。
- 检查点：同步任务记录、审查 staged diff，提交 `fix(ai): synchronize plan actions and report history`。

## 阶段 2：报告阅读体验

- 文件：新增 `web/src/ai-report.tsx`，修改 `web/src/ai.tsx`、`web/src/styles.css`、`web/package.json`、`web/pnpm-lock.yaml`。
- 验证补充：新增 `web/scripts/test-ai-report.mjs`，通过现有 Vite 和 Node 内置测试验证安全渲染，接入 `Makefile` 的 `make test`，不引入新测试框架。
- 引入安全 Markdown 渲染，支持 GFM 表格与代码样式，处理长文本和手机宽度。
- 验证：类型检查、构建；浏览器可用时验证 HTML/危险协议不会执行及桌面/窄屏阅读。
- 检查点：同步任务记录、审查 staged diff，提交 `feat(ai): improve report reading with safe markdown`。

## 阶段 3：回归与文档

- 文件：`specs/README.md`、本任务所有 Markdown，按需更新 `README.md`。
- 执行 `make test`、`make build VERSION=test-ai-workspace`，记录实际结果和交互验收限制。
- 检查点：提交 `docs(ai): record workspace optimization verification`。

## 执行授权与回滚

确认后持续完成三个阶段，无需逐步确认。仅创建本地提交；不推送、部署或发布。每阶段可通过对应提交回退，无数据库迁移。

## 完成记录

- 三阶段实现、自动化验证、文档同步及本地提交检查点均完成。
- 本地测试实例更新到新构建，服务与静态资源冒烟通过；浏览器不可用时的验收限制详见 `verification.md`。
