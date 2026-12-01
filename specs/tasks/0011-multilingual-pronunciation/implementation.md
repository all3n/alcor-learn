# 实现记录

- 已探索语言档案、词库界面、现有 source/v1 插件能力、配置和家庭权限。
- 已读取有道与 Google 公开官方文档，未调用实际语音合成。
- 推荐在独立 speech 模块提供统一渠道接口，保留未来扩展边界。
- 用户回复“好的 确认”，已授权三个检查点连续执行。
- 检查点 1 已实现：speech 模块、Google 官方音色查询与 MP3 合成、有道 v3 签名与音色映射、用户/语言偏好、受限 Blob 响应、去重与有上限内存缓存。
- 添加迁移 0008、配置示例、OpenAPI 契约与生成类型；现有历史迁移测试改为按指定版本回退，兼容新增迁移。
- 已通过 speech/config/migration/app 聚焦 Go 测试；HTTP 集成证明凭据不泄露、原始 MP3 返回、偏好隔离和家庭只读限制。
- 检查点 1 已提交：`04d6db4 feat(speech): add multilingual pronunciation providers`。

## 检查点 2

- 语言页新增渠道/音色/语速配置、短文本试听、停止、单词和例句朗读，中文加入语种选择。
- 浏览器仅展示实际匹配的设备音色，监听 voiceschanged；保存的设备音色失效时提示重新选择。
- 云音频请求保留鉴权/家庭视角和取消信号；共用播放器管理 AbortController、过期结果、单音频与 Object URL 释放。
- 语言/学习者切换通过 keyed provider 重建播放会话；设置和权限变化停止当前播放。
- 只读视角显式提示只允许设备语音试听，无云请求/保存；云渠道在点击前显示文本发送说明，不自动切换云服务。
- UI 文件命名为 `pronunciation-controls.tsx`，避免与纯控制器同 basename 造成模块解析歧义。
- 聚焦前端测试、类型检查与生产前端构建通过；浏览器接入未恢复，实际音频与视觉验收留有限制。
- 检查点 2 已提交：`d4b7cdf feat(language): add pronunciation playback and preferences`。

## 检查点 3

- README 增加渠道差异、配置、音色/语速、只读权限、文本外发、扩展边界和验证限制说明；任务六份 Markdown 与索引同步为 verified。
- 补充 app HTTP 集成：真实 localhost fixture 接收 Google/有道请求，独立临时 SQLite 文件执行迁移、两种语言保存不同渠道/语速、返回原始音频，再关闭数据库和服务、重新启动后读取持久设置。
- 验收中完善超长/纯空白试听文本提示，保存期间锁定设置编辑，避免保存返回覆盖新修改。
- 完整 `make test`、`make build VERSION=test-multilingual-speech`、speech race、HTTP 集成 race 均通过。
- 独立内嵌前端服务在 18146 启动，临时配置不含云密钥，初始化英语/俄语示例词句。HTTP 验证页面、登录、云渠道不可用和两种语速保存通过；保留此实例供用户设备试听。
- 本次无需沉淀：没有新增需要跨任务记录的排障结论，任务内设计和配置说明已完整归档。
