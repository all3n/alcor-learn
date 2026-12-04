# 0019 Go 工具链与依赖升级及 CI 门禁补齐

| 字段 | 内容 |
| --- | --- |
| 状态 | `in_progress` |
| 创建日期 | 2026-12-05 |
| 最后更新 | 2026-12-05 |
| 负责人 | ZCode |
| 类型 | 工具链升级 / 依赖升级 / CI 质量门禁 |

## 任务摘要

把 Go 工具链从 1.22.3 升级到当前受支持的 1.27 版本线，将后端依赖升级到最新稳定版，清除 `govulncheck` 报告的全部可达已知漏洞（当前 57 个）；同时补齐 CI 门禁，运行前端 `node --test` 测试、golangci-lint（含 gofmt）检查与 govulncheck 扫描。任务不改变任何业务行为与对外接口。

## 文档索引

- [需求与验收](requirements.md)
- [模块与接口设计](design.md)
- [实施计划与确认](plan.md)
- [实现记录](implementation.md)
- [验证记录](verification.md)
