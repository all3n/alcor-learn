# 0014 验证记录

## Checkpoint 1 验证

- **命令**：`cd server && go test -v -race ./internal/migration/... ./internal/modules/textbook/... ./internal/app/...`
- **结果**：全部通过（`migration` 6 项、`textbook` 7 项、`app` 14 项，含 `TestChinaTextbooksMigration` 与 `TestChinaTextbookHTTPWorkflow`）。
