# 0016 实施计划

1. **Checkpoint 1 — 规格文档、后端用户级关联接口与测试**
   - 范围：`specs/tasks/0016-knowledge-relation-expansion/*`、`server/internal/modules/knowledge/{repository,graph,service,handler,service_test}.go`、`server/internal/app/knowledge_relation_test.go`、`api/openapi.yaml`。
   - 验证：`cd server && go test -v -race ./internal/modules/knowledge/... ./internal/app/...`
   - 提交：`feat(knowledge): add user-scoped relation APIs and relation IDs on graph links`
2. **Checkpoint 2 — 前端关联展开、聚焦子图与编辑交互**
   - 范围：`web/src/api/{schema.d.ts,client.ts}`、`web/src/{knowledge-map.ts,knowledge.tsx,knowledge-detail.tsx}`、`web/scripts/test-knowledge-map.mjs`。
   - 验证：`make gen && pnpm -C web typecheck && pnpm -C web test:knowledge && pnpm -C web build`
   - 提交：`feat(web): support multi-hop knowledge relation expansion, focus subgraph and relation editing`
3. **Checkpoint 3 — 全量回归、单二进制 E2E 与文档收尾**
   - 范围：`README.md`、`specs/tasks/0016-knowledge-relation-expansion/{README,implementation,verification}.md`。
   - 验证：`make test && make build VERSION=test-knowledge-relations` 与单二进制 E2E 实测。
   - 提交：`docs(knowledge): document knowledge relation expansion and verification`
