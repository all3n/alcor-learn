# 0014 验证记录

## Checkpoint 1 验证

- **命令**：`cd server && go test -v -race ./internal/migration/... ./internal/modules/textbook/... ./internal/app/...`
- **结果**：全部通过（`migration` 6 项、`textbook` 7 项、`app` 14 项，含 `TestChinaTextbooksMigration` 与 `TestChinaTextbookHTTPWorkflow`）。

## Checkpoint 2 验证

- **命令**：`make gen && pnpm -C web typecheck && pnpm -C web test:textbooks && pnpm -C web build`
- **结果**：全部通过（`tsc --noEmit` 零错误、`test-textbooks.mjs` 2/2 通过、`vite build` 顺利输出 `textbooks` 独立懒加载分片）。

