# 实施计划

## 阶段 1：插件包与运行时基础

- 新增 `plugins` 模块、清单解析、包校验、Ed25519 信任根、WASM runtime 抽象和 fixture 插件。
- 定义能力目录、权限模型、资源预算和 `source/v1` ABI；其他能力只登记为未启用契约。
- 完成条件：测试覆盖合法加载、签名/校验失败、不兼容 ABI、超时、内存限制、禁用插件和宿主函数拒绝。
- Commit：`feat(plugin): add signed wasm runtime foundation`

## 阶段 2：插件安装、更新与回滚

- 新增插件平台迁移、repository、可信仓库 client、安装状态机、更新策略、原子激活、回滚和审计。
- 提供 CLI 安装、检查更新、升级、启停和回滚命令，便于在无 Web 环境验证。
- 完成条件：测试覆盖首次安装、重复安装、权限扩大、补丁/次版本策略、主版本阻止、升级失败和回滚。
- Commit：`feat(plugin): add managed installation and updates`

## 阶段 3：内容模型与 Source seam

- 新增内容模型、repository、Source 接口和 capability registry。
- 实现内置 feed、内置 arXiv 和至少一个 fixture WASM Source，复用受限宿主 HTTP client。
- 完成条件：fixture 测试覆盖 RSS、Atom、音频 enclosure、arXiv、去重键和 SSRF 拒绝。
- Commit：`feat(content): add source plugin foundation`

## 阶段 4：同步与调度

- 实现同步服务、数据库租约、运行记录、Runner 和 CLI 手动同步。
- 接入配置、应用启动和优雅关闭。
- 完成条件：测试覆盖成功、重复同步、单渠道失败、租约竞争、超时取消和关闭。
- Commit：`feat(content): add scheduled channel synchronization`

## 阶段 5：HTTP 契约与管理接口

- 先更新 `api/openapi.yaml`，再实现用户与管理员接口。
- 增加插件管理、权限批准、更新回滚、channel 配置校验、分页筛选和 create-log 转换。
- 完成条件：集成测试覆盖插件 RBAC、安装升级回滚、渠道 CRUD、手动同步、列表和学习记录转换。
- Commit：`feat(api): expose plugins and content discovery`

## 阶段 6：前后台界面

- 新增内容发现页、音频控件和记录学习流程。
- 新增后台插件安装/更新/权限/回滚页面，以及渠道配置与同步运行历史。
- 完成条件：类型检查、生产构建和桌面/移动端关键流程通过。
- Commit：`feat(web): add plugin and content management`

## 阶段 7：文档与完整验收

- 更新配置示例、README、任务实现和验证记录。
- 使用本地签名插件仓库、fixture WASM 插件、fixture 渠道和可访问的真实公开源做验收；真实源不可用时不得伪造成功。
- 完成条件：全量测试、构建、迁移往返、插件升级回滚、真实服务和浏览器验收完成或限制明确记录。
- Commit：`docs(plugin): complete extension delivery evidence`

## 预计文件范围

- 新增 `server/internal/modules/plugins/`。
- 新增 `server/internal/modules/content/`。
- 新增 `server/internal/migration/m20261130_0002_plugins_content.go`。
- 修改 `server/internal/app/app.go`、`server/internal/config/config.go`、`server/internal/cli/cli.go`。
- 修改 `api/openapi.yaml` 和生成的 `web/src/api/schema.d.ts`。
- 修改 `web/src/App.tsx`、`web/src/api/client.ts`、`web/src/pages.tsx`、`web/src/styles.css`。
- 修改配置示例、README 和本任务 Markdown。
- 新增测试用插件源码、已签名 fixture 包和本地测试仓库索引；不提交生产私钥。

## 回滚

- 功能可通过 `plugins.enabled=false` 禁止动态插件，通过 `content.enabled=false` 停止 Runner，不影响已有模块。
- 数据库回滚先删除内容引用，再删除插件平台表，不修改现有学习记录。
- 升级可原子回滚到保留的上一个插件版本；动态插件不可用时内置 Source 仍可工作。
- 前端菜单和路由随模块代码一起回退。

## 用户确认

- 状态：confirmed
- 确认日期：2026-11-30
- 确认范围：实施签名 WASM 动态插件平台，自动更新默认关闭且仅允许兼容补丁/次版本；首期完整实现 `source`，其他类型保留版本化扩展契约；首批来源为官方 RSS/Atom 与 arXiv，默认同步 60 分钟并允许 15 分钟至 24 小时。
- 依据：用户在方案说明后明确要求“帮我推进计划直到完成”。
- 范围变化：方案已从“动态渠道配置 + 编译期 Adapter”扩展为“通用签名 WASM 插件平台 + 首个 source 能力”，本确认覆盖修订后的完整七阶段计划。
