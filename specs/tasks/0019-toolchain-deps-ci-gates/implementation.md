# 0019 实现记录

## 进度总览

- [x] Checkpoint 1：规格建立
- [x] Checkpoint 2：Go 工具链升级与 vet 修复
- [x] Checkpoint 3：依赖升级
- [x] Checkpoint 3b：Docker 镜像内固定 pnpm 版本（实施中新增）
- [x] Checkpoint 4：lint 配置与存量清理
- [x] Checkpoint 5：CI 门禁补齐
- [x] Checkpoint 6：验证归档

## 检查点日志

### Checkpoint 1 (`720bd13`)

- 创建任务目录的六个规格文档；在 `specs/README.md` 登记任务并新增「待排期改进」。
- 用户确认实施计划后，把状态更新为 `agreed`，并在 `plan.md` 记录确认与三项决定。

### Checkpoint 2 (`f3e0830`)

- `server/go.mod`：`go` 声明升到 1.27.0，新增 `toolchain go1.27.4`；本机 `go` 命令经 `GOTOOLCHAIN=auto` 自动切换到 go1.27.4。
- `modules/language/remote_import.go:105`、`modules/textbook/fetcher.go:105`、`:139`：去掉 `WithMessage` 里的 `fmt.Sprintf`，改为直接传入格式串与参数，错误文案不变。
- `Dockerfile`：构建镜像改为 `golang:1.27-alpine`。
- `.github/workflows/ci.yml`：`actions/setup-go` 升到 v7，改用 `go-version: '1.27'` 与 `check-latest: true`。
- `README.md`：本地开发的 Go 版本要求改为 1.27。
- 验证通过：`go vet ./...`、`go test -race ./...`（17 个包）、`actionlint`。
- 状态更新为 `in_progress`。

### Checkpoint 3 (`7ed8b86`)

- 按预演确定的目标版本逐个执行 `go get`，再显式钉住 `github.com/quic-go/quic-go@v0.59.1`，最后 `go mod tidy`。`server/go.mod` 与 `design.md` 的目标版本表一致。
- `wazero`、`golang.org/x/text`、`gopkg.in/yaml.v3` 整理后标为直接依赖，代码本来就直接引用它们。
- 验证通过：`go test -race ./...`（17 个包）；govulncheck 报告 0 个可达漏洞；`make build` 产物 `./bin/alcor version` 输出 `go1.27.4`。
- 发现并记录：`go run pkg@version` 不会沿用主模块的工具链。直接运行 govulncheck 会被编译成 go1.26 版本，无法分析 go1.27 的包，报 `package requires newer Go version go1.27`。加上 `GOTOOLCHAIN=$(go env GOVERSION)` 后正常，`Makefile` 的 `vulncheck` 目标需要带这个设置。
- `docker build` 在 web 阶段失败，原因是镜像内 pnpm 未固定版本，与本检查点的改动无关，修复见 Checkpoint 3b。

### Checkpoint 3b (`92e008a`)

- `Dockerfile`：`corepack enable` 之后增加 `corepack install -g pnpm@10.10.0`，与 CI 的 `pnpm/action-setup`、README 声明的 pnpm 10 保持一致。
- 修复前 `docker build .` 在 web 阶段失败：corepack 取到最新的 pnpm 12.26.0，`pnpm install --frozen-lockfile` 报 `ERR_PNPM_IGNORED_BUILDS`。
- 修复后 `docker build .` 通过（105s），`docker run --rm alcor-learn:0019-verify version` 输出 `go1.27.4`。
- 环境说明：本机 Docker 配置的镜像源对 Docker Hub 返回 403，三个基础镜像分别从 `public.ecr.aws/docker/library` 与 `gcr.io` 拉取后打上官方标签使用。构建上下文因没有 `.dockerignore` 含 `data/` 与 `web/node_modules`，BuildKit 只传输了被 `COPY` 引用的部分。

### Checkpoint 4 (`8a5e49f`)

- 新增 `.golangci.yml`：golangci-lint v2，默认 linter 加 gofmt，启用 `std-error-handling` 预设。
- `Makefile`：新增 `lint` 目标，以及 `GOFMT`、`GOLANGCI_LINT` 变量。golangci-lint 通过 `go run` 固定为 v2.15.0，并用 `GOTOOLCHAIN` 显式指定模块工具链；gofmt 取自同一工具链。
- `go fmt ./...` 格式化 7 个文件，共 56 行，均为对齐调整。
- 清理 18 个非格式问题，位置见 `design.md`「lint 配置与基线」：
  - errcheck 2 处：`app/app.go` 关闭时记录后台任务的错误；`plugins/runtime.go` 的 `dealloc.Call` 改为延迟函数并在失败时记录警告。
  - staticcheck 14 处：6 处 `WriteString(fmt.Sprintf(...))` 改为 `fmt.Fprintf`；4 处逐字段赋值改为类型转换；2 处选择器去掉内嵌字段 `Dialector`；`plugins/registry.go` 的条件提取为命名变量 `insecureScheme`；`speech` 包的错误变量改名为 `errUnavailable`，共 4 个文件 16 处。
  - ineffassign 1 处：删除 `textbook/catalog.go` 的无效赋值。
  - unused 1 处：删除 `content/http.go` 的 `portOrDefault` 及不再使用的 `strconv` 导入。
- 偏差：QF1001 第一次按字面改写后仍被报告，改为先命名再判断的写法后通过。
- 验证通过：`make lint`（`go vet`、`gofmt -l` 无输出、golangci-lint 报告 `0 issues.`）；`go test ./...`（17 个包）。

### Checkpoint 5 (`f1bf985`)

- `.github/workflows/ci.yml`：新增三个步骤，其余不变。`make test-web` 运行前端测试；`golangci/golangci-lint-action@v9` 使用 v2.15.0，工作目录为 `server`；`golang/govulncheck-action@v1` 使用 Go 1.27，扫描 `server`。
- `Makefile`：新增 `test-web` 与 `vulncheck` 目标，`test` 改为调用 `test-web`，行为不变；新增 `GOVULNCHECK` 变量。
- `README.md`：「本地开发」补充 `make lint`、`make vulncheck` 与工具链自动切换的说明。
- 验证通过：`actionlint`；`make test`（17s，Go 17 个包，前端 9 组共 42 个用例）；`make lint`（`0 issues.`）；`make vulncheck`（可达漏洞数为 0）。

### Checkpoint 6

- 用最终代码重新执行 `make build`，并在现有数据库的副本上完成启动冒烟，副本随后删除。
- 最终复验通过：`go vet`、`go test -race ./...`、`make test`、`make lint`、`make vulncheck`、`actionlint`。
- 写入 `verification.md`，把任务状态置为 `verified`，并更新 `specs/README.md`。

## 后续操作（2026-12-07）

- 用户要求本地改动提交后直接重启本地实例，使改动生效。
- 重新执行 `make build`（`commit 1eec264`，go1.27.4）。先在 `127.0.0.1:18138` 用同一份配置预检通过，再停止旧进程 PID 40838（`31a3514`，go1.22.3，建于 2026-12-03），在同一地址 `127.0.0.1:18137` 启动新进程 PID 90587。
- 重启后 `/healthz` 返回 200，`/api/v1/version` 报告 `commit 1eec264` 与 `go1.27.4`，日志继续写入 `/tmp/alcor-serve-18137.log`。
- 本地实例的 5 个 `ALCOR_*` 变量此前只存在于旧进程的环境中，现已导出到 `data/local-instance.env`（权限 0600，`data/` 已被 `.gitignore` 忽略），之后重启都从该文件读取。新进程只带 `HOME`、`PATH` 等必要变量，不再继承启动 shell 的其它环境变量。

## 实施前预演

2026-12-05 在 `/tmp` 的仓库副本上做了一次升级预演，没有改动仓库文件，副本已在预演后删除。

| 步骤 | 结果 |
| --- | --- |
| Go 1.27.4 工具链，`go.mod` 与依赖不变 | 编译、`go vet`、`go test` 全部通过 |
| `go.mod` 声明改为 `go 1.27.0`，依赖不变 | `go vet` 与 `go test` 失败，原因是 3 处 `WithMessage(fmt.Sprintf(...))` |
| 依赖升到目标版本 | 编译通过；除被 vet 阻断的 `language`、`textbook` 包外测试全部通过 |
| 修复 3 处 `WithMessage`，加 `toolchain go1.27.4`，钉 `quic-go v0.59.1` | `go vet`、`go test`、`go test -race` 全部通过；govulncheck 报告 0 个可达漏洞 |
| golangci-lint v2.15.0，默认 linter 加 gofmt | 61 个问题；启用 `std-error-handling` 预设后剩 25 个 |

预演带来的本机副作用：Go 模块缓存中多出了 go1.27.4 工具链、升级后的依赖模块和 golangci-lint 的构建依赖。仓库文件、Go 安装和 shell 配置都没有变化。
