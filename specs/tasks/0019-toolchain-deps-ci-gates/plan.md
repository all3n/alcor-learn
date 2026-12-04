# 0019 实施计划与确认

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-05
- 确认范围：升级 Go 工具链到 1.27、升级后端依赖并清除可达漏洞、启用 golangci-lint v2（含 `std-error-handling` 预设）并清理 25 个存量问题、CI 增加前端测试与 govulncheck；验证过程执行 `make build` 与 `docker build`。
- 依据：用户 2026-12-05 回复“确认”。
- 范围变化：本机工具不重装。`make lint` 与 `make vulncheck` 改为通过 `go run` 运行固定版本，不覆盖 `~/go/bin` 中的已有工具。验证 `docker build` 时发现镜像内 pnpm 未固定版本导致构建失败，新增 Checkpoint 3b 修复 `Dockerfile`。

## 决定记录

1. **lint 规则口径**：采用 `std-error-handling` 预设并清理 25 个问题，即计划中的默认建议。备选的完全不排除方案需要清理 61 个问题，未采用。
2. **本机工具重装**：用户整体回复“确认”，未单独选择。按不改动本机工具的方式执行，`~/go/bin` 中基于 Go 1.22 的旧版本保持原样，升级后不能直接用于本项目。
3. **构建与镜像**：验证过程执行 `make build` 与 `docker build`。

## 实施阶段与提交检查点

1. **Checkpoint 1 — 规格建立**
   - 文件：`specs/tasks/0019-toolchain-deps-ci-gates/*`、`specs/README.md`。
   - 验证：任务目录六个文档齐全，`specs/README.md` 任务表与目录一致。
   - 提交：`docs(spec): draft toolchain upgrade and CI gates task`。
2. **Checkpoint 2 — Go 工具链升级与 vet 修复**
   - 文件：`server/go.mod`、`server/internal/modules/language/remote_import.go`、`server/internal/modules/textbook/fetcher.go`、`Dockerfile`、`.github/workflows/ci.yml`（仅 `actions/setup-go`）、`README.md`。
   - 验证：`cd server && go vet ./... && go test -race ./...`；`actionlint .github/workflows/ci.yml`。
   - 提交：`build(go): upgrade toolchain to Go 1.27`。
3. **Checkpoint 3 — 依赖升级**
   - 文件：`server/go.mod`、`server/go.sum`。
   - 验证：`cd server && go test -race ./...`；`govulncheck ./...` 可达漏洞数为 0；`make build` 与 `./bin/alcor version`；`docker build`。
   - 提交：`build(deps): upgrade Go dependencies and pin quic-go security fix`。
   - **Checkpoint 3b（实施中新增）— Docker 镜像内固定 pnpm 版本**
     - 背景：验证 `docker build` 时发现 `Dockerfile` 只执行 `corepack enable`，镜像内取到最新的 pnpm 12.26.0，与 CI 和本机使用的 10.10.0 不一致，`pnpm install` 以 `ERR_PNPM_IGNORED_BUILDS` 失败。该问题在本任务之前已存在，CI 不构建镜像所以没有暴露。
     - 文件：`Dockerfile`。
     - 验证：`docker build .` 成功。
     - 提交：`fix(docker): pin pnpm version in image build`。
4. **Checkpoint 4 — lint 配置与存量清理**
   - 文件：`.golangci.yml`、`Makefile`（`lint` 目标）、`design.md`「lint 配置与基线」列出的 Go 文件。
   - 验证：`cd server && gofmt -l .` 无输出；`golangci-lint run ./...` 无问题；`go test ./...`。
   - 提交：`chore(lint): add golangci-lint config and fix existing findings`。
5. **Checkpoint 5 — CI 门禁补齐**
   - 文件：`.github/workflows/ci.yml`、`Makefile`（`test-web`、`vulncheck`，`test` 改为调用 `test-web`）、`README.md`（本地命令说明）。
   - 验证：`actionlint .github/workflows/ci.yml`；`make test`、`make lint`、`make vulncheck`。
   - 提交：`ci: run web tests, lint and vulnerability scan`。
6. **Checkpoint 6 — 验证归档**
   - 文件：`specs/tasks/0019-toolchain-deps-ci-gates/{README,implementation,verification}.md`、`specs/README.md`。
   - 验证：`git status --short` 干净。
   - 提交：`docs(spec): record toolchain upgrade and CI gate verification`。
