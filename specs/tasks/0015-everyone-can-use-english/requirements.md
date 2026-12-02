# 0015 需求与验收标准

## 已确认产品决策与开源合规约束

1. **整合深度（深度整合）**：同时提供《一千小时》《人人都能用英语》《新版第一轮讲解》与 48 课《美语语音塑造》阅读器（含口型图解与英美男女原声 MP3 播放），以及「1000 小时跟读训练工作台」（中文想法 AI 转地道英文 + 逐句发音/本地录音对比 + 一键收词入单词本 + 1000 小时进度打卡）。
2. **同步方式（稀疏浅克隆 + 合规 Clean-Room）**：在 `scripts/sync-vendor-datasets.sh` 中通过 `git clone --depth=1 --single-branch --filter=blob:none --sparse` + `git sparse-checkout set 1000-hours book new-edition-drafts` 同步至 `data/vendor/ZuodaoTech/everyone-can-use-english/`（跳过 GPL-3.0 `enjoy/` 客户端源码，约 170 MB），不在 Alcor Learn 主仓拷贝上游源码或文章内容。
3. **界面入口（整合在「语言学习」页内）**：挂载为「语言学习（英语）」页内专属标签页 **「一千小时 & 人人都能用英语」**，直接复用现有 `<PronunciationProvider>` 语音渠道、英语单词本、已配置 LLM 与学习记录热力图，并自动继承 `X-Act-As-User` 家庭视角与 `viewer` 只读权限保护。

## 功能需求

1. **目录索引与安全资源读取**：
   - 自动识别 `1000-hours/`、`book/`、`new-edition-drafts/` 章节，按自然顺序组织分册与子目录（包括 `3.1.1-ə.md` 等音素课数字序）；
   - 通过 `filepath.EvalSymlinks` 校验目录边界，仅允许读取仓内受控 `.md` 及多媒体资产（`.mp3/.wav/.ogg/.m4a/.svg/.png/.jpg/.jpeg/.webp/.gif`），拒绝 `enjoy/`、`.` 隐藏目录、`..` 路径穿越或外部软链接；
   - `GET /language/1000h/asset` 支持 HTTP `Range` 音频拖动，返回真实 MIME 类型与 `X-Content-Type-Options: nosniff`。
2. **安全 Markdown 转换（`skipHtml` 零 XSS）**：
   - 将 `<span class="pho">` 转为安全内联标记，由前端渲染为高可读音标徽标；
   - 将 `<span class="speak-word-inline" data-audio-*="...">` 提取为 `[🔊 美男](alcor-audio://...)` 等行内音频链接及章节音频清单，点击即通过带 JWT/`X-Act-As-User` 鉴权请求拉取并播放 MP3；
   - 将音标章节内嵌 HTML `<table>` 转为标准 GFM 表格（保留例词、IPA 与音频触发链接）；
   - 将 `/images/*.svg` 与相对路径配图重写为 `alcor-img://...`，前端白名单仅允许 `http:`、`https:`、`alcor-audio:`、`alcor-img:`；
   - 保持 `skipHtml` 开启，绝不透传或执行原始 `<script>` / HTML 事件。
3. **1000 小时进度统计、训练卡片、AI 改写与本地录音对比**：
   - 统计学习者累计投入分钟数/小时数、距离 1000 小时占比、下一阶段里程碑（10/50/100/200/300/500/1000h）、连续练习天数、已完成章节数与训练卡数；
   - 训练卡（「说自己想说的话」）：支持新建/编辑/删除中文草稿、书面表达、地道口语表达、当前跟读文本与重点短语列表；
   - AI 一键转换：调用已配置 LLM 将中文想法生成书面表达 + 口语表达 + 核心短语；未配置模型时给出清晰提示且支持手动/粘贴英文独立训练；
   - 浏览器本地 `MediaRecorder` 录音与自己语音对比回放（纯本地内存 ObjectURL，不上传音频，关闭/切换自动释放）；
   - 章节打卡与训练卡打卡自动同步写入 `learning_logs`（`reading` / `practice`）；
   - 支持一键将生词或短语加入英语单词本并自动绑定 `"1000小时"` 标签。
