# 0020 实施计划与确认

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-07
- 确认范围：删除 `Makefile`，改为带子命令与 help 的 `./manager` 管理脚本；原目标迁移为同名子命令，加入本地实例管理与 `check`；同步迁移仓库中对 `make ...` 的活跃引用。
- 依据：用户 2026-12-07 明确指示“去掉 makefile 改成一个管理脚本方式，包含各个子命令和 help，以 `./manager xxx` 方式调用”。该指示已授权按此方案实施，以下细节按现有约定推断并记为假设。
- 范围变化：无。

## 记为假设的细节

1. 脚本使用 bash，放在仓库根目录并以 `./manager` 调用，与现有 `scripts/*.sh` 一样是 shell 脚本。
2. 子命令沿用原 Makefile 目标名，保证已有习惯和文档可以平滑迁移。
3. 新增 `check` 与 `local` 子命令组：`check` 把 CI 的检查步骤收拢为一条本地命令；`local` 承载用户要求的“提交后重启生效”，`local restart` 默认先构建。
4. 历史任务目录中的 `make ...` 记录不改写；`AGENTS.md` 增加“本地改动提交后执行 `./manager local restart`”的约定，使该要求对后续会话持续有效。

## 实施阶段与提交检查点

1. **Checkpoint 1 — 规格建立**
   - 文件：`specs/tasks/0020-manager-script/*`、`specs/README.md`（登记任务）。
   - 验证：六个文档齐全，相对链接可解析。
   - 提交：`docs(spec): define manager script task`。
2. **Checkpoint 2 — 脚本实现与引用迁移**
   - 文件：`manager`（新增）、`Makefile`（删除）、`.github/workflows/ci.yml`、`README.md`、`AGENTS.md`、`specs/README.md`、`web/src/vocab-shelf.tsx`、`web/src/textbooks.tsx`、`server/internal/webui/webui.go`、`server/internal/config/config.go`、`server/internal/modules/textbook/fetcher.go`、`server/internal/modules/english1000h/service.go`。
   - 验证：`bash -n manager`、`/bin/bash -n manager`、`shellcheck manager`；`./manager`、`./manager help`、`./manager help local`、未知命令退出码；`./manager test`、`./manager lint`、`./manager vulncheck`、`./manager check`、`./manager build`；`actionlint .github/workflows/ci.yml`；除历史任务目录外没有残留的 `make ...` 引用。
   - 提交：`chore(scripts): replace Makefile with manager script`。
3. **Checkpoint 3 — 验证、重启本地实例与归档**
   - 操作：执行 `./manager local status` 与 `./manager local restart`，确认 `/api/v1/version` 报告新提交。
   - 文件：`specs/tasks/0020-manager-script/{README,implementation,verification}.md`、`specs/README.md`。
   - 验证：`git status --short` 干净。
   - 提交：`docs(spec): record manager script verification`。
