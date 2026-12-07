# 0019 验证记录

## 升级前基线（2026-12-05）

| 检查 | 结果 |
| --- | --- |
| `go version` | go1.22.3 darwin/arm64 |
| `cd server && go test ./...` | 17 个有测试的包全部通过，`internal/app` 5.1s |
| `cd server && go test -race ./...` | 通过，无数据竞争告警 |
| `cd server && govulncheck ./...` | 57 个可达漏洞：标准库相关 52 条、依赖相关 13 条 |
| `cd server && gofmt -l .` | 7 个文件未格式化 |
| `golangci-lint v1.61.0 run ./...` | 6 个问题（errcheck 1、unused 1、govet printf 3、ineffassign 1） |
| `golangci-lint v2.15.0`（预演，启用 `std-error-handling`） | 25 个问题 |
| `make test` 的前端部分 | 9 组 `node --test` 与 `tsc --noEmit` 全部通过 |

## 验证计划

按 `plan.md` 的检查点执行，下表命令在对应检查点完成后运行，结果记入「验证结果」。

| 检查点 | 命令 | 通过标准 |
| --- | --- | --- |
| 2 | `cd server && go vet ./... && go test -race ./...` | 全部通过 |
| 2 | `actionlint .github/workflows/ci.yml` | 无输出 |
| 3 | `cd server && govulncheck ./...` | 可达漏洞数为 0 |
| 3 | `make build && ./bin/alcor version` | 正常输出版本信息 |
| 3 | `docker build .` | 镜像构建成功 |
| 4 | `cd server && gofmt -l .` | 无输出 |
| 4 | `cd server && golangci-lint run ./...` | 无问题 |
| 5 | `make test`、`make lint`、`make vulncheck` | 全部通过 |

## 验证结果

| 检查点 | 命令 | 结果 |
| --- | --- | --- |
| 1 | 文档齐全性与相对链接检查 | 六个文档齐全，相对链接全部可解析 |
| 2 | `cd server && go vet ./...` | 无输出，通过 |
| 2 | `cd server && go test -race ./... -count=1` | 17 个有测试的包全部通过，`internal/app` 47.8s |
| 2 | `actionlint .github/workflows/ci.yml` | 无输出，通过 |
| 3 | `cd server && go test -race ./... -count=1` | 17 个有测试的包全部通过，`internal/app` 47.2s |
| 3 | `cd server && GOTOOLCHAIN="$(go env GOVERSION)" go run golang.org/x/vuln/cmd/govulncheck@latest ./...` | `No vulnerabilities found`，可达漏洞数为 0（升级前 57 个） |
| 3 | `make build && ./bin/alcor version` | 通过，21s；输出 `alcor dev (commit f3e0830, …, go1.27.4)`，二进制 55MB |
| 3 | `docker build .` | 失败于 web 阶段：镜像内 corepack 取到 pnpm 12.26.0，`ERR_PNPM_IGNORED_BUILDS`；与本检查点改动无关，见 Checkpoint 3b |
| 3b | `docker build -t alcor-learn:0019-verify .` | 通过，105s；基础镜像为 `golang:1.27-alpine`、`node:24-alpine`、distroless |
| 3b | `docker run --rm alcor-learn:0019-verify version` | 输出 `alcor dev (commit none, built unknown, go1.27.4)` |
| 4 | `cd server && gofmt -l .` | 无输出（清理前 7 个文件） |
| 4 | `make lint` | 通过；golangci-lint v2.15.0 报告 `0 issues.`（清理前 25 个） |
| 4 | `cd server && go test ./... -count=1` | 17 个有测试的包全部通过，`internal/app` 4.6s |
| 5 | `actionlint .github/workflows/ci.yml` | 无输出，通过 |
| 5 | `make test` | 通过，17s；Go 17 个包，前端 9 组共 42 个用例；`gen` 未改动 `schema.d.ts` |
| 5 | `make lint` | 通过；golangci-lint 报告 `0 issues.` |
| 5 | `make vulncheck` | 通过；可达漏洞数为 0 |
| 6 | `make build && ./bin/alcor version` | 通过；输出 `alcor dev (commit f1bf985, …, go1.27.4)` |
| 6 | 数据库副本冒烟：`migrate status`，release 模式 `serve` | 11 个迁移全部显示 `applied`；`/healthz` 返回 200，`/api/v1/version` 报告 go1.27.4；服务正常关闭 |
| 6 | 最终复验（`f1bf985`）：`cd server && go vet ./... && go test -race ./...` | 17 个包全部通过，无数据竞争告警 |
| 6 | 最终复验：`make test` | 通过；Go 17 个包，前端 42 个用例全部通过 |
| 6 | 最终复验：`make lint` | 通过；`0 issues.` |
| 6 | 最终复验：`make vulncheck` | 通过；`Your code is affected by 0 vulnerabilities.` |
| 6 | 最终复验：`actionlint .github/workflows/ci.yml` | 无输出，通过 |

## 残余风险与说明

- 工作流在推送到 GitHub 之前无法真实执行。`actionlint` 通过，三个新步骤的输入取自各 action 的定义，但 `golangci-lint-action` 与 `govulncheck-action` 的实际运行结果要等首次推送后确认。
- Go 的历史 GODEBUG 默认值随 `go.mod` 声明一并切换，`encoding/json` 改由 v2 实现支撑。真实的外网 HTTPS 调用（GitHub、arXiv、RSS、LLM、TTS）不在自动化测试覆盖内。
- govulncheck 另报告 1 个被导入但代码未调用的漏洞，不计入可达漏洞。
- 本机 Docker 配置的镜像源对 Docker Hub 返回 403。验证用的基础镜像从 `public.ecr.aws/docker/library` 与 `gcr.io` 拉取，未能在本机与 Docker Hub 的摘要核对。CI 不构建镜像，`Dockerfile` 的改动只有本机这一次构建作为证据。
- 本机 `~/go/bin` 中的 golangci-lint v1.61.0 与 govulncheck v1.1.3 没有更新，不能用于本项目；`make lint` 与 `make vulncheck` 不依赖它们。
- 任务完成时没有重启运行在 `127.0.0.1:18137` 的本地实例。2026-12-07 已按用户要求重新构建并重启，见 `implementation.md`「后续操作」。
