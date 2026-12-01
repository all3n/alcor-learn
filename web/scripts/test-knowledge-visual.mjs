import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createServer } from 'vite'

const server = await createServer({ root: fileURLToPath(new URL('../', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' })
after(() => server.close())
const { KnowledgeImages, KnowledgeDiagram, safeImageURL } = await server.ssrLoadModule('/src/knowledge-visual.tsx')
test('external images require action and invalid schemes are rejected', () => {
  const html = renderToStaticMarkup(createElement(KnowledgeImages, { images: [{ url: 'https://example.test/tracker.png', alt: '概念插图', caption: '辅助理解', source: '作者许可' }] }))
  assert.match(html, /概念插图/)
  assert.match(html, /作者许可/)
  assert.doesNotMatch(html, /<img|tracker\.png/)
  for (const url of ['javascript:alert(1)', 'data:image/svg+xml,payload', '//example.test/a.png', 'http://example.test/a.png', 'https://user:pass@example.test/a.png']) assert.equal(safeImageURL(url), undefined)
})
test('fixed SVG renderer escapes model text and offers a textual diagram', () => {
  const html = renderToStaticMarkup(createElement(KnowledgeDiagram, { diagram: { title: '概念图', nodes: [{ id: '1', label: '<script>alert(1)</script>' }, { id: '2', label: '应用' }], edges: [{ source: '1', target: '2', label: '推导' }] } }))
  assert.match(html, /查看文字版示意图/)
  assert.match(html, /&lt;script&gt;/)
  assert.doesNotMatch(html, /<script|<foreignObject|onload=/)
})
