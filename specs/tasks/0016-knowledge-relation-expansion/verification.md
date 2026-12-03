# 0016 验证记录

## Checkpoint 1 验证

- **命令**：`cd server && go test -v -race ./internal/modules/knowledge/... ./internal/app/...`
- **结果**：全部通过（`knowledge` 5 项、`app` 16 项，含 `TestUserRelationsGraphMetadataAndCycleGuard` 与 `TestKnowledgeCustomRelationsAndViewerGuardHTTP`）。

## Checkpoint 2 验证

- **命令**：`make gen && pnpm -C web typecheck && pnpm -C web test:knowledge && pnpm -C web build`
- **结果**：全部通过（`tsc --noEmit` 零错误、`test:knowledge` 7/7 通过、`vite build` 顺利产出）。

## Checkpoint 3 全量回归与实机 E2E 验证

1. **全量回归与单二进制构建**：`make test && make build VERSION=test-knowledge-relations` 退出码 `0`（Go 全部模块、`tsc`、前端全 7 套 Node 单测及 `./bin/alcor` 构建全部通过）。
2. **孤立单二进制 E2E 实测**：启动 `./bin/alcor serve` 对接临时 SQLite 数据库，实测通过 `/graph` SPA 路由、`POST /api/v1/knowledge/custom/relations`（`201`）、前置环路拦截（`422`）、`GET /api/v1/knowledge/graph` 返回 `id` 与 `editable: true`、只读 `viewer`（`X-Act-As-User`）写接口拦截（`403`）及 `DELETE /api/v1/knowledge/custom/relations/:id`（`204`），输出 `E2E_KNOWLEDGE_RELATIONS_PASS`。
