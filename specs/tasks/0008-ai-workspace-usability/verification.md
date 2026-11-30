# 验证记录

## 探索证据

- `web/src/pages.tsx` 学习记录列表查询键为 `['logs', activeUser?.id, page]`。
- `web/src/ai.tsx` 记账后的失效键为 `['learning']`，与实际消费方不一致。
- 报告正文使用 Typography 纯文本；删除成功无条件清除 selected；生成成功只设置 selected。

## 验证清单

- `pnpm -C web typecheck`
- `pnpm -C web build`
- `make test`
- `make build VERSION=test-ai-workspace`
- 浏览器可用时：缓存同步、历史筛选与页码、详情保留、只读限制、Markdown 安全和窄屏阅读。

实际结果按以下阶段记录；浏览器交互验证受运行环境限制。

## 阶段 1 结果（2026-12-01）

- `pnpm -C web typecheck`：通过。
- `pnpm -C web build`：通过；原有主包超过 500 kB 提示仍存在。
- 浏览器库存查询失败：连接宿主不可用，未执行页面点击或截图验收。
- 审查查询失效键与实际消费方一致，并按 perspective 限定；生成与删除完成回调维护详情选择和有效页码。

## 阶段 2 结果（2026-12-01）

- `pnpm -C web test:ai-report`：4 项通过，覆盖 GFM、原始 HTML、危险及非 HTTP 协议、外链属性和图片替代文字。
- `pnpm -C web typecheck`、`pnpm -C web build`：通过。
- AI 页面仍按路由懒加载；新增 Markdown 后 AI 分块约 175.92 kB，gzip 54.57 kB。主包原有大小告警仍存在。
- 浏览器宿主不可用，未完成桌面/窄屏视觉验收和真实点击；SSR 渲染测试不替代浏览器交互证据。

## 阶段 3 结果（2026-12-01）

- `make test`：通过，包含 OpenAPI 类型生成、Go 全套测试、TypeScript 类型检查及 4 项 Markdown 渲染测试。Go 部分结果使用测试缓存。
- `make build VERSION=test-ai-workspace`：通过，包含锁文件安装、前端生产构建、静态资源嵌入和 CGO 禁用的 Go 二进制构建；构建代码提交为 `43a9023`。
- 安装过程提示 Node `url.parse()` 弃用、esbuild 安装脚本被忽略，前端构建提示已有大分块；均未阻断测试和构建。
- 本地测试入口：`http://127.0.0.1:18140/ai`，fixture 模型监听 `127.0.0.1:18141`；保留原测试数据库，未改动其他测试端口。
- `/healthz` 返回 `status=ok`、`version=test-ai-workspace`；`/api/v1/version` 返回代码提交 `43a9023`。
- `/ai`、入口 JS/CSS 及 AI 懒加载 JS 均返回 200，与本次 `web/dist` 构建逐字节一致。
- 使用测试管理员登录，已认证 `/ai/models`、`/ai/artifacts`、`/ai/context-preview` 均返回 200 和有效数据。首次冒烟脚本误读 token 字段，按接口的 `access_token` 修正后通过，无产品代码修改。
- 验证范围限制：HTTP 冒烟确认服务与资源正常，不证明前端缓存交互和视觉表现；浏览器宿主不可用，保留相关人工验收限制。
