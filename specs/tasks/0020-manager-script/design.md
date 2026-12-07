# 0020 模块与接口设计

本任务不涉及业务模块与 HTTP 接口，只改动开发工具入口、CI 工作流与提示文案。

## 命令一览

| 分组 | 命令 | 行为 | 与原 Makefile 的关系 |
| --- | --- | --- | --- |
| 开发 | `gen` | `pnpm -C web gen:api` | 同名目标 |
| 开发 | `dev-server` | `cd server && go run ./cmd/alcor serve` | 同名目标 |
| 开发 | `dev-web` | `pnpm -C web dev` | 同名目标 |
| 开发 | `vendor-datasets` | 转调 `scripts/sync-vendor-datasets.sh` | 同名目标 |
| 检查 | `test` | `gen`、后端测试、前端类型检查与 9 组前端测试 | 同名目标，顺序一致 |
| 检查 | `test-web` | 前端类型检查与 9 组 `node --test` | 同名目标 |
| 检查 | `lint` | `go vet`、工具链自带 `gofmt -l` 无输出、golangci-lint v2.15.0 | 同名目标 |
| 检查 | `vulncheck` | govulncheck，扫描 `server` | 同名目标 |
| 检查 | `check` | `gen`、契约漂移检查、`test-web`、`lint`、`go test`、`vulncheck` | 新增，顺序与 CI 的检查步骤一致 |
| 构建与部署 | `build [VERSION]` | 清理、安装依赖、前端构建、嵌入并编译 `bin/alcor`，最后输出版本 | 同名目标；`VERSION` 可由参数或环境变量给出 |
| 构建与部署 | `clean` | 删除 `bin/`、`web/dist/` 与嵌入目录中的产物 | 同名目标 |
| 构建与部署 | `deploy` | 转调 `scripts/deploy.sh` | 同名目标 |
| 本地实例 | `local start` | 后台启动本地实例并等待健康检查通过 | 新增 |
| 本地实例 | `local stop` | 确认监听进程是 `alcor` 后发送 `SIGTERM`，最多等待 15 秒；端口被其他程序占用时拒绝停止 | 新增 |
| 本地实例 | `local restart [--no-build]` | 先构建，再停止旧进程并启动新进程 | 新增 |
| 本地实例 | `local status` | 显示配置文件、日志文件、进程与版本信息；端口被其他程序占用时如实报告 | 新增 |
| 本地实例 | `local logs` | 跟踪日志文件 | 新增 |
| 其他 | `help [命令]` | 显示全部命令或单个命令的详细说明 | 新增 |

## 脚本约定

- 文件为仓库根目录的 `manager`，Git 模式为 `100755`，解释器是 `#!/usr/bin/env bash`，开头 `set -euo pipefail`。
- 只使用 bash 3.2 已有的语法，保证 macOS 自带的 bash 可以运行。
- 退出码：成功为 0，命令执行失败为 1，用法错误（未知命令、多余参数）为 2。
- 可用环境变量覆盖默认值，与原 Makefile 一致：
  - `VERSION`、`COMMIT`、`BUILD_TIME`：`build` 的版本信息。
  - `GOLANGCI_LINT`：设置后用它代替默认的 `go run ...@v2.15.0`。
  - `GOVULNCHECK`：设置后用它代替默认的 `go run ...@latest`。
  - `LOCAL_ENV`（默认 `data/local-instance.env`）、`LOCAL_HOST`（`127.0.0.1`）、`LOCAL_PORT`（`18137`）、`LOCAL_LOG`（`/tmp/alcor-serve-18137.log`）：本地实例参数。
- `go run pkg@version` 不沿用主模块的工具链，`lint` 与 `vulncheck` 继续用 `GOTOOLCHAIN=$(go env GOVERSION)` 显式指定。

## 本地实例管理

- 配置来自 `LOCAL_ENV`，格式为 `KEY='value'`，启动时由 `/bin/sh` 加载后 `exec ./bin/alcor serve`。
- 新进程通过 `env -i` 只带 `HOME`、`USER`、`LOGNAME`、`PATH`、`TMPDIR`、`LANG`、`TERM`，不继承启动 shell 的其它环境变量；工作目录是仓库根，标准输出与错误追加到 `LOCAL_LOG`，标准输入为 `/dev/null`。进程在子 shell 中后台启动，由 launchd 接管，不随调用它的 shell 退出。
- 进程查找按监听端口进行：`lsof -nP -iTCP:$LOCAL_PORT -sTCP:LISTEN -t`，不依赖 pid 文件。
- 停止前用 `ps -o comm=` 确认该进程是 `alcor`。端口被其他程序占用时，`local stop` 与 `local restart` 报错退出，不发送信号；`local start` 直接拒绝启动。
- `local restart` 的顺序是：检查配置文件存在，构建，停止旧进程，启动新进程。构建失败或配置缺失时旧进程保持运行。
- `local start` 在端口已被占用、`bin/alcor` 不存在或配置文件缺失时直接报错退出。

## 引用迁移

| 位置 | 修改 |
| --- | --- |
| `Makefile` | 删除 |
| `.github/workflows/ci.yml` | `make test-web` 改为 `./manager test-web` |
| `README.md` | 全部 `make ...` 改为 `./manager ...`，新增「本地实例」一节 |
| `AGENTS.md` | 新增「本地改动生效」一节 |
| `specs/README.md` | 登记 0020；待排期改进表中两处指向 Makefile 的证据改为新入口 |
| `web/src/vocab-shelf.tsx`、`web/src/textbooks.tsx` | 界面提示中的 `make vendor-datasets` 改为 `./manager vendor-datasets` |
| `server/internal/modules/textbook/fetcher.go` | 两处报错文案中的 `make vendor-datasets` 改为 `./manager vendor-datasets` |
| `server/internal/modules/english1000h/service.go` | `VendorHint` 改为 `./manager vendor-datasets`，前端原样展示该值 |
| `server/internal/webui/webui.go` | 注释与“前端尚未构建”提示页中的 `make build`、`make dev-web` 改为 `./manager ...` |
| `server/internal/config/config.go` | 注释中的 `make dev-server` 改为 `./manager dev-server` |

文案修改不改变任何接口字段与状态码，`api/openapi.yaml` 与生成的 `schema.d.ts` 不受影响。

## 回滚

整体回退本任务的提交即可恢复 Makefile 与全部引用。本地实例的配置文件 `data/local-instance.env` 不入库，回滚不影响运行中的实例。
