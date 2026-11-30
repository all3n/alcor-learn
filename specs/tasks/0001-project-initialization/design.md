# 架构与实现计划

本设计属于任务 `0001-project-initialization`，任务入口见 [README.md](README.md)。

## API 约定

- API 前缀为 `/api/v1`。
- 成功响应使用 `{ "data": ... }`，失败响应使用 `{ "error": { "code", "message", "details" }, "request_id": "..." }`。
- 列表统一接受 `page` 和 `page_size`，最大页大小为 200。
- 时间使用 RFC 3339，日期查询使用 `YYYY-MM-DD`。
- 鉴权使用 Bearer JWT；`/admin/**` 必须由服务端验证管理员角色。

## 模块边界

- `server/internal/app` 是唯一组合根；业务模块仅通过窄接口协作。
- `user/auth` 管理身份和权限，`knowledge` 管理知识库，`learning` 管理学习事件，`mastery` 管理评估投影，`dashboard` 只做只读聚合。
- `api/openapi.yaml` 是 HTTP 契约源；`web/src/api/schema.d.ts` 由它生成，不手写接口类型。
- `web` 使用 React、Ant Design、TanStack Query 和 ECharts。页面通过统一 API 客户端处理 envelope、JWT 与错误。

## 数据与兼容性

- 所有主键使用无符号 64 位语义；前端将其作为 `number` 使用，MVP 数据量不得超过 JavaScript 安全整数范围。
- 时间通过 RFC 3339 传输，服务端持久化时统一 UTC。
- 迁移保存显式 schema 快照；SQLite、MySQL、PostgreSQL 差异封装在数据库与 repository 层。
- 删除知识点会按契约级联其关系、掌握度和关联记录，子节点解除父级关系。

## 数据库迁移

- 每次 schema 变化新增不可变迁移 ID，不修改已经发布的迁移。
- 迁移内容使用独立快照结构，不直接对当前业务 model 执行 `AutoMigrate`。
- 升级和回滚必须在事务能力允许的范围内执行，并提供状态查询。
- SQLite 默认开启外键约束；不同数据库的 DSN、连接池和日志差异由 database 包处理。

## 知识图谱

- 知识点只允许引用同领域父节点，更新父节点时必须阻止层级环。
- `prerequisite` 关系构成有向无环图，写入前执行可达性检查。
- `related` 与 `extends` 不参与 prerequisite 的环路判断。
- 图谱查询聚合领域分类、知识节点、层级边和业务关系边，并可叠加当前用户掌握度。

## 掌握度模型

- 每次评估保存为不可变事件，当前掌握度是可重建投影。
- 自评、测验、实践和复习分别使用不同可信权重。
- 新评估通过指数移动平均融合已衰减的历史分数。
- 遗忘曲线使用 `R = exp(-days / stability)`；成功评估增加稳定期，失败评估缩短稳定期。
- 有效分数保留 50% 下限，避免长时间未复习后直接归零；下次复习时间为最近评估时间加稳定期。

## 失败与安全

- API 使用统一成功/错误 envelope；表单展示业务错误，未知错误保留 request ID。
- JWT 仅保存在浏览器会话存储，关闭标签页后失效；服务端仍在每次请求校验用户状态。
- `/admin/**` 由服务端角色中间件强制保护，前端菜单隐藏不作为权限边界。
- release 模式禁止默认 JWT 密钥；部署脚本要求显式传入安全密钥和管理员密码。
- 图谱只使用 API 返回字段渲染，不执行用户提供的 HTML。

## 本次文件变更

- 新增产品、架构和前端交互规格。
- 新增 `web` 工程、OpenAPI 类型生成、前台页面和后台页面。
- 新增根 Makefile、示例配置、Dockerfile、本地部署脚本和 GitHub Actions。
- 不修改已实现的后端业务规则；仅在联调发现契约偏差时补测试后修复。

## 验证

1. `go test ./...`
2. `pnpm -C web gen:api && pnpm -C web typecheck && pnpm -C web build`
3. `make build` 后运行单二进制，检查登录、概览、学习记录、评估、图谱和后台页面。
4. 桌面与移动视口检查无文本遮挡、空白图表或不可达操作。
