# 0020 验证记录

## 实施前基线（2026-12-07）

| 项目 | 状态 |
| --- | --- |
| `Makefile` | 11 个目标，Git 模式 `100644` |
| 本地实例 | PID 90587，监听 `127.0.0.1:18137`，版本 `1eec264`（go1.27.4） |
| 可用工具 | `shellcheck`、系统 `/bin/bash` 3.2.57、Homebrew `bash` 5.2.26、`actionlint` |

## 验证计划

按 `plan.md` 的检查点执行，下表命令在对应检查点完成后运行，结果记入「验证结果」。

| 检查点 | 命令 | 通过标准 |
| --- | --- | --- |
| 2 | `bash -n manager`、`/bin/bash -n manager`、`shellcheck manager` | 无输出 |
| 2 | `./manager`、`./manager help`、`./manager help <命令>`、未知命令与多余参数 | 帮助输出完整；用法错误退出码为 2 |
| 2 | `./manager test`、`./manager lint`、`./manager vulncheck`、`./manager check`、`./manager build` | 全部通过，结果与原 Makefile 目标一致 |
| 2 | `/bin/bash manager <命令>`（bash 3.2） | 主要命令可用 |
| 2 | `actionlint .github/workflows/ci.yml` | 无输出 |
| 2 | 全仓搜索 `make ...` 与 `Makefile` | 除 `specs/tasks/` 历史目录外没有残留 |
| 3 | `./manager local status`、`./manager local restart` | 重启后 `/api/v1/version` 报告新的提交号 |

## 验证结果

| 检查点 | 命令 | 结果 |
| --- | --- | --- |
| 1 | 文档齐全性与相对链接检查 | 六个文档齐全，相对链接全部可解析 |
| 2 | `bash -n manager`、`/bin/bash -n manager` | 通过（Homebrew bash 5.2.26、系统 bash 3.2.57） |
| 2 | `shellcheck manager` | 无输出，通过 |
| 2 | `./manager`、`./manager help`、`./manager -h`、`./manager --help`、`./manager help local`、`help lint`、`help build`、`help test` | 输出帮助，退出码 0 |
| 2 | 用法错误：未知命令、`help foo`、`help a b`、`test extra`、`lint extra`、`local` 缺子命令、`local foo`、`local status extra`、`local logs extra`、`local restart --bogus`、`local restart --no-build x`、`build a b` | 共 12 种，均提示用法并以退出码 2 结束 |
| 2 | `/bin/bash manager help`、`help local`、`help lint`（`LC_ALL=C` 与 `en_US.UTF-8`） | 均输出帮助，退出码 0 |
| 2 | `./manager check` | 通过，31s；`gen` 未改动 `schema.d.ts`，前端 9 组 42 个用例，golangci-lint 报告 `0 issues.`，Go 17 个包，可达漏洞数为 0 |
| 2 | `./manager test` | 通过，11s；Go 17 个包，前端 42 个用例 |
| 2 | `./manager build` 与 `./bin/alcor version` | 通过，11s；输出 `alcor dev (commit 64fb87e, …, go1.27.4)`，二进制 55MB |
| 2 | `./manager build v0.1.0`、`VERSION=env-ver ./manager build`、`COMMIT=abc123 BUILD_TIME=… ./manager build` | 分别输出 `alcor v0.1.0`、`alcor env-ver`、`alcor dev (commit abc123, built 2020-01-01T00:00:00Z, …)` |
| 2 | `/bin/bash manager test` | 通过，17s；Go 17 个包，前端 42 个用例 |
| 2 | `/bin/bash manager lint` | 通过；`0 issues.` |
| 2 | `/bin/bash manager vulncheck` | 通过；`Your code is affected by 0 vulnerabilities.` |
| 2 | `/bin/bash manager build` | 通过，11s；输出 `alcor dev (commit 64fb87e, …, go1.27.4)` |
| 2 | `/bin/bash manager local status` | 退出码 0，报告 PID 90587 与 `commit 1eec264` |
| 2 | `local` 失败路径：端口被占用时 `local start`；配置文件缺失时 `local restart`（默认构建与 `--no-build`） | 均退出码 1；`restart` 在停止旧进程之前退出 |
| 2 | `local stop`、`local status`（未监听的端口） | 退出码 0，报告“未运行” |
| 2 | 端口被其他程序占用（用 node 监听 18199）：`local stop`、`local restart --no-build`、`local status`、`local start` | `stop` 与 `restart` 退出码 1 且未发送信号，测试进程仍在运行；`status` 报告“端口被非 alcor 进程占用”；`start` 拒绝启动。bash 3.2 下结果相同 |
| 2 | `check` 的契约漂移拦截：临时修改 `api/openapi.yaml` 后运行 `./manager check` | 退出码 1，1s 内停止，没有继续执行后续检查；恢复后 `api/openapi.yaml` 与 `schema.d.ts` 均无差异 |
| 2 | `actionlint .github/workflows/ci.yml` | 无输出，通过 |
| 2 | 残留引用检查：全仓搜索 `make <目标>` 与 `Makefile` | 除 `specs/tasks/` 历史目录外，只剩 README 与 `AGENTS.md` 中“仓库不提供 Makefile”的说明 |
| 2 | 验证期间旧实例不受影响 | 全程 `/healthz` 返回 200，PID 90587 持续运行 |
| 3 | `./manager local status`、`./manager local restart` | 待执行 |

## 残余风险与说明

待 Checkpoint 3 完成后填写。
