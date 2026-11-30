# 架构设计

## 模块位置

新增 `content` 业务模块，拥有渠道、内容条目和同步运行记录。模块对应用组合根暴露一个小型服务接口，对外部来源定义内部 Adapter seam。

删除该模块时，来源解析、调度、去重、租约、安全请求和同步状态等复杂性会重新散落到 CLI、HTTP handler 和各来源实现中，因此该模块具备足够深度。

## Adapter 接口

```go
type Adapter interface {
    Validate(config json.RawMessage) error
    Fetch(ctx context.Context, input FetchInput) (FetchOutput, error)
}
```

- `Validate` 在保存渠道前校验 Adapter 专属配置。
- `Fetch` 接收规范化配置、上次游标和数量限制，返回统一条目与下一游标。
- Adapter 不访问数据库、不创建学习记录，也不管理调度。
- Registry 使用稳定 `adapter_key` 查找 Adapter；未知 key 使渠道不可启用。

首批两个 Adapter 使这个 seam 成为真实变化点：

- `feed`：解析 RSS 2.0、Atom，识别 enclosure 音频。
- `arxiv`：构造白名单 arXiv 查询并解析 Atom 元数据。

## 动态扩展层级

1. 新渠道：管理员通过配置新增 RSS/Atom URL 或 arXiv 查询，无需重新编译。
2. 新协议：开发者实现 Adapter 并在组合根注册，复用调度、存储、安全和界面。
3. 进程外插件：未来可在同一 Adapter seam 增加受控 HTTP/gRPC Adapter；不属于本次范围。

不使用 Go 原生 `plugin` 包，因为它依赖操作系统和完全一致的 Go 构建环境，还允许第三方代码直接获得主进程权限，不适合当前单二进制和多平台目标。

## 数据模型

### `content_channels`

- `id`、`name`、`slug`、`topic`、`adapter_key`
- `enabled`、`schedule_minutes`、`config_json`
- `cursor`、`last_synced_at`、`next_sync_at`
- `lease_owner`、`lease_until`
- `created_at`、`updated_at`

`config_json` 只保存非敏感配置。未来需要密钥时保存 secret reference，不直接保存明文凭据。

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

- `GET/POST /admin/content/channels`
- `PUT/DELETE /admin/content/channels/:id`
- `POST /admin/content/channels/:id/sync`
- `GET /admin/content/sync-runs`

手动同步返回已接受状态，实际执行走 Runner，避免 HTTP 请求长时间占用。

## 前端

- 前台新增“内容发现”，以列表为主，支持主题、渠道、类型和关键词筛选。
- 条目显示来源、发布时间、作者、摘要、音频播放、原文外链和“记录学习”。
- 后台新增“内容渠道”，提供 Adapter 类型、配置、同步周期、启停、手动同步和运行历史。
- 配置表单按 Adapter key 切换字段；不提供任意 JSON 编辑器作为主要入口。

## 安全与合规

- 仅允许 HTTPS；每次 DNS 解析和重定向都拒绝 loopback、link-local、私网和保留地址。
- 设置连接、响应和总请求超时，限制最大响应体和最大条目数。
- 只接受 RSS、Atom 和明确支持的 XML 内容类型，不执行远程脚本。
- 前端按纯文本展示摘要，不直接渲染来源 HTML。
- 默认只保存元数据、短摘要和外部链接，不转载全文或媒体文件。
- 请求使用明确 User-Agent，遵守渠道速率限制和使用条款。

## 兼容性与迁移

- 新增第二个版本化数据库迁移，不修改初始迁移。
- SQLite、MySQL、PostgreSQL 均使用可移植字段；JSON 内容以 text 保存并由应用校验。
- OpenAPI 先更新，再生成前端类型。
