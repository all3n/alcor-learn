# 0016 实现记录

## 进度流水

- 2026-12-03：确认按需多跳关联展开、聚焦关联子图与个人知识点关联维护方案。
- 2026-12-03（Checkpoint 1）：
  - 在 [repository.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/repository.go) 补充 `created_by` 字段检索与 `FindRelationByID`；
  - 在 [graph.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/graph.go) 为非层级 `GraphLink` 注入数据库 `id` 与当前学习者视角 `editable` 权限标志；
  - 在 [service.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/service.go) 与 [handler.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/handler.go) 实现 `POST /knowledge/custom/relations` 与 `DELETE /knowledge/custom/relations/:id`（强制两端可见性 + 至少一端归属权 + 自环/重复/前置 DAG 环路拦截），更新 [openapi.yaml](file:///Users/wanghuacheng/work/alcor-learn/api/openapi.yaml) 并完成 Go 单元测试与 HTTP 集成测试。
- 2026-12-03（Checkpoint 2）：
  - 在 [knowledge-map.ts](file:///Users/wanghuacheng/work/alcor-learn/web/src/knowledge-map.ts) 新增多跳无环双向关联展开（`collectRelatedNeighborhood`）、隐藏邻居统计（`countRelatedStats`）、保底可见祖先裁剪（`visibleMap(..., pinned)`）与关联子图径向布局（`buildRelationSubgraph` / `mapRadialPositions`），并在 [test-knowledge-map.mjs](file:///Users/wanghuacheng/work/alcor-learn/web/scripts/test-knowledge-map.mjs) 补充单测；
  - 更新 [knowledge.tsx](file:///Users/wanghuacheng/work/alcor-learn/web/src/knowledge.tsx)、[knowledge-detail.tsx](file:///Users/wanghuacheng/work/alcor-learn/web/src/knowledge-detail.tsx) 与 [client.ts](file:///Users/wanghuacheng/work/alcor-learn/web/src/api/client.ts)，支持 1/2 跳关联展开、双击展开、关系类型筛选、「仅看关联子图」开关与详情内一键增删个人知识点关联。
- 2026-12-03（Checkpoint 3）：
  - 完成 `make test` 全仓回归、`make build VERSION=test-knowledge-relations` 单二进制构建与孤立 SQLite 实机 E2E 验收；
  - 更新 [README.md](file:///Users/wanghuacheng/work/alcor-learn/README.md) 与规格文档，状态标记为 `verified`。


