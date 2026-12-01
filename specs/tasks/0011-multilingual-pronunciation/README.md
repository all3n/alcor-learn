# 多语言、多渠道发音

- 状态：in_progress，用户已确认，正在实施服务端检查点。
- 日期：2026-12-01。
- 原始需求：每种语言支持不同发音渠道，例如网易、谷歌等。
- 推荐解释：网易渠道采用网易有道智云官方语音合成，谷歌渠道采用 Google Cloud Text-to-Speech；另提供浏览器语音。
- 已开始实现，验证仅使用 fixture，不调用真实付费合成服务。

## 文档

- [需求与验收](requirements.md)
- [模块与接口设计](design.md)
- [阶段计划与确认](plan.md)
- [实现记录](implementation.md)
- [验证证据](verification.md)

用户确认后连续实施、验证、同步文档；三个阶段分别创建本地 commit，不推送或部署。
