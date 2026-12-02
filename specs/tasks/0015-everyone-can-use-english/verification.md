# 0015 验证记录

## Checkpoint 1 验证

- **命令**：`cd server && go test -v -race ./internal/migration/... ./internal/modules/english1000h/... ./internal/app/...`
- **结果**：全部通过（`migration` 7 项、`english1000h` 3 项、`app` 15 项，含 `TestEnglish1000hMigration` 与 `TestEnglish1000hHTTPAndFamilyPermissions`）。
