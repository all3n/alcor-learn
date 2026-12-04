# 0019 需求与验收标准

## 背景

- 本地、`server/go.mod`、CI 与 `Dockerfile` 都固定在 Go 1.22.3，该版本线已停止维护；当前受支持的版本线是 1.27（最新 1.27.4）和 1.26（最新 1.26.11）。
- `govulncheck ./...` 报告 57 个代码可达的已知漏洞：标准库相关 52 条、依赖相关 13 条，去重后 57 个。依赖侧涉及 `golang.org/x/net v0.25.0`、`golang.org/x/text v0.21.0`、`github.com/jackc/pgx/v5 v5.5.5`、`github.com/golang-jwt/jwt/v5 v5.2.1`。
- 依赖升级被工具链卡住：gin v1.12.0、wazero v1.12.0、pgx v5.13.0 要求 Go 1.25 及以上，`x/net`、`x/crypto`、validator 的最新版要求 Go 1.26 及以上。
- CI 只运行 `go test`、前端类型检查与构建。9 组前端 `node --test` 只在本地 `make test` 时执行；没有任何 lint、格式或漏洞扫描检查。
- 格式与静态检查已有漂移：`gofmt -l` 列出 7 个文件；golangci-lint v2.15.0 在启用 `std-error-handling` 排除预设后仍报告 25 个问题。
- Go 1.24 起，对声明 `go 1.24` 及以上的模块启用“非常量格式串”vet 检查。现有 3 处 `errs.WithMessage(fmt.Sprintf(...))` 在升级 `go.mod` 声明后会直接让 `go test` 失败。

## 目标

1. **工具链**：Go 模块声明升级到 1.27，本机、CI 与 Docker 构建使用 1.27.4 或更高的 1.27.x 补丁版本。
2. **依赖**：后端直接依赖与安全相关的传递依赖升级到最新稳定版；升级后 `govulncheck ./...` 报告的可达漏洞数为 0。
3. **CI 门禁**：
   - 运行全部 9 组前端 `node --test` 测试。
   - golangci-lint（v2，默认 linter 加 gofmt）检查通过，并提交 `.golangci.yml`。
   - 运行 govulncheck，出现可达漏洞时失败。
4. **本地一致性**：新增 `make lint`、`make vulncheck`、`make test-web`，与 CI 执行同一组命令；README 的 Go 版本要求同步更新。

## 非目标

- 不新增 eslint、prettier，不引入前端组件测试框架，不升级前端依赖。
- 不升级 `actions/setup-go` 之外的 GitHub Actions，不按提交哈希固定 action。
- 不新增 Docker 镜像构建的 CI 检查，不修改部署脚本、`compose.yaml`，不新增 `.dockerignore`。
- 不修复业务缺陷，不修改 OpenAPI 契约与数据库结构。

## 验收标准

1. `cd server && go vet ./...` 与 `go test -race ./...` 在 Go 1.27.4 下全部通过。
2. `cd server && govulncheck ./...` 报告可达漏洞数为 0。
3. `cd server && gofmt -l .` 无输出，`golangci-lint run ./...` 无问题。
4. `make test`、`make lint`、`make vulncheck` 全部通过；`.github/workflows/ci.yml` 通过 `actionlint` 检查，并包含前端测试、golangci-lint、govulncheck 三个步骤。
5. `make build` 产物可执行，`./bin/alcor version` 正常输出。
