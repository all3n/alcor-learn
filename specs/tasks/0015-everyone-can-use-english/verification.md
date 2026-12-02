# 0015 验证记录

## Checkpoint 1 验证

- **命令**：`cd server && go test -v -race ./internal/migration/... ./internal/modules/english1000h/... ./internal/app/...`
- **结果**：全部通过（`migration` 7 项、`english1000h` 3 项、`app` 15 项，含 `TestEnglish1000hMigration` 与 `TestEnglish1000hHTTPAndFamilyPermissions`）。

## Checkpoint 2 验证

- **命令**：`make gen && pnpm -C web typecheck && pnpm -C web test:english-1000h && pnpm -C web build`
- **结果**：全部通过（`tsc --noEmit` 零错误、`test-english-1000h.mjs` 2/2 通过、`vite build` 正常构建）。

