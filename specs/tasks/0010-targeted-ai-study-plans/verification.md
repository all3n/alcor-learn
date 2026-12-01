# 验证记录

## 当前证据

- 只读探索确认通用 AI 学习计划已经存在；本轮为定向计划扩展草案。
- 检查点 1：`go test ./internal/modules/ai ./internal/migration ./internal/app` 通过；涵盖每日合计预算、非法/缺失动作、目标覆盖、范围外 ID、无效结果不落库、私有目标不发送给模型、源点私有化后无关联记账、旧计划迁移保留与家庭权限。
- `pnpm -C web gen:api` 通过。
- 检查点 2：`pnpm -C web test:study-plan` 4/4 通过；验证按天合计、更新索引不漂移、安全 ID/标签解析、学习者预填隔离、任务链接、旧计划与不可见目标降级、只读按钮。
- `pnpm -C web build` 通过（包含 API 生成和 TypeScript 检查）；存在原有大 chunk 提示，构建成功。
- 浏览器库存检查返回 apps/browsers 均为空，宿主连接不可用；本轮无法验证真实桌面/手机点击与视觉效果。SSR 和链接测试不作为浏览器验收通过证据。

## 完整验证

- `make test`：全量 Go 测试、API 类型生成、TypeScript、4 项 Markdown 安全渲染、6 项知识图谱/图形、4 项计划回归均通过。
- `make build VERSION=test-targeted-ai-plans`：前端和嵌入式 Go 二进制构建通过。构建代码提交为 `c428743`；后续检查点仅同步文档。
- `go test -race ./internal/modules/ai`：通过。
- 迁移回归在临时 SQLite 中验证 0006 → 0007 → down → up，保留原计划正文、任务与完成状态；历史知识迁移测试仍通过。
- 保留大 chunk、Node url.parse 弃用、pnpm 忽略 esbuild 脚本等现有非失败提示；未更改构建工具或依赖。

## 独立进程 fixture 验收

- 应用：`http://127.0.0.1:18144/ai`；模型：本机 `18145`，不调用真实付费服务。
- 临时目录：`/tmp/alcor-plan-acceptance.BRsQYi/`，包含 config.yaml、provider.mjs、verify.mjs、acceptance.db、evidence.json。所有账号和密钥为专用虚构 fixture 值。
- 执行：`node /tmp/alcor-plan-acceptance.BRsQYi/verify.mjs`，退出码 0。脚本会创建演示数据，只适合新建隔离库，不作为可重复运行的生产脚本。
- `/healthz` 为 ok；`/api/v1/version` 为 test-targeted-ai-plans / c428743。
- 创建“分数 / 二分之一”两个知识点；生成计划 1，7 天每日 20 分钟，两点均被覆盖；重开后目标、名称快照和预算保持一致。
- 图解 1、三题练习 1、作答 1 成功；答案在提交前隐藏，客观题评分 2/2，简答自评成功。
- 计划任务连续两次“完成并记入学习记录”，均复用日志 1；日志总数为 1，并关联原目标知识点。
- 超预算模型输出返回失败且没有新增计划；旧参数调用与原个人报告成功。
- `/ai` 返回的嵌入 HTML、入口 JS 和 CSS 与构建目录字节一致。

## 验收边界

真实桌面/手机点击、图形布局、跨视角实际交互尚未执行：浏览器宿主不可用。权限和视角预填由服务端集成测试、纯函数与 SSR 验证支持，但不宣称已经完成浏览器验收。模拟模型用于验证协议和流程，不证明真实模型的教学质量。
