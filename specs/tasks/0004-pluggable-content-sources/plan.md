# 实施计划

## 阶段 1：内容模型与 Adapter seam

- 新增迁移、模型、repository、Adapter 接口和 registry。
- 实现 feed 与 arXiv Adapter、受限 HTTP client 和单元测试。
- 完成条件：fixture 测试覆盖 RSS、Atom、音频 enclosure、arXiv、去重键和 SSRF 拒绝。
- Commit：`feat(content): add source adapter foundation`

## 阶段 2：同步与调度

- 实现同步服务、数据库租约、运行记录、Runner 和 CLI 手动同步。
- 接入配置、应用启动和优雅关闭。
- 完成条件：测试覆盖成功、重复同步、单渠道失败、租约竞争、超时取消和关闭。
- Commit：`feat(content): add scheduled channel synchronization`

## 阶段 3：HTTP 契约与管理接口

- 先更新 `api/openapi.yaml`，再实现用户与管理员接口。
- 增加 channel 配置校验、分页筛选和 create-log 转换。
- 完成条件：集成测试覆盖 RBAC、CRUD、手动同步、列表和学习记录转换。
- Commit：`feat(content): expose content discovery APIs`

## 阶段 4：前后台界面

- 新增内容发现页、音频控件和记录学习流程。
- 新增后台渠道配置与同步运行历史。
- 完成条件：类型检查、生产构建和桌面/移动端关键流程通过。
- Commit：`feat(web): add pluggable content discovery`

## 阶段 5：文档与完整验收

- 更新配置示例、README、任务实现和验证记录。
- 使用本地 fixture 渠道和可访问的真实公开源做验收；真实源不可用时不得伪造成功。
- 完成条件：全量测试、构建、迁移往返、真实服务和浏览器验收完成或限制明确记录。
- Commit：`docs(content): complete plugin delivery evidence`

## 预计文件范围

- 新增 `server/internal/modules/content/`。
- 新增 `server/internal/migration/m20261130_0002_content.go`。
- 修改 `server/internal/app/app.go`、`server/internal/config/config.go`、`server/internal/cli/cli.go`。
- 修改 `api/openapi.yaml` 和生成的 `web/src/api/schema.d.ts`。
- 修改 `web/src/App.tsx`、`web/src/api/client.ts`、`web/src/pages.tsx`、`web/src/styles.css`。
- 修改配置示例、README 和本任务 Markdown。

## 回滚

- 功能可通过 `content.enabled=false` 停止 Runner，不影响已有模块。
- 数据库回滚删除新增三张表，不修改现有学习记录。
- 前端菜单和路由随模块代码一起回退。

## 用户确认

- 状态：pending
- 确认日期：待确认
- 确认范围：待用户确认推荐插件模式、首批来源和默认调度策略后填写。
- 依据：待确认
- 范围变化：无
