# 验证记录

## 验证环境

- 日期：2026-11-30
- Go：`go1.22.3 darwin/arm64`
- Node.js：`v24.14.1`
- pnpm：`10.10.0`
- 数据库：隔离 SQLite 文件 `/tmp/alcor-learn-codex.db`
- 验证服务：`127.0.0.1:18137`

## 自动检查

| 检查 | 结果 |
| --- | --- |
| `go test ./...` | 通过 |
| `pnpm -C web gen:api` | 通过 |
| `pnpm -C web typecheck` | 通过 |
| `pnpm -C web build` | 通过 |
| `make build VERSION=v0.1.0` | 通过 |
| `sh -n scripts/deploy.sh` | 通过 |
| Docker Compose 配置解析 | 通过 |
| `git diff --check` | 通过 |

## 单二进制验证

构建产物成功完成数据库迁移、管理员初始化和演示数据写入，并由同一个二进制提供 SPA 与 API。

验证结果：

- `/healthz` 返回 `status=ok` 和版本 `v0.1.0`。
- `/` 返回嵌入后的 React 生产页面。
- 管理员登录成功，`/auth/me` 返回 `admin` 角色和 `active` 状态。
- 概览返回 22 个知识点、16 个已跟踪知识点、55 条学习记录和 4 个领域。
- 图谱返回 22 个节点、19 条边和 4 个分类。

## 未完成验证

浏览器控制服务在验收时返回不可用，未能采集桌面与移动端截图，也未完成真实点击路径和 Console 检查。该限制不影响 HTTP 与构建验证结论，但在正式发布前仍应补做：

1. 桌面端登录、导航、表单和图表交互。
2. 390px 宽度下的移动导航、表格滚动和弹窗布局。
3. 页面刷新后的会话保持。
4. 浏览器 Console 无错误，关键 API 均返回 2xx。

## 残余风险

- 前端部分生产分块超过 500 KB，较慢网络下首次进入功能页面可能延迟。
- MySQL 和 PostgreSQL 的代码路径已实现，但本次只在 SQLite 上完成真实运行验证。
