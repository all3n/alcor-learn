# 0019 实现记录

## 进度总览

- [x] Checkpoint 1：规格建立
- [ ] Checkpoint 2：Go 工具链升级与 vet 修复
- [ ] Checkpoint 3：依赖升级
- [ ] Checkpoint 4：lint 配置与存量清理
- [ ] Checkpoint 5：CI 门禁补齐
- [ ] Checkpoint 6：验证归档

## 检查点日志

### Checkpoint 1

- 创建任务目录的六个规格文档；在 `specs/README.md` 登记任务并新增「待排期改进」。
- 用户确认实施计划后，把状态更新为 `agreed`，并在 `plan.md` 记录确认与三项决定。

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
