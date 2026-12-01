# 设计

## 服务边界

- 新增 speech 模块，提供 Provider 接口、渠道注册、音色能力、合成约束、短时缓存与用户语言偏好；不在词库组件中拼接厂商音频 URL。
- Provider 接口统一为能力/音色查询与 Synthesize(ctx, request)；响应包含音频字节和已校验 MIME。浏览器语音由前端适配，不经云端合成接口。
- Google 适配官方 voices 列表和 text:synthesize，配置 API key 等官方支持的认证方式，返回 audioContent 解码后的 MP3。有道使用官方 ttsapi、v3 签名和 voiceName，不使用未公开的词典发音接口。
- 有道音色采用官方文档对应的语言映射与可配置列表；Google 音色通过官方能力接口获取并短时缓存。配置和真实返回决定可选项，不能把“Google 浏览器音色”混同于 Cloud TTS。
- 对 BCP 47 地区码与现有小写 language_code 做显式映射，例如 en → en-US/en-GB、ru → ru-RU、zh → zh-CN。只接受该渠道已声明的语种和音色。

## API 与持久化

- `GET /speech/providers?language_code=...`：渠道状态及公开音色，不包含密钥或内部服务地址。
- `GET/PUT /speech/preferences/:language`：当前学习者该语言偏好，包含 provider、locale、voice、rate；写入前确认语言档案存在及能力匹配。
- `POST /speech/synthesize`：language_code、provider、locale、voice、rate、text，返回 audio/mpeg 原始数据；错误仍使用现有 JSON 错误格式。
- 迁移 0008 新增 language_speech_preferences，以 user_id + language_code 唯一约束；不改旧词库数据。不支持的历史偏好显示失效并允许重选。
- 前端 API 客户端增加鉴权 Blob 请求分支；复用当前学习者请求头，不能把 token 放进音频 URL。

## 前端

- `pronunciation.ts` 管理唯一播放实例、请求取消、过期结果丢弃、Object URL 释放、浏览器 voice 列表异步加载及 locale 匹配。
- `pronunciation-controls.tsx` 提供设置面板、单词/例句播放按钮与状态。`language.tsx` 只负责绑定当前语言和文本。与控制器使用不同 basename，避免同名 .ts/.tsx 的模块解析歧义。
- 默认优先使用匹配的浏览器音色；缺失时提示选择已配置云渠道，不自动外发文本。
- 设置面板解释外发范围：点击云端播放会向当前渠道发送这段文本，不发送用户档案或其他词库内容。
- 使用按学习者/语言区分的查询键；视角、语言切换及卸载时取消请求和语音，旧结果不可覆盖新界面。
- 家庭只读禁用偏好写入/云合成，仍可使用浏览器语音；页面明确说明可用范围。

## 配置与故障

- speech 配置支持多个具名渠道实例；有道 app key/secret、Google 认证信息引用环境变量或既有 secret 机制。配置更新按现有服务重启方式生效。
- 每次最多 500 字且 UTF-8 不超过 2000 字节，语速 0.5–2.0，统一使用 MP3；限制请求并发、超时和返回音频大小（5 MiB）。
- 上游目标固定为官方 HTTPS 域名，拒绝重定向；测试通过注入 HTTP transport 使用本地 fixture，生产不允许任意 URL 覆盖。
- 内存短时缓存按用户/渠道/文本/音色/语速隔离，最多 128 项、总计 64 MiB、15 分钟过期；不写磁盘。限制并发，避免重复点击造成并行付费请求。
- 检查 MIME 和 Google base64 输出；有道返回 JSON 错误不能当作音频播放。错误做安全映射，不记录凭据、签名或完整待读文本。
- 浏览器语音、Blob 和 Audio 对象均有能力检测与清理；自动播放受浏览器策略限制时提示主动重试。

## 已核对的官方资料

- 有道：https://ai.youdao.com/DOCSIRMA/html/tts/api/yyhc/index.html 。确认 POST 表单、2048 UTF-8 字节上限、v3 签名、voiceName、成功 audio/mp3、失败 JSON；列表包含英语地区音色和俄语。
- Google：https://cloud.google.com/text-to-speech/docs/reference/rest/v1/text/synthesize 。确认官方合成端点与 audioContent；实施阶段进一步核对认证及 voice 字段约束，测试使用 fixture。
- 本次仅读取公开文档，没有发送用户学习文本、凭据或合成请求。
