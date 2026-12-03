# 0016 模块与接口设计

- **后端（`server/internal/modules/knowledge/`）**：
  - `repository.go`：`AllPoints` 增加 `created_by` 字段读取；新增 `FindRelationByID(ctx, id)`。
  - `graph.go`：`GraphLink` 新增 `ID uint64`（`omitempty`）与 `Editable bool`（`omitempty`），向后兼容既有结构。
  - `service.go` / `handler.go`：新增 `CreateUserRelation` 与 `DeleteUserRelation`，分别挂载 `POST /knowledge/custom/relations` 与 `DELETE /knowledge/custom/relations/:id`。
- **前端（`web/src/knowledge-map.ts`, `knowledge.tsx`, `knowledge-detail.tsx`）**：
  - `collectRelatedNeighborhood` / `countRelatedStats` / `visibleMap(..., pinned)` / `buildRelationSubgraph` 实现纯函数双向 BFS 多跳展开与子图裁剪；
  - `knowledge.tsx` 提供 1 跳/2 跳展开、聚焦关联子图、关系筛选与双击快捷展开；
  - `knowledge-detail.tsx` 提供「在图谱中展开」快捷按钮与关联关系增删表单。
