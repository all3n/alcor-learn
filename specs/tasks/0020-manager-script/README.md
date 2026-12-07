# 0020 用 ./manager 管理脚本替换 Makefile

| 字段 | 内容 |
| --- | --- |
| 状态 | `in_progress` |
| 创建日期 | 2026-12-07 |
| 最后更新 | 2026-12-07 |
| 负责人 | ZCode |
| 类型 | 开发工具链 / 管理脚本 / 引用迁移 |

## 任务摘要

删除仓库根目录的 `Makefile`，改为可执行的 `./manager` 管理脚本。原 Makefile 的全部目标迁移为同名子命令，行为不变；新增 `check`、`help` 以及 `local` 子命令组，用于管理本地运行实例的启动、停止、重启、状态与日志。同步更新 CI、README、`AGENTS.md`、`specs/README.md` 以及前后端提示文案中对 `make ...` 的引用，历史任务目录中的记录保持原样。

## 文档索引

- [需求与验收](requirements.md)
- [模块与接口设计](design.md)
- [实施计划与确认](plan.md)
- [实现记录](implementation.md)
- [验证记录](verification.md)
