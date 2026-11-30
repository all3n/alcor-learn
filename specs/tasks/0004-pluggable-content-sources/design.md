# 架构设计

## 模块位置

新增独立 `plugins` 平台模块和 `content` 业务模块。`plugins` 拥有插件包、版本、权限、安装更新和 WASM 生命周期；`content` 拥有渠道、内容条目和同步运行记录。`content` 只依赖版本化的 `source` 能力接口，不感知插件下载、签名或运行时细节。

删除 `plugins` 模块时，包校验、权限、兼容、激活和回滚会散落到各扩展点；删除 `content` 模块时，来源解析、调度、去重、租约和同步状态会散落到 CLI、HTTP handler 和各来源实现中。两个模块分别封装平台复杂性和业务复杂性。

## 插件模型

宿主支持两种实现：

- 内置插件：随主程序编译，承载可信核心能力，也使用相同的能力接口。
- 动态插件：从受信任仓库下载的 WASM 包，由宿主管理安装、权限和执行。

不使用 Go 原生 `plugin` 或 `.so`，因为它要求操作系统、架构、Go 版本和依赖构建完全匹配，并让插件代码获得主进程权限。WASM 提供跨平台包、显式宿主函数、可控资源预算和运行时装卸能力。

动态插件运行时采用纯 Go `wazero`，并通过项目定义的版本化 JSON ABI 调用。`wazero` 被封装在 `plugins/runtime` 内，不能泄漏到业务模块；若后续替换引擎，插件能力契约和业务模块保持不变。

## 插件包

一个插件版本是不可变目录或归档：

```text
manifest.json
plugin.wasm
plugin.wasm.sha256
signature.ed25519
README.md                # 可选，仅供管理员查看
```

清单至少包含插件 ID、名称、版本、宿主兼容范围、ABI 版本、能力类型、入口、权限声明、配置 JSON Schema 和发布者密钥 ID。仓库索引提供可用版本和下载地址，但不能替代包内签名。

插件 ID 和版本遵循不可变、唯一约束。相同 ID/版本的字节发生变化时必须拒绝安装，不能覆盖供应链证据。

## 能力契约

平台按能力类型注册版本化契约：

- `source/v1`：发现和获取规范化内容，本任务完整实现。
- `processor/v1`：输入内容并返回派生文本或元数据，预留契约边界。
- `recommender/v1`：输入候选与上下文并返回排序结果，预留契约边界。
- `sink/v1`：接收事件或内容并写入外部目标，预留契约边界。
- `assessment/v1`：读取学习上下文并返回练习或评估，预留契约边界。

首期只开放 `source/v1` 的可执行入口。其他类型先进入能力目录和权限模型，后续任务新增 ABI、测试套件和业务集成后才可启用。

## Source 接口

```go
type Source interface {
    Validate(config json.RawMessage) error
    Fetch(ctx context.Context, input FetchInput) (FetchOutput, error)
}
```

- `Validate` 在保存渠道前校验 Source 专属配置。
- `Fetch` 接收规范化配置、上次游标和数量限制，返回统一条目与下一游标。
- Source 不访问数据库、不创建学习记录，也不管理调度。
- Registry 使用稳定 `plugin_id` 和能力版本查找实现；不存在、被禁用或不兼容的实现使渠道不可启用。

首批两个 Source 实现使这个 seam 成为真实变化点：

- `feed`：解析 RSS 2.0、Atom，识别 enclosure 音频。
- `arxiv`：构造白名单 arXiv 查询并解析 Atom 元数据。

## 安装与更新

安装或升级遵循固定状态机：

```text
download -> checksum -> signature -> compatibility -> install disabled
-> permission approval -> health check -> atomic activation -> retain previous
```

- 下载只允许配置的 HTTPS 仓库，仓库和发布者密钥分别受信。
- 新版本先落入独立不可变目录，不能覆盖当前版本。
- 激活通过数据库当前版本指针原子切换；进行中的调用继续使用旧实例，新调用使用新版本。
- 激活后健康检查失败、启动失败或短期错误率越界时自动恢复旧指针。
- 卸载前检查渠道引用；当前或回滚保留版本不可直接删除。
- 默认只手动检查和安装更新。可选策略为 `patch` 或 `minor`，只处理宿主兼容且签名可信的版本；`major` 始终需要管理员确认。

## 权限与隔离

每个插件版本声明权限，管理员在首次安装和权限扩大时批准：

- 网络域名和端口白名单，重定向后重新校验。
- 只读 secret reference；插件永远看不到其他插件或宿主配置。
- 命名空间 KV 存储和容量配额。
- 调度能力和最短运行间隔。
- 最大请求体、响应体、条目数、执行时长、内存、并发和调用频率。

默认不提供文件系统、原生 socket、进程、环境变量、系统时钟写入或任意宿主函数。所有网络请求优先由宿主受限 HTTP 函数代理，复用 SSRF、超时和审计策略。插件故障被转换为结构化错误，不允许 panic 穿透业务边界。

## 数据模型

### `content_channels`

- `id`、`name`、`slug`、`topic`、`plugin_id`、`capability_version`
- `enabled`、`schedule_minutes`、`config_json`
- `cursor`、`last_synced_at`、`next_sync_at`
- `lease_owner`、`lease_until`
- `created_at`、`updated_at`

`config_json` 只保存非敏感配置。未来需要密钥时保存 secret reference，不直接保存明文凭据。

### 插件平台表

- `plugin_installations`：插件 ID、启停状态、当前版本、更新策略和仓库来源。
- `plugin_versions`：版本、内容 hash、签名、兼容范围、清单、安装路径和健康状态。
- `plugin_permissions`：声明权限、批准状态、批准时间和批准人。
- `plugin_operations`：安装、升级、回滚、卸载的状态、错误摘要和审计时间。

### `content_items`

- `id`、`channel_id`、`external_id`、`content_hash`
- `title`、`summary`、`url`、`audio_url`、`image_url`
- `content_type`、`language`、`authors_json`、`tags_json`
- `published_at`、`fetched_at`

唯一约束为 `(channel_id, external_id)`；缺少稳定 ID 时由规范化 URL 和发布时间生成 hash。

### `content_sync_runs`

- `id`、`channel_id`、`trigger`、`status`
- `started_at`、`finished_at`
- `fetched_count`、`created_count`、`updated_count`
- `error_code`、`error_message`

错误信息截断并去除敏感配置。

## 调度与一致性

- 服务启动后由 `Runner` 定期扫描到期渠道。
- 每个渠道通过数据库条件更新获取有时限租约，避免多实例同时执行同一渠道。
- 每次同步设置独立超时；并发数通过配置限制。
- 单次事务写入条目、游标、下次调度时间和运行结果。
- 服务关闭时取消上下文并等待有界时间，不阻塞 HTTP shutdown。
- 提供 CLI `alcor content sync [channel]`，便于调试和无调度运行。

## HTTP 接口

学习者：

- `GET /content/channels`
- `GET /content/items`
- `GET /content/items/:id`
- `POST /content/items/:id/create-log`

管理员：

- `GET /admin/plugins`
- `POST /admin/plugins/install`
- `POST /admin/plugins/:id/check-updates`
- `POST /admin/plugins/:id/upgrade`
- `POST /admin/plugins/:id/rollback`
- `POST /admin/plugins/:id/enable`
- `POST /admin/plugins/:id/disable`
- `DELETE /admin/plugins/:id`
- `GET /admin/plugins/:id/operations`
- `GET/POST /admin/content/channels`
- `PUT/DELETE /admin/content/channels/:id`
- `POST /admin/content/channels/:id/sync`
- `GET /admin/content/sync-runs`

手动同步返回已接受状态，实际执行走 Runner，避免 HTTP 请求长时间占用。

## 前端

- 前台新增“内容发现”，以列表为主，支持主题、渠道、类型和关键词筛选。
- 条目显示来源、发布时间、作者、摘要、音频播放、原文外链和“记录学习”。
- 后台新增“插件管理”，展示来源、签名、版本、能力、权限、兼容性、更新策略、历史和错误。
- 后台新增“内容渠道”，提供 Source 类型、配置、同步周期、启停、手动同步和运行历史。
- 配置表单由插件 JSON Schema 生成受控字段；不提供任意 JSON 编辑器，也不执行插件脚本。

## 安全与合规

- 仅允许 HTTPS；每次 DNS 解析和重定向都拒绝 loopback、link-local、私网和保留地址。
- 设置连接、响应和总请求超时，限制最大响应体和最大条目数。
- 只接受 RSS、Atom 和明确支持的 XML 内容类型，不执行远程脚本。
- 前端按纯文本展示摘要，不直接渲染来源 HTML。
- 默认只保存元数据、短摘要和外部链接，不转载全文或媒体文件。
- 请求使用明确 User-Agent，遵守渠道速率限制和使用条款。
- 插件包必须通过 SHA-256 和 Ed25519 校验；信任根由管理员配置，不接受包内自带公钥作为信任依据。
- 插件文件保存在专用不可执行目录，使用临时文件下载并在校验后原子重命名。
- 插件安装、权限批准、升级、回滚和卸载写入审计记录，错误输出截断并清除敏感值。

## 兼容性与迁移

- 新增第二个版本化数据库迁移，不修改初始迁移；插件平台表和内容表在同一任务迁移中按依赖顺序创建。
- SQLite、MySQL、PostgreSQL 均使用可移植字段；JSON 内容以 text 保存并由应用校验。
- OpenAPI 先更新，再生成前端类型。
- ABI 和清单均显式版本化；宿主升级必须继续支持已声明的兼容范围，不能静默改变调用语义。
