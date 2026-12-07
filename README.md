# Alcor Learn

个人与家庭学习档案、知识图谱、掌握度评估与外部内容发现系统。后端使用 Go + Gin + GORM，前端使用 React + Ant Design + ECharts，默认 SQLite，也支持 MySQL 与 PostgreSQL。

系统支持多用户扩展档案（年龄/阶段/年级/学习目标）、家庭子账号代管与分享链接授权（支持“陪伴只读”与“协同管理”两种权限并在顶栏一键切换小孩/关联用户视角）、用户专属自定义学习科目（如小孩的“英语、数学、语文”，大人的“工作业务、算法、职场英语”）、**多语种学习与六维语言能力衡量（支持英语 English、俄语 Русский 等语种的词汇量 SRS 统计、语法专题掌握度矩阵、听说读写评分与 CEFR 等级目标）**，以及内置内容来源和签名 WASM 动态插件。

## 本地开发

要求 Go 1.27、Node.js 24 和 pnpm 10。本机 Go 版本较低时，`go` 命令会按 `server/go.mod` 的 `toolchain` 行自动下载并切换工具链。

```bash
pnpm -C web install
./manager test        # 后端测试、前端类型检查与 9 组前端测试
./manager lint        # go vet、gofmt 与 golangci-lint v2.15.0
./manager vulncheck   # govulncheck，检查依赖与标准库的已知漏洞
./manager dev-server
# 另一个终端
./manager dev-web
```

`./manager lint` 与 `./manager vulncheck` 通过 `go run` 使用固定版本的工具，不需要单独安装；CI 执行同一组检查。仓库不提供 Makefile，全部开发命令见 `./manager help`。

开发地址为 `http://127.0.0.1:5173`。首次启动前设置管理员密码，例如：

```bash
export ALCOR_BOOTSTRAP_ADMIN_PASSWORD=admin-pass-123
```

默认 JWT 密钥仅用于 debug 模式，不能用于生产环境。

## 生产构建

```bash
./manager build v0.1.0
./bin/alcor --config config.example.yaml migrate up
./bin/alcor --config config.example.yaml serve
```

`./manager build` 将 React 产物嵌入 Go 二进制。生产环境必须通过环境变量覆盖 `ALCOR_AUTH_JWT_SECRET` 和 `ALCOR_BOOTSTRAP_ADMIN_PASSWORD`。

## 本地实例

`./manager local` 管理本机常驻的实例：配置来自 `data/local-instance.env`（不入库的 `ALCOR_*` 变量，格式为 `KEY='value'`，权限 0600），默认监听 `127.0.0.1:18137`，日志追加到 `/tmp/alcor-serve-18137.log`。

```bash
./manager local status               # 查看进程与版本
./manager local restart              # 重新构建并重启，使本地改动生效
./manager local restart --no-build   # 只重启，例如修改配置之后
./manager local start                # 后台启动
./manager local stop                 # 停止
./manager local logs                 # 跟踪日志
```

地址、端口、日志与配置文件路径可以用环境变量 `LOCAL_HOST`、`LOCAL_PORT`、`LOCAL_LOG`、`LOCAL_ENV` 覆盖，详见 `./manager help local`。

## 单词本、开源词库导入与闪卡背词

“语言学习”页支持类似主流背单词软件的**单词本书架、多标签整理与沉浸式闪卡背词**，同一单词可同时归属多个单词本，记忆熟练度与间隔复习（SRS）进度按“学习者 + 语种”全局共享（在一本词书中掌握或斩词后，其余包含该词的词书同步更新完成率，总有效词汇量不重复计算）。

- **内置精选词书（离线即用）**：一键加入英语**四级（CET-4）、六级（CET-6）、托福（TOEFL）、雅思（IELTS）、工作与职场实战（Work & Tech）、少儿启蒙（Kids）**及俄语**入门核心词（А1–А2）、日常与工作交际（В1）**。
- **英语开源词库导入（[`lilinji/English`](https://github.com/lilinji/English)）**：原生解析该仓库 960+ 本词书的 `.xlsx`（`单词 / 英音 / 美音 / 释义` 等多列，自动合并英美 IPA 音标并提取词性）与 `.txt` 格式（单批最多 10,000 词）；既支持本地上传文件（离线可用），也提供四六级大纲、托福、雅思、BEC 商务英语等预设源与仓库链接白名单在线直导（数据遵循原仓库 CC BY-NC-SA 4.0 协议，仅供个人非商业学习）。旧版二进制 `.xls` 文件需先另存为 `.xlsx / .csv / .txt`。
- **俄语开源词典导入（[`Badestrand/russian-dictionary`](https://github.com/Badestrand/russian-dictionary)）**：原生解析 OpenRussian `nouns.csv`、`verbs.csv`、`adjectives.csv`、`others.csv`（TSV/CSV，CC BY-SA 4.0），自动将 `'` 撇号重音转换为标准俄语重音符号（如 `челове́к`、`говори́ть`），提取阴阳性/动物性、完成体/未完成体并在闪卡背面生成单复数变格、体配对与人称变位提示；支持按词频设置 `offset` 与 `limit`（如 Top 500 / 1000 / 2000）分批导入。
- **自定义单词本与多标签**：全语种支持新建/编辑/删除自定义单词本（设置书脊主题色、每轮目标词数、词书标签），支持为词条绑定最多 12 个自定义标签、按“词本 + 标签 + 状态 + 待复习”组合筛选，以及词表多选批量加入单词本 / 批量增删标签。
- **沉浸式闪卡背词**：支持围绕任一单词本、自定义标签或全词库开启背词（`今日待复习 + 新词` / `仅待复习` / `仅生词` / `全量巩固`），联动多渠道单词与例句发音；支持 `Space` 翻面与 `1 忘记（本轮队尾重现巩固一次）/ 2 模糊 / 3 认识 / 4 标熟斩词` 快捷键。家庭协同成员可导入与打卡，陪伴只读成员可浏览词书进度并使用本地只读自测预览闪卡。
- **本地 `data/vendor/` 外部词库浅克隆（离线毫秒直导）**：
  - 执行 `./manager vendor-datasets`（即 `scripts/sync-vendor-datasets.sh`）可将 `lilinji/English` 与 `Badestrand/russian-dictionary` 通过 `git clone --depth=1 --single-branch` 浅克隆到 `data/vendor/<owner>/<repo>`（`data/` 已加入 `.gitignore`，不进入版本管理）。
  - 可通过配置 `datasets.vendor_dir`（或环境变量 `ALCOR_DATASETS_VENDOR_DIR`）指定词库目录，默认 `data/vendor`（`./manager dev-server` 在 `server/` 子目录启动时自动识别 `../data/vendor`）。
  - 本地克隆就绪后，前端“词书库与开源词表导入中心”可直接按分类筛选、搜索 960+ 本本地词书一键导入；即使通过 GitHub 链接导入，后端也会优先从本地 `data/vendor` 零公网流量读取。
- **《一千小时》&《人人都能用英语》整合（[`ZuodaoTech/everyone-can-use-english`](https://github.com/ZuodaoTech/everyone-can-use-english)）**：
  - `./manager vendor-datasets` 采用 Git 稀疏浅检出（`--depth=1 --single-branch --filter=blob:none --sparse`）仅同步教程 Markdown 与美语发音音图素材（`1000-hours/`、`book/`、`new-edition-drafts/`，跳过 `enjoy/` 客户端源码）到 `data/vendor/ZuodaoTech/everyone-can-use-english/`。
  - 在「语言学习（英语）」页内提供专属标签页 **“一千小时 & 人人都能用英语”**：内置 124 篇章节与 48 课《美语语音塑造》（支持 IPA 音标胶囊、舌位/口型 SVG 图解与英美男女原声 MP3 播放），以及 **1000h 跟读训练台**（“说自己想说的话”中文想法 AI 转书面与地道口语双版本、核心短语一键收入英语词库并打标 `1000小时`、逐句联动 TTS 发音与浏览器本地 `MediaRecorder` 录音对比回放、1000 小时里程碑打卡并同步学习记录）。

## 中国教材库与按需 PDF 阅读（TapXWorld/ChinaTextbook）

侧栏“教材库”（`/textbooks`）集成了开源项目 [`TapXWorld/ChinaTextbook`](https://github.com/TapXWorld/ChinaTextbook)（覆盖小学、小学五•四学制、初中、初中五•四学制、高中、大学教材与数学刷题资料，共约 2,061 本独立 PDF 教材、43.4 GB 原始仓），采用**零全量拉取 + 单本按需缓存 + 内置阅读**架构：

- **零冗余目录索引**：`./manager vendor-datasets` 使用 `git clone --depth=1 --single-branch --filter=blob:none --no-checkout` 为 `TapXWorld/ChinaTextbook` 仅同步零 PDF 体积的 Git 元数据（仅约 1.2 MB，包含生成的 `.alcor-index.json` 缓存），或在“教材库 -> ChinaTextbook 目录库”一键从 GitHub Trees API 刷新约 150 KB 索引。
- **按需下载与分片自动合并**：按学段、学科、出版社/版本与关键词级联检索并导入单本教材（可选择仅收藏或立即缓存到本地 `data/vendor/TapXWorld/ChinaTextbook/pdfs/`）；针对仓库中 182 本因超过 50 MB 而拆分为 `*.pdf_merge_folder/*.pdf.1/.pdf.2...` 的教材，下载时自动按数字顺序流式拼接并校验 PDF 魔数，家庭多成员导入同一本教材直接复用本地缓存。
- **内置 PDF 阅读器与学习档案联动**：支持上传本地 PDF（最大 100 MiB）、HTTP `Range` 分段流式加载与鉴权 `Blob` 内嵌预览、记录页码书签与读书笔记、释放本地磁盘缓存（保留进度与笔记）、关联知识图谱领域，以及一键记入学习记录与热力图统计（家庭只读视角允许阅读已缓存 PDF，写操作受权限拦截）。

## 多语言发音

“语言学习”页支持按学习者、语言分别选择发音渠道、地区音色和 0.5–2.0 倍语速。点击词库中的单词或例句可朗读，顶部“发音与听读”支持短句试听、停止、保存本语言设置。切换语言、学习者或离开页面时停止播放；播放失败后可重试或主动切换渠道，不会自动将文本发送给另一个云服务。

- **浏览器语音**：无需配置云凭据，音色来自当前设备的 Web Speech API；只列出匹配语种的实际音色，支持异步加载。系统语音可能需要联网。没有音色时，安装对应系统语言音色或选择已配置的云渠道；换设备后原音色失效时需要重新选择。
- **Google Cloud Text-to-Speech**：需启用官方 API、配置有权限的 API key 或有效 access token，并满足项目计费与配额要求。音色由官方 voices 接口查询，语言和可用语速取决于所选音色及项目权限。
- **网易有道智云**：需开通官方语音合成服务并配置 app key/secret，采用 v3 签名。默认映射英语美式/英式、俄语、中文音色；可按官方支持情况配置 voices，不同账号的实际授权与额度仍需验证。

将需要的渠道加入服务端配置，凭据通过环境变量提供，重启后生效。例如：

```yaml
speech:
  providers:
    google:
      type: google
      label: Google Cloud TTS
      api_key: '${env:GOOGLE_TTS_API_KEY}'
    youdao:
      type: youdao
      label: 网易有道智云
      app_key: '${env:YOUDAO_APP_KEY}'
      app_secret: '${env:YOUDAO_APP_SECRET}'
      # 可选：仅使用已向有道确认支持的音色；省略则使用默认映射
      voices:
        - name: Noah
          locale: en-US
          label: Noah · 美式英语
        - name: exiaomei
          locale: ru-RU
          label: 俄小美
```

未配置的云渠道显示不可用，浏览器语音仍可使用。`${env:KEY}` 没有非空值时按现有配置规则启动失败；不使用的渠道应删除配置。可使用不同实例名称配置同一类型的多个渠道。新厂商通过服务端 Provider 适配器扩展，目前支持 `google`、`youdao`；WASM 插件仍仅支持内容来源，动态下载安装发音插件尚未接入。

云端播放只发送用户主动点击的文本，不发送学习者档案，凭据保留在服务端。家庭协同成员可保存及合成，只读成员仅能使用设备语音试听。单次最多 500 Unicode 字符且不超过 2000 UTF-8 字节，返回 MP3 最大 5 MiB；缓存仅在内存中保存 15 分钟，按用户隔离，最多 128 项 / 64 MiB，最多 4 个同时进行的上游合成请求，不永久保存音频。

自动化测试使用本地协议 fixture，不代表真实厂商听感、配额或设备音频已验收。配置真实凭据后，可在对应语言选择实际音色，输入短句试听，再保存设置。

## 知识学习工作台

侧栏“知识图谱”支持层级脑图、关系图谱和键盘友好的目录视图。除从领域逐层展开子节点外，选中任一知识点还支持按非层级关系一键**展开 1 跳 / 2 跳关联邻居**（或双击节点快捷展开）、按关系类型（层级 / 前置知识 / 相关 / 延伸学习）筛选连线，以及开启**「仅看关联子图」**聚焦当前知识网络（达到 160 节点上限时仍优先保留已展开的关联节点）；搜索会自动展开目标路径；详情中的“知识与关联 / AI 理解与图解 / 练习与巩固”可直接切换，并支持本人或协同成员围绕个人专属知识点直接添加/移除前置、相关与延伸关联（自动拦截前置环路）。

配置下方的文本模型后，可针对知识点生成通俗解释、例子、易错点和延伸问题，并保存个人解读与概念示意图。练习支持基础/进阶及 3、5、10 题：单选、判断由服务端判分，简答查看参考答案后自评；作答历史可查看错题、标记待复习或重新作答。点击“保存为学习记录”才记账，同一次作答不会重复记账，也不会自动更改正式掌握度。

知识配图可在后台知识点列表的“配图”或个人自定义知识点的“编辑”中维护，最多 6 张，包含 HTTPS 地址、替代文字、图注与来源。外部图片点击后才加载，支持放大；AI 概念图由固定图形组件绘制，提供缩放和文字版，不需要额外图片模型。照片级 AI 生图尚未接入。

家庭协同成员可代学习者生成和作答；只读成员仅查看授权知识和历史。未配置 AI 模型时仍可阅读知识、图谱及已保存内容。

## AI 导师与学习计划

侧栏“AI 导师与计划”根据当前用户或家庭子账号的年龄、学习阶段、目标、知识掌握度、学习投入和语言指标生成四类内容：个人诊断、7/14/30 天学习计划、语言专项提升、自定义分析。报告保留历史；计划任务可勾选，也可完成并一次性记入学习记录。陪伴只读账号可查看，协同管理账号可生成与修改。

选择“智能学习计划”后，可填写本次学习目标、选择最多 12 个有权访问的知识点，并设置每天 5–240 分钟的时间预算（默认 30 分钟）。计划按天展示阅读理解、AI 图解、巩固练习和复习任务，显示每日合计时长与完成进度；服务端拒绝超预算、漏天或引用范围外知识点的模型结果。知识点详情也可点击“围绕这个知识点制定学习计划”，自动预填当前知识点。

计划任务的“开始学习”进入对应知识点的阅读、图解或练习标签；打开页面不会自动生成内容或调用模型，需要主动点击生成。完成任务后可以记入学习记录，并关联仍有权访问的知识点；重复记账不会新增重复日志，也不会自动修改掌握度。旧计划继续可用；知识点删除或转为不可访问后，历史计划仍可查看，跳转禁用，主动记账不再关联该知识点。

报告支持 Markdown 标题、列表、表格和代码块，长表格与代码可横向滚动。原始 HTML 不执行，链接仅允许 HTTP(S)，外部图片只显示替代文字。生成后自动进入对应历史分类第一页；删除其他报告保留当前详情；计划记账成功后刷新当前用户的学习记录、概览和学情摘要。

默认读取 `~/.config/alcor-learn/config.yaml`，显式 `--config` 或 `ALCOR_CONFIG` 可覆盖路径。在配置中启用 Provider：

```yaml
llm:
  default: deepseek/deepseek-chat
  timeout: 90s
  deepseek:
    base_url: https://api.deepseek.com/v1
    api_key: '${env:DEEPSEEK_API_KEY}'
    models: [deepseek-chat, deepseek-reasoner]
```

`${env:KEY}` 优先使用非空环境变量，否则查配置同目录 `config.secret`，再回退到用户配置目录的 `config.secret`。密钥文件使用 `KEY=VALUE`，支持 `export` 和引号；缺少非空值时启动失败。建议密钥文件权限为 `0600`，不要加入版本管理。密钥作为 YAML 字符串插值，包含引号或换行也不会改变配置结构；解析错误不会回显值。

支持 OpenAI 兼容 `/chat/completions` Provider；界面以 `provider/model` 标识切换。生成时会向所选 Provider 发送学情摘要和关注重点，界面会提示。模型接口不返回 API Key 或内部服务地址。没有配置模型时可继续使用其他功能并查看历史报告。服务器 `write_timeout` 应大于 `llm.timeout`（示例为 120s 与 90s）。

## 内容来源

后台“内容渠道”可以配置：

- `builtin.feed`：公共 HTTPS RSS/Atom 地址，支持音频 enclosure。
- `builtin.arxiv`：一个或多个 arXiv 分类及可选关键词。
- 已启用且声明 `source/v1` 能力的动态插件。

每个渠道独立同步和记录失败，默认周期 60 分钟，可配置为 15 分钟至 24 小时。外部请求拒绝私网、loopback、link-local、非 HTTPS 和危险重定向，并限制超时与响应体大小。

## 动态插件

动态插件使用 `wazero` 沙箱，不加载 Go `.so`、原生库或浏览器 JavaScript。插件目录包含：

```text
manifest.json
plugin.wasm
plugin.wasm.sha256
signature.ed25519
```

`manifest.json` 声明插件 ID、语义版本、宿主兼容范围、`alcor-json-v1` ABI、能力、JSON Schema 配置、权限和资源预算。宿主使用配置的 Ed25519 公钥验证签名，插件默认没有文件系统、进程、环境变量或任意网络权限。

在 `config.example.yaml` 的 `plugins.trusted_keys` 配置发布者公钥，在 `plugins.registries` 配置受信任 HTTPS 仓库。自动更新默认是 `manual`；管理员可为单个插件选择 `patch` 或 `minor`，主版本不会自动升级，权限扩大时新版本不会自动激活。

常用 CLI：

```bash
./bin/alcor plugin list
./bin/alcor plugin install ./plugin-package --approve
./bin/alcor plugin install-registry official org.example.source 1.2.0 --approve
./bin/alcor plugin check-update org.example.source
./bin/alcor plugin rollback org.example.source
./bin/alcor content sync 1
```

## 一键部署

```bash
cp .env.example .env
# 编辑 .env，替换两个敏感值
./manager deploy
```

部署使用 Docker Compose，数据保存在命名卷 `alcor-data`。脚本不会接受示例密钥或过短密码。

## 规格与契约

- 任务规格索引：`specs/README.md`
- 本次项目初始化任务：`specs/tasks/0001-project-initialization/README.md`
- 动态插件与内容渠道任务：`specs/tasks/0004-pluggable-content-sources/README.md`
- 用户档案、家庭子账号与自定义领域视角任务：`specs/tasks/0005-user-profiles-and-family-accounts/README.md`
- 多语种学习与语言能力衡量指标任务：`specs/tasks/0006-language-learning-metrics/README.md`
- 语言学习单词本、开源词库直导与自定义标签任务：`specs/tasks/0012-vocabulary-books-and-tags/README.md`
- 本地 `data/vendor` 外部词库浅克隆管理与离线直导：`specs/tasks/0013-local-vendor-datasets/README.md`
- HTTP 契约：`api/openapi.yaml`

接口变更顺序为：更新规格和 OpenAPI -> 生成前端类型 -> 更新实现与测试。
