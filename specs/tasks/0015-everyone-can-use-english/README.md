# 0015 ZuodaoTech/everyone-can-use-english 深度整合（《一千小时》《人人都能用英语》与跟读训练工作台）

| 字段 | 内容 |
| --- | --- |
| 状态 | `in_progress` |
| 创建日期 | 2026-12-03 |
| 最后更新 | 2026-12-03 |
| 负责人 | Antigravity |
| 类型 | 开源英语教程稀疏集成 / 安全多媒体 Markdown 阅读器 / AI 1000h 跟读工作台 |

## 任务摘要

将开源项目 `https://github.com/ZuodaoTech/everyone-can-use-english`（涵盖《一千小时（2024）》含 48 课《美语语音塑造》口型 SVG 图与英美原声 MP3、《人人都能用英语（2010）》全十章及《新版第一轮讲解》）以 Clean-Room 方式深度整合至「语言学习（英语）」页内：

1. **合规零源码侵入的 `data/vendor` 稀疏同步**：通过 `make vendor-datasets` 稀疏检出 `1000-hours/`、`book/`、`new-edition-drafts/` 到 `.gitignore` 忽略目录 `data/vendor/ZuodaoTech/everyone-can-use-english/`（跳过 GPL-3.0 `enjoy/` 桌面端源码）。
2. **安全本地教程与美语语音阅读工作台**：后端安全扫描并转换音标标签（`<span class="pho">`）、行内原声发音（`<span class="speak-word-inline">`）、HTML 音标对照表与 SVG/PNG 口型图解为安全 Markdown + 鉴权 `Range` 流式静态资源接口，前端实现零 XSS 内嵌图音并茂阅读与章节打卡。
3. **1000 小时刻意练习工作台**：支持「说自己想说的话」中文想法 AI 转书面/地道口语双版本与核心短语表、逐句联动系统 TTS 发音与浏览器本地 `MediaRecorder` 录音对比回放、一键收生词入英语单词本（自动打 `1000小时` 标签）与 1000 小时进度/学习记录打卡。

## 文档索引

- [需求与验收](requirements.md)
- [模块与接口设计](design.md)
- [实施计划与确认](plan.md)
- [实现记录](implementation.md)
- [验证记录](verification.md)
