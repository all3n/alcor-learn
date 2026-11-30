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
