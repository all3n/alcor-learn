# 0020 需求与验收标准

## 背景

- 仓库根目录的 `Makefile` 提供 11 个目标：`gen`、`test`、`test-web`、`lint`、`vulncheck`、`build`、`clean`、`dev-server`、`dev-web`、`deploy`、`vendor-datasets`，没有统一的帮助入口，只能逐个阅读 Makefile 才能知道有哪些命令。
- 本地运行实例监听 `127.0.0.1:18137`，运行配置在 `data/local-instance.env`（不入库）。此前的启动与重启依赖一串手工命令，用户要求本地改动提交后直接重新构建并重启，使改动生效。
- 仓库里对 `make ...` 的活跃引用分布在 CI 工作流、README、`specs/README.md`、前端两处界面提示、后端三处提示文案与两处注释中。删除 Makefile 后这些引用必须同步迁移。

## 目标

1. **管理脚本**：新增仓库根目录的可执行脚本 `./manager`，通过 `./manager <命令>` 调用，自带 help。
2. **目标迁移**：原 Makefile 的 11 个目标全部成为同名子命令，行为与原目标一致。
3. **新增命令**：
   - `./manager check`：在本地一次执行 CI 同款检查。
   - `./manager local start|stop|restart|status|logs`：管理本地运行实例；`local restart` 默认先构建再重启。
   - `./manager help [命令]`、`./manager`、`./manager --help`：显示全部命令或单个命令的详细说明。
4. **引用迁移**：删除 `Makefile`，把所有活跃引用改为 `./manager ...`；在 `AGENTS.md` 中记录“本地改动提交后执行 `./manager local restart`”的约定。

## 非目标

- 不修改 `scripts/deploy.sh` 与 `scripts/sync-vendor-datasets.sh` 的内容，`./manager deploy` 与 `./manager vendor-datasets` 直接转调它们。
- 不修改历史任务目录（`specs/tasks/0001` 至 `0019`）中对 `make ...` 的记录。
- 不改变各命令的既有行为：`./manager test` 与原 `make test` 一样先执行 `gen`。
- 不支持 Windows。

## 验收标准

1. `./manager` 不带参数、`./manager help`、`./manager help <命令>` 均能输出帮助；未知命令或多余参数以退出码 2 结束并提示用法。
2. `./manager test`、`./manager lint`、`./manager vulncheck`、`./manager check`、`./manager build` 全部通过，结果与原 Makefile 目标一致。
3. `./manager local status` 能显示本地实例状态；`./manager local restart` 重新构建并重启后，`/api/v1/version` 报告新的提交号。
4. `shellcheck manager` 无告警；脚本在 macOS 自带的 bash 3.2 下语法与主要命令可用。
5. `.github/workflows/ci.yml` 通过 `actionlint`；除历史任务目录外，仓库中不再有指向 Makefile 的 `make ...` 引用。
