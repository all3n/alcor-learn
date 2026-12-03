# 0017 验证记录

## 自动化验证命令与结果

在 Checkpoint 2 代码全部落盘后运行 `pnpm -C web build && make test`，全部通过：

1. **前端产物构建与类型生成（`pnpm -C web build`）**：
   - `pnpm gen:api`（`openapi-typescript ../api/openapi.yaml -o src/api/schema.d.ts`）：成功（85.3ms）。
   - `tsc --noEmit`：通过，0 类型错误。
   - `vite build`：4090 modules transformed，5.16s 完成打包（包含独立 chunk `dashboard-navigation-*.js`）。
2. **后端全量测试（`cd server && go test ./...`）**：
   - 全部服务端测试包（`app` 4.885s，其余包 cached）全部 `ok`。
3. **前端模块专项测试**：
   - `pnpm -C web test:dashboard`：4/4 通过（参数安全校验、URL 构造器、ECharts 雷达与环形图点击解析、掌握等级筛选与未学习差集计算）。
   - `pnpm -C web test:ai-report`：4/4 通过。
   - `pnpm -C web test:knowledge`：7/7 通过。
   - `pnpm -C web test:study-plan`：4/4 通过。
   - `pnpm -C web test:pronunciation`：8/8 通过。
   - `pnpm -C web test:vocab-books`：8/8 通过。
   - `pnpm -C web test:textbooks`：2/2 通过。
   - `pnpm -C web test:english-1000h`：2/2 通过。

## 残余风险与说明

- 目标页（`/graph`、`/mastery`、`/learning`、`/language`、`/profile`）的 React 运行时交互路径通过 TypeScript 编译、Vite 生产打包及纯函数导航测试覆盖；真实浏览器点击联调可在重编重启本地 `127.0.0.1:18137` 服务后进一步验证。
- 本次任务未对正在运行的本地服务（`PID 9521`）执行自动重启，仍运行变更前构建版本；如需在线体验，可按需运行 `make build` 并重启服务。
