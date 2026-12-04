# 0019 模块与接口设计

本任务不涉及业务模块与 HTTP 接口，只改动工具链、依赖清单、lint 配置、Makefile 与 CI 工作流。

## 工具链版本策略

- `server/go.mod` 声明 `go 1.27.0` 与 `toolchain go1.27.4`。`go` 行是语言版本下限；`toolchain` 行保证本机较旧的 `go` 命令通过 `GOTOOLCHAIN=auto` 自动切换到包含安全修复的补丁版本。
- CI 使用 `actions/setup-go@v7`，配置 `go-version: '1.27'` 与 `check-latest: true`，始终取最新的 1.27.x 补丁。
- `Dockerfile` 的构建镜像从 `golang:1.22-alpine` 改为 `golang:1.27-alpine`。官方 Go 镜像不会自动下载新工具链，镜像版本必须与 `go.mod` 同批升级，否则构建失败。
- Go 1.27 要求 macOS 13 及以上，当前开发机为 macOS 13（darwin 22.5.0），满足要求。
- `Dockerfile` 用 `corepack install -g pnpm@10.10.0` 固定 pnpm 版本，与 CI 的 `pnpm/action-setup` 保持一致。只执行 `corepack enable` 时会取到最新的 pnpm 12，`pnpm install` 以 `ERR_PNPM_IGNORED_BUILDS` 失败。
- `README.md`「本地开发」中的 Go 版本要求同步改为 1.27。

## 依赖升级范围与目标版本

对下列模块逐个显式指定版本执行 `go get`，最后执行 `go mod tidy`。目标版本来自 2026-12-05 在临时副本上的预演结果。

| 模块 | 当前版本 | 目标版本 | 说明 |
| --- | --- | --- | --- |
| `github.com/gin-gonic/gin` | v1.10.0 | v1.12.0 | 要求 Go 1.25 |
| `github.com/glebarez/sqlite` | v1.11.0 | v1.11.0 | 不变；传递依赖 `modernc.org/sqlite` 随之升到 v1.64.0 |
| `github.com/go-gormigrate/gormigrate/v2` | v2.1.3 | v2.1.7 | |
| `github.com/go-playground/validator/v10` | v10.20.0 | v10.30.6 | |
| `github.com/golang-jwt/jwt/v5` | v5.2.1 | v5.4.0 | 修复 GO-2025-3553 |
| `github.com/spf13/cobra` | v1.10.2 | v1.10.2 | 不变 |
| `github.com/spf13/viper` | v1.19.0 | v1.21.0 | |
| `github.com/stretchr/testify` | v1.9.0 | v1.12.1 | |
| `golang.org/x/crypto` | v0.31.0 | v0.59.0 | |
| `golang.org/x/text` | v0.21.0 | v0.44.0 | `language/importers.go` 直接引用，整理后标为直接依赖 |
| `gorm.io/driver/mysql` | v1.5.7 | v1.6.0 | |
| `gorm.io/driver/postgres` | v1.5.9 | v1.6.3 | |
| `gorm.io/gorm` | v1.25.12 | v1.31.2 | |
| `github.com/tetratelabs/wazero` | v1.9.0 | v1.12.0 | `plugins/runtime.go` 直接引用，整理后标为直接依赖 |
| `golang.org/x/net` | v0.25.0 | v0.63.0 | 传递依赖 |
| `github.com/jackc/pgx/v5` | v5.5.5 | v5.13.0 | 传递依赖 |
| `github.com/quic-go/quic-go` | 无 | v0.59.1 | gin v1.12 新引入；gin 自带的 v0.59.0 存在 GO-2026-5676，需显式钉住 |

`gopkg.in/yaml.v3` 在 `config/config.go` 中被直接引用，`go mod tidy` 后同样标为直接依赖，版本不变。

## 升级风险评估

以下结论来自各依赖的发布说明、Go 版本发布说明与预演结果。

| 变化 | 对本项目的影响 | 预演结果 |
| --- | --- | --- |
| Go 1.24 起 `printf` vet 检查拒绝非常量格式串 | 3 处 `errs.WithMessage(fmt.Sprintf(...))` 导致 `language`、`textbook` 包 `go test` 失败 | 必须修复，见下节 |
| Go 1.25 起 `go vet` 新增 `waitgroup`、`hostport` 检查 | 项目使用 `net.JoinHostPort` 拼接地址 | 未触发 |
| Go 1.27 起 `encoding/json` 改由 v2 实现支撑 | 反序列化错误文本可能变化；测试中没有断言 JSON 错误文本 | 全部测试通过 |
| Go 1.27 起 HTTP/1 响应体 `Close` 自动排空 | 影响出站请求的连接复用 | 测试通过 |
| `go.mod` 声明跨过 5 个大版本，历史 GODEBUG 兼容默认值一并切换 | `net/http`、`crypto/tls`、`crypto/x509` 的旧默认行为不再保留；出站目标均为现代 HTTPS 服务 | 测试通过，真实外网调用未覆盖 |
| gin v1.11 起把 YAML 库换成 `github.com/goccy/go-yaml` | 未发现 API 破坏 | 编译与测试通过 |
| viper v1.20 移除 HCL、Java properties、INI 编码与 slog shim | 项目只用 YAML 与 `AutomaticEnv`（`config/config.go:430`、`:458`） | 不受影响 |
| jwt v5.4.0 收紧解析：含换行的令牌视为畸形，`MapClaims` 的 `exp` 为 0 视为过期 | 项目使用自定义 claims 与 HS256 白名单 | `pkg/authn` 测试通过 |
| `modernc.org/sqlite` v1.23.1 到 v1.64.0 | 外键、WAL、`busy_timeout` 由 `database/database.go` 的连接参数设置 | 内存库测试通过；已有文件库的打开需冒烟验证 |

## vet 修复方式

`errs.WithMessage` 本身是 printf 风格的包装（`pkg/errs/errs.go:39`）。把下面 3 处的 `fmt.Sprintf` 去掉，直接传入格式串与参数，错误文案不变：

- `modules/language/remote_import.go:105`
- `modules/textbook/fetcher.go:105`
- `modules/textbook/fetcher.go:139`

两个文件中 `fmt` 仍有其它使用，导入保持不变。

## lint 配置与基线

采用 golangci-lint v2.15.0，配置文件为仓库根目录的 `.golangci.yml`：

```yaml
version: "2"
linters:
  exclusions:
    presets:
      - std-error-handling
formatters:
  enable:
    - gofmt
```

- 默认 linter 为 errcheck、govet、ineffassign、staticcheck、unused；`gofmt` 作为 formatter 启用，格式问题同样使检查失败。
- `std-error-handling` 预设沿用 v1 时代的默认排除，不把延迟调用的 `Close` 与向标准输出打印的未检查返回值算作问题。不启用该预设时 errcheck 会多报 36 处。
- 按该配置，当前代码有 25 个问题需要在 Checkpoint 4 清理：

| 规则 | 数量 | 位置与修复方式 |
| --- | --- | --- |
| errcheck | 2 | `app/app.go:280` 关闭时丢弃后台任务的错误，改为记录日志；`plugins/runtime.go:116` `dealloc.Call` 的返回值未检查，改为延迟函数中记录错误 |
| gofmt | 7 | `app/app.go`、`app/vocab_books_test.go`、`migration/migration_test.go`、`english1000h/store_test.go`、`textbook/fetcher.go`、`user/model.go`、`user/service.go`，执行 `gofmt -w` |
| ineffassign | 1 | `textbook/catalog.go:265` 的无效赋值 `edition = ""`，确认后删除 |
| staticcheck QF1012 | 6 | `english1000h/service.go:330`、`:573`，`textbook/service.go:783`、`:785`、`:793`、`:795`，`WriteString(fmt.Sprintf(...))` 改为 `fmt.Fprintf` |
| staticcheck S1016 | 4 | `knowledge/model.go:149`、`knowledge/service.go:578`、`language/model.go:363`、`language/wordbooks.go:254`，逐字段赋值的结构体字面量改为类型转换 |
| staticcheck QF1008 | 2 | `migration/migration.go:53`、`migration/m20261130_0003_user_profiles_family.go:79`，选择器中去掉内嵌字段名 `Dialector` |
| staticcheck QF1001 | 1 | `plugins/registry.go:150`，条件提取为命名变量 `insecureScheme`，按德摩根定律改写 |
| staticcheck ST1012 | 1 | `speech/provider.go:18` 的错误变量 `unavailable` 改名为 `errUnavailable`，同步修改 `speech/service.go`、`speech/google.go`、`speech/youdao.go` 中的引用 |
| unused | 1 | `content/http.go:154` 的 `portOrDefault` 未被使用，删除 |

S1016 的改写只在两个类型的字段完全一致时使用类型转换，否则保留字面量并用行内 `nolint` 说明原因。所有修改不改变行为；清理后可能出现新的关联问题，以 `golangci-lint run ./...` 无输出为准。

## CI 工作流

`.github/workflows/ci.yml` 在现有步骤之间增加三项检查，其它步骤保持不变：

| 顺序 | 步骤 | 说明 |
| --- | --- | --- |
| 1 | `actions/setup-go@v7` | `go-version: '1.27'`、`check-latest: true`；`cache-dependency-path: server/go.sum` 不变 |
| 2 | 现有：安装依赖、`gen:api` 加 `git diff --exit-code` | 不变 |
| 3 | `make test-web` | 新增 Makefile 目标，集中维护 9 组前端测试，本地 `make test` 与 CI 共用 |
| 4 | `golangci/golangci-lint-action@v9` | `version: v2.15.0`、`working-directory: server` |
| 5 | 现有：`go test ./...` | 不变 |
| 6 | `golang/govulncheck-action@v1` | `go-version-input: '1.27'`、`work-dir: ./server`、`cache-dependency-path: server/go.sum` |
| 7 | 现有：类型检查、构建、二进制打包、上传产物 | 不变 |

## 本地命令

Makefile 新增三个目标：

- `test-web`：前端类型检查与 9 组 `node --test`；现有 `test` 目标改为调用它，行为不变。
- `lint`：`cd server && go vet ./...`，再用 `go.mod` 指定工具链自带的 `gofmt -l .` 确认无输出，最后执行 golangci-lint v2.15.0。
- `vulncheck`：在 `server/` 下运行 govulncheck。

golangci-lint 与 govulncheck 都通过 `go run` 使用固定版本，golangci-lint 钉在 v2.15.0，govulncheck 取最新版。这样不依赖本机安装，也不改动 `~/go/bin` 中已有的工具；需要时可用 `make lint GOLANGCI_LINT=golangci-lint` 换成本机二进制。`go run pkg@version` 不沿用主模块的工具链，所以命令中用 `GOTOOLCHAIN=$(go env GOVERSION)` 显式指定，否则工具会被旧工具链编译而无法分析 Go 1.27 的代码。本机现有的 golangci-lint v1.61.0 与 govulncheck v1.1.3 基于 Go 1.22 构建，升级后不能直接用于本项目。

## 回滚

- 各检查点相互独立，按提交逐个回退即可。回退依赖升级提交会同时恢复旧的 `go.mod` 与 `go.sum`，没有数据迁移。
- `make build` 会替换 `bin/alcor`，运行中的服务进程不受影响，也不会被重启。
- 工作流在推送到 GitHub 之前无法在本地真实执行，本地只用 `actionlint` 与同名 Makefile 目标做等价验证。
