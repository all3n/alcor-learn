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

test('english1000hModel blocks unsafe URLs, parses phonetics, splits sentences and computes milestones', async () => {
  const {
    safeLessonUrlTransform,
    extractAssetPathFromScheme,
    parsePhoneticCode,
    splitPracticeSentences,
    nextMilestoneProgress,
    formatHoursProgress,
  } = await server.ssrLoadModule('/src/english1000hModel.ts')

  assert.equal(safeLessonUrlTransform('https://1000h.org/intro.html'), 'https://1000h.org/intro.html')
  assert.equal(safeLessonUrlTransform('alcor-audio://1000-hours/public/audios/a.mp3'), 'alcor-audio://1000-hours/public/audios/a.mp3')
  assert.equal(safeLessonUrlTransform('alcor-img://1000-hours/public/images/m.svg'), 'alcor-img://1000-hours/public/images/m.svg')
  assert.equal(safeLessonUrlTransform('javascript:alert(1)'), '')
  assert.equal(safeLessonUrlTransform('data:text/html,<script>alert(1)</script>'), '')

  assert.equal(extractAssetPathFromScheme('alcor-audio://1000-hours/public/audios/a.mp3', 'alcor-audio://'), '1000-hours/public/audios/a.mp3')
  assert.equal(extractAssetPathFromScheme('alcor-audio://../etc/passwd', 'alcor-audio://'), null)
  assert.equal(extractAssetPathFromScheme('https://example.com/a.mp3', 'alcor-audio://'), null)

  assert.equal(parsePhoneticCode('⟦əˈbaʊt⟧'), 'əˈbaʊt')
  assert.equal(parsePhoneticCode('normal code'), null)

  assert.deepEqual(
    splitPracticeSentences('First thought! Could you say that again? Yes, I can.\nNew paragraph'),
    ['First thought!', 'Could you say that again?', 'Yes, I can.', 'New paragraph'],
  )
  assert.equal(nextMilestoneProgress(5, 10), 50)
  assert.equal(nextMilestoneProgress(15, 10), 100)
  assert.equal(formatHoursProgress(90, 1000), '1.5 / 1000 小时（共 90 分钟）')
})

test('english1000hAssetBlob and quickAddEnglish1000hVocab forward auth and perspective headers', async () => {
  const { api } = await server.ssrLoadModule('/src/api/client.ts')
  const originalFetch = globalThis.fetch
  const originalStorage = globalThis.sessionStorage
  globalThis.sessionStorage = {
    getItem: (key) => (key === 'alcor.access_token' ? 'tok-1000h' : key === 'alcor.act_as_user_id' ? '33' : null),
    removeItem() {},
  }
  try {
    let seenUrl = ''
    let seenHeaders = {}
    globalThis.fetch = async (url, options) => {
      seenUrl = String(url)
      seenHeaders = options?.headers || {}
      return new Response(new Blob(['ID3'], { type: 'audio/mpeg' }), { status: 200 })
    }
    const blob = await api.english1000hAssetBlob('1000-hours/public/audios/test.mp3')
    assert.equal(seenUrl, '/api/v1/language/1000h/asset?path=1000-hours%2Fpublic%2Faudios%2Ftest.mp3')
    assert.equal(seenHeaders.Authorization, 'Bearer tok-1000h')
    assert.equal(seenHeaders['X-Act-As-User'], '33')
    assert.equal(await blob.text(), 'ID3')

    globalThis.fetch = async (url, options) => {
      seenUrl = String(url)
      seenHeaders = options?.headers || {}
      return new Response(JSON.stringify({ data: { id: 7, term: 'go over' } }), {
        status: 201,
        headers: { 'Content-Type': 'application/json' },
      })
    }
    const created = await api.quickAddEnglish1000hVocab({ term: 'go over', meaning: '梳理' })
    assert.equal(seenUrl, '/api/v1/language/1000h/vocab/quick-add')
    assert.equal(created.term, 'go over')
  } finally {
    globalThis.fetch = originalFetch
    globalThis.sessionStorage = originalStorage
  }
})
