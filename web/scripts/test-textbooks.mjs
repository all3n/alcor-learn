import { after, test } from 'node:test'
import assert from 'node:assert/strict'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'

const server = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: 'custom',
})
after(() => server.close())

test('textbooksModel formats bytes, progress, PDF viewer URL fragments and upload validation', async () => {
  const {
    stageColor,
    formatBytes,
    computeReadingPercent,
    buildPdfViewerSrc,
    cacheStatusMeta,
    validateUploadPdfInput,
    formatReadingProgressLabel,
  } = await server.ssrLoadModule('/src/textbooksModel.ts')

  assert.equal(stageColor('小学'), 'green')
  assert.equal(stageColor('大学'), 'volcano')
  assert.equal(stageColor('未知学段'), 'teal')

  assert.equal(formatBytes(0), '0 B')
  assert.equal(formatBytes(2048), '2.0 KB')
  assert.equal(formatBytes(35 * 1024 * 1024), '35 MB')

  assert.equal(computeReadingPercent(25, 100), 25)
  assert.equal(computeReadingPercent(150, 100), 100)
  assert.equal(computeReadingPercent(10, 0), 0)

  assert.equal(buildPdfViewerSrc('blob:http://localhost/123', 18), 'blob:http://localhost/123#page=18&view=FitH')
  assert.equal(buildPdfViewerSrc('blob:http://localhost/123', 0), 'blob:http://localhost/123#page=1&view=FitH')
  assert.equal(buildPdfViewerSrc('', 5), '')

  assert.deepEqual(cacheStatusMeta('cached'), { label: '已本地缓存', color: 'success' })
  assert.deepEqual(cacheStatusMeta('remote_only'), { label: '云端待按需下载', color: 'processing' })
  assert.deepEqual(cacheStatusMeta('missing'), { label: '本地文件缺失', color: 'warning' })

  assert.match(validateUploadPdfInput(null) || '', /请选择/)
  assert.match(validateUploadPdfInput({ name: 'notes.txt', size: 100 }) || '', /\.pdf/)
  assert.match(validateUploadPdfInput({ name: 'huge.pdf', size: 105 * 1024 * 1024 }) || '', /100 MiB/)
  assert.equal(validateUploadPdfInput({ name: 'math.pdf', size: 1024 }), null)

  assert.equal(formatReadingProgressLabel(12, 120), '第 12 / 120 页')
  assert.equal(formatReadingProgressLabel(12, 0), '第 12 页')
})

test('textbookFileBlob and uploadTextbook carry Authorization and X-Act-As-User headers cleanly', async () => {
  const { api } = await server.ssrLoadModule('/src/api/client.ts')
  const originalFetch = globalThis.fetch
  const originalStorage = globalThis.sessionStorage
  globalThis.sessionStorage = {
    getItem: (key) => (key === 'alcor.access_token' ? 'jwt-textbook' : key === 'alcor.act_as_user_id' ? '12' : null),
    removeItem() {},
  }
  try {
    let seenUrl = ''
    let seenHeaders = {}
    globalThis.fetch = async (url, options) => {
      seenUrl = String(url)
      seenHeaders = options?.headers || {}
      return new Response(new Blob(['%PDF-1.7\ntest'], { type: 'application/pdf' }), {
        status: 200,
        headers: { 'Content-Type': 'application/pdf' },
      })
    }
    const blob = await api.textbookFileBlob(42)
    assert.equal(seenUrl, '/api/v1/textbooks/42/file')
    assert.equal(seenHeaders.Authorization, 'Bearer jwt-textbook')
    assert.equal(seenHeaders['X-Act-As-User'], '12')
    assert.equal(await blob.text(), '%PDF-1.7\ntest')

    globalThis.fetch = async (url, options) => {
      seenUrl = String(url)
      seenHeaders = options?.headers || {}
      assert.equal(options?.body instanceof FormData, true)
      return new Response(JSON.stringify({ data: { id: 9, title: '高等数学' } }), {
        status: 201,
        headers: { 'Content-Type': 'application/json' },
      })
    }
    const fd = new FormData()
    fd.append('title', '高等数学')
    fd.append('file', new Blob(['%PDF-1.7\nuni']), 'gaoshu.pdf')
    const created = await api.uploadTextbook(fd)
    assert.equal(seenUrl, '/api/v1/textbooks/upload')
    assert.equal(seenHeaders['Content-Type'], undefined)
    assert.equal(seenHeaders.Authorization, 'Bearer jwt-textbook')
    assert.equal(seenHeaders['X-Act-As-User'], '12')
    assert.equal(created.id, 9)
  } finally {
    globalThis.fetch = originalFetch
    globalThis.sessionStorage = originalStorage
  }
})
