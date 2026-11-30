# 0007 AI 导师、个人诊断报告与智能学习计划

| 字段 | 内容 |
| --- | --- |
| 状态 | `verified` |
| 创建日期 | 2026-11-30 |
| 最后更新 | 2026-12-01 |
| 类型 | 配置与密钥解析 / AI 模块 / 个人报告与学习计划 / 前台工作台 |

## 任务摘要

为 Alcor Learn 增加多 Provider 的 AI 导师与智能学习助手模块：
1. **配置与密钥安全加载**：默认支持读取 `~/.config/alcor-learn/config.yaml` 与同目录（或 `~/.config/alcor-learn/config.secret`）的 `KEY=VALUE` 密钥文件，支持 `${env:KEY}` 占位符替换（环境变量优先，未设置则从 `config.secret` 读取，若仍缺失则直接报错退出；严格保证不打印、不泄露 `config.secret` 内容）。
2. **LLM 多 Provider 与 `provider/model` 展示**：配置中 `llm` 第一层为 `provider`（如 `deepseek`、`openai` 等），前端界面统一以 `provider/model`（如 `deepseek/deepseek-chat`）显示和选择模型。
3. **结合账户个人 Profile 的 AI 能力**：自动注入当前视角用户（支持父母本人或切换到的小孩视角）的年龄、学习阶段、年级/职业、学习目标、知识掌握度、待复习项、近期学习记录以及多语种指标（英语/俄语词汇量、语法掌握度），支持生成**个人综合诊断报告**、**结构化阶段学习计划**、**薄弱项突破/语言专项辅导建议**，并持久化历史报告与计划。

## 文档索引

- [需求与验收](requirements.md)
- [架构设计](design.md)
- [实施计划](plan.md)
- [实现记录](implementation.md)
- [验证记录](verification.md)

## 当前结论

五阶段功能已实现并完成自动化及真实进程接口验证；使用本地模拟模型验收，浏览器视觉验收环境不可用，详见验证记录。
