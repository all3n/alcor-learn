# 0020 实现记录

## 进度总览

- [x] Checkpoint 1：规格建立
- [x] Checkpoint 2：脚本实现与引用迁移
- [x] Checkpoint 3：验证、重启本地实例与归档

## 检查点日志

### Checkpoint 1 (`64fb87e`)

- 创建任务目录的六个规格文档；在 `specs/README.md` 登记任务。
- 用户在原始请求中已明确授权按此方案实施，确认记录写入 `plan.md`，状态为 `agreed`。

### Checkpoint 2 (`d7b8fdd`)

- 新增仓库根目录的 `manager`，Git 模式 `100755`，`#!/usr/bin/env bash`，`set -euo pipefail`，只使用 bash 3.2 已有的语法。子命令与 `design.md`「命令一览」一致。
- 删除 `Makefile`。原 11 个目标的命令、顺序和环境变量覆盖逐项对照后保持一致；`dev-server`、`deploy`、`vendor-datasets` 改为 `exec` 转调，行为等价。
- 引用迁移：
  - `.github/workflows/ci.yml`：`make test-web` 改为 `./manager test-web`。
  - `README.md`：全部 `make ...` 改为 `./manager ...`，新增「本地实例」一节。
  - `AGENTS.md`：新增「Local changes take effect after commits」一节，记录“本地改动提交后执行 `./manager local restart`”的约定，并说明开发命令统一为 `./manager`。
  - `specs/README.md`：待排期改进表中两处指向 Makefile 的证据改为 `manager:10` 与 `manager:179`；README 新增一节后「规格与契约」的行号顺延，同一行的 `README.md:182` 更正为 `README.md:201`。
  - 前端 `vocab-shelf.tsx`、`textbooks.tsx` 的界面提示，后端 `fetcher.go` 两处报错文案、`english1000h/service.go` 的 `VendorHint`、`webui.go` 的注释与提示页、`config.go` 的注释。
- 实施中的发现与偏差：
  1. 变量名后紧跟全角标点时（如 `$LOCAL_PORT）`），本机 bash 5.2.26 在 `en_US.UTF-8` 下把标点的首字节并入变量名，`set -u` 报 `unbound variable`；bash 3.2 在 `LC_ALL=C` 下没有这个问题。所有紧跟中文或全角字符的变量统一改为 `${VAR}` 写法，并用脚本确认没有残留。
  2. `local stop` 原设计为向监听端口的进程直接发送 `SIGTERM`。实施时增加一步：先用 `ps -o comm=` 确认进程是 `alcor`，否则报错退出，避免误停占用同一端口的其他程序。`design.md` 已同步。
  3. 循环计数改用 `for ((...))`，`sh -c` 内层的 `"$1"` 加 shellcheck 例外说明，使 `shellcheck manager` 无告警。
- 验证结果见 `verification.md`。
- 状态更新为 `in_progress`。

### Checkpoint 3

- 按“本地改动提交后直接重启生效”的约定，用新脚本执行 `./manager local restart`：先构建（13s 内完成），再停止旧进程 PID 90587（`1eec264`），启动新进程 PID 18575。旧进程收到 `SIGTERM` 后记录 `shutting down` 并退出。
- 重启后 `/healthz` 返回 200，`/api/v1/version` 报告 `commit d7b8fdd` 与 `go1.27.4`。新进程的父进程为 1，命令为 `./bin/alcor serve`，监听 `127.0.0.1:18137`，日志继续写入 `/tmp/alcor-serve-18137.log`。
- 新进程的环境变量只有 5 个 `ALCOR_*` 与 `HOME`、`PATH` 等基础变量；只核对了变量名，没有读取值。
- 冒烟：`/` 与 `/textbooks` 返回 200，`/api/v1/no-such-endpoint` 返回 404 JSON；嵌入的前端资源中含新提示文案的文件 2 个、旧文案 0 个，并通过 HTTP 实际取回确认；重启前后的日志没有错误或告警。
- 写入 `verification.md`，状态置为 `verified`，并更新 `specs/README.md`。本检查点的提交只改文档，按约定不需要再次重启。
