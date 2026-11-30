import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createServer } from 'vite'

const server = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: 'custom',
})
after(() => server.close())
const { AIReport } = await server.ssrLoadModule('/src/ai-report.tsx')
const render = (content) => renderToStaticMarkup(createElement(AIReport, { content }))

test('renders report headings, lists, code and GFM tables', () => {
  const html = render('# 学习报告\n\n- 每日阅读\n- 词汇复习\n\n| 项目 | 目标 |\n| --- | --- |\n| 阅读 | 20 分钟 |\n\n```js\nconst title = "<script>"\n```')
  assert.match(html, /<h1>学习报告<\/h1>/)
  assert.match(html, /<li>每日阅读<\/li>/)
  assert.match(html, /role="region" aria-label="报告表格" tabindex="0"/)
  assert.match(html, /<th>目标<\/th>/)
  assert.match(html, /<td>20 分钟<\/td>/)
  assert.match(html, /<pre><code class="language-js">/)
  assert.ok(!html.includes('<script>'))
})

test('drops raw HTML, scripts, event handlers and embedded frames', () => {
  const html = render('安全正文\n\n<script>alert(1)</script>\n\n<img src="https://example.test/track" onerror="alert(2)">\n\n<iframe src="https://example.test/embed"></iframe>')
  assert.match(html, /安全正文/)
  assert.doesNotMatch(html, /<script|<img|<iframe|onerror|alert\(/i)
})

test('blocks dangerous and non-HTTP link protocols while preserving link text', () => {
  for (const url of ['javascript:alert%281%29', 'JaVaScRiPt:alert%281%29', 'data:text/html,payload', 'file:///etc/passwd', 'mailto:a@example.test', '//example.test/relative', '/internal']) {
    const html = render(`[链接文字](${url})`)
    assert.match(html, /链接文字/)
    assert.doesNotMatch(html, /href=|<a[\s>]/)
  }
})

test('HTTP links open safely and remote images never load automatically', () => {
  const html = render('[论文](https://example.test/paper?q=1)\n\n[来源](http://example.test/feed)\n\n![插图](https://example.test/tracker.png)')
  assert.match(html, /href="https:\/\/example.test\/paper\?q=1" target="_blank" rel="noopener noreferrer"/)
  assert.match(html, /href="http:\/\/example.test\/feed"/)
  assert.match(html, /\[图片：插图\]/)
  assert.doesNotMatch(html, /<img|tracker\.png/)
})
