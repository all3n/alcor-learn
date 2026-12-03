# 0016 实现记录

## 进度流水

- 2026-12-03：确认按需多跳关联展开、聚焦关联子图与个人知识点关联维护方案。
- 2026-12-03（Checkpoint 1）：
  - 在 [repository.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/repository.go) 补充 `created_by` 字段检索与 `FindRelationByID`；
  - 在 [graph.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/graph.go) 为非层级 `GraphLink` 注入数据库 `id` 与当前学习者视角 `editable` 权限标志；
  - 在 [service.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/service.go) 与 [handler.go](file:///Users/wanghuacheng/work/alcor-learn/server/internal/modules/knowledge/handler.go) 实现 `POST /knowledge/custom/relations` 与 `DELETE /knowledge/custom/relations/:id`（强制两端可见性 + 至少一端归属权 + 自环/重复/前置 DAG 环路拦截），更新 [openapi.yaml](file:///Users/wanghuacheng/work/alcor-learn/api/openapi.yaml) 并完成 Go 单元测试与 HTTP 集成测试。
