import { after, test } from 'node:test'
import assert from 'node:assert/strict'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'
import React from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

const server = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: 'custom',
})
after(() => server.close())

test('pasted vocab parser supports TSV, pipe, and lilinji TXT formats', async () => {
  const { parsePastedVocabPreview, normalizeTagsInput } = await server.ssrLoadModule('/src/vocab-book.ts')

  const tsv = parsePastedVocabPreview('单词\t音标\t词性\t释义\nmitigate\t/ˈmɪtɪɡeɪt/\tv.\t减轻，缓和\nbadline\n')
  assert.equal(tsv.items.length, 1)
  assert.equal(tsv.items[0].term, 'mitigate')
  assert.equal(tsv.items[0].phonetic, '/ˈmɪtɪɡeɪt/')
  assert.equal(tsv.skipped, 1)

  const txt = parsePastedVocabPreview('cart n.手推车, 运货马车\norganize v.把…组织起来；安排')
  assert.equal(txt.items.length, 2)
  assert.equal(txt.items[0].term, 'cart')
  assert.equal(txt.items[0].part_of_speech, 'n.')
  assert.match(txt.items[0].meaning, /手推车/)

  assert.deepEqual(normalizeTagsInput([' 四级, 高频 ', '四级', '写作亮点，高频']), ['四级', '高频', '写作亮点'])
})

test('flashcard session queue reinforces forgot cards once and tallies outcomes', async () => {
  const {
    createFlashcardSession,
    revealFlashcard,
    recordFlashcardOutcome,
    currentFlashcard,
  } = await server.ssrLoadModule('/src/vocab-book.ts')

  const cards = [
    { id: 1, term: 'mitigate', meaning: '减轻' },
    { id: 2, term: 'ubiquitous', meaning: '无处不在的' },
  ]
  let state = createFlashcardSession(cards)
  assert.equal(currentFlashcard(state)?.id, 1)
  assert.equal(state.revealed, false)

  state = revealFlashcard(state)
  assert.equal(state.revealed, true)

  // Forgot on card #1 appends card #1 to the end once for in-round reinforcement
  state = recordFlashcardOutcome(state, 'forgot')
  assert.equal(state.queue.length, 3)
  assert.equal(currentFlashcard(state)?.id, 2)
  assert.equal(state.revealed, false)

  // Instant master ("斩词") on card #2 advances to reinforced card #1
  state = recordFlashcardOutcome(state, 'mastered')
  assert.equal(currentFlashcard(state)?.id, 1)

  // Forgot a second time on card #1 does NOT re-queue again (prevents infinite loop)
  state = recordFlashcardOutcome(state, 'forgot')
  assert.equal(state.completed, true)
  assert.equal(currentFlashcard(state), undefined)
  assert.deepEqual(state.stats, {
    reviewed: 3,
    known: 0,
    fuzzy: 0,
    forgot: 2,
    mastered: 1,
  })
})

test('keyboard shortcut guard blocks inputs, modifiers, and open modals', async () => {
  const { shouldHandleStudyShortcut } = await server.ssrLoadModule('/src/vocab-book.ts')

  assert.equal(shouldHandleStudyShortcut({ key: ' ', ctrlKey: false, metaKey: false, altKey: false, target: { tagName: 'DIV' } }, false), true)
  assert.equal(shouldHandleStudyShortcut({ key: '1', ctrlKey: true, metaKey: false, altKey: false, target: { tagName: 'DIV' } }, false), false)
  assert.equal(shouldHandleStudyShortcut({ key: '1', ctrlKey: false, metaKey: false, altKey: false, target: { tagName: 'INPUT' } }, false), false)
  assert.equal(shouldHandleStudyShortcut({ key: ' ', ctrlKey: false, metaKey: false, altKey: false, target: { tagName: 'TEXTAREA' } }, false), false)
  assert.equal(shouldHandleStudyShortcut({ key: '3', ctrlKey: false, metaKey: false, altKey: false, target: { tagName: 'DIV' } }, true), false)
})

test('multipart file upload preserves FormData boundary and learner perspective headers', async () => {
  const { api } = await server.ssrLoadModule('/src/api/client.ts')
  const originalFetch = globalThis.fetch
  const originalStorage = globalThis.sessionStorage
  globalThis.sessionStorage = {
    getItem: (key) => (key === 'alcor.access_token' ? 'tok-123' : key === 'alcor.act_as_user_id' ? '99' : null),
    removeItem() {},
  }
  try {
    let capturedHeaders
    let capturedBody
    globalThis.fetch = async (url, options) => {
      assert.equal(url, '/api/v1/language/vocab/import-file')
      capturedHeaders = options.headers
      capturedBody = options.body
      return new Response(JSON.stringify({
        data: { created_count: 10, merged_count: 2, skipped_count: 0, total_processed: 12, book: null },
      }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }
    const fd = new FormData()
    fd.append('language_code', 'en')
    fd.append('file', new Blob(['cart n.手推车']), 'cet4.txt')
    const res = await api.importLanguageVocabFile(fd)
    assert.equal(res.created_count, 10)
    assert.equal(capturedHeaders.Authorization, 'Bearer tok-123')
    assert.equal(capturedHeaders['X-Act-As-User'], '99')
    assert.equal(capturedHeaders['Content-Type'], undefined, 'FormData must not be overridden with application/json')
    assert.equal(capturedBody instanceof FormData, true)
  } finally {
    globalThis.fetch = originalFetch
    globalThis.sessionStorage = originalStorage
  }
})

test('flashcard study panel renders semantic lang attributes and read-only mode safely in SSR', async () => {
  const { VocabFlashcardPanel } = await server.ssrLoadModule('/src/vocab-flashcard.tsx')
  const sampleItem = {
    id: 11,
    language_code: 'ru',
    term: 'человек',
    phonetic: 'челове́к',
    part_of_speech: 'сущ. (м.р. одуш.)',
    meaning: '人；人类',
    example: '变格：二格 челове́ка | 复数 лю́ди',
    topic: '俄语名词',
    tags: ['OpenRussian', '高频'],
    books: [{ id: 3, name: '俄语高频名词', cover_color: '#0891b2' }],
    status: 'new',
    proficiency: 15,
    review_count: 0,
    due: true,
    last_reviewed_at: null,
    next_review_at: null,
    created_at: '2026-12-01T00:00:00Z',
    updated_at: '2026-12-01T00:00:00Z',
  }
  const html = renderToStaticMarkup(
    React.createElement(VocabFlashcardPanel, {
      languageCode: 'ru',
      scopeTitle: '俄语高频名词',
      mode: 'due_and_new',
      onModeChange: () => {},
      items: [sampleItem],
      dueTotal: 1,
      newTotal: 1,
      totalInScope: 1,
      loading: false,
      canWrite: false,
      modalOpen: false,
      onReview: async () => {},
      onReloadSession: () => {},
      onExit: () => {},
    }),
  )
  assert.match(html, /lang="ru"/)
  assert.match(html, /человек/)
  assert.match(html, /陪伴只读/)
})

test('wordbook shelf renders total bank card, book progress, and disambiguated actions in SSR', async () => {
  const { VocabBooksShelf } = await server.ssrLoadModule('/src/vocab-shelf.tsx')
  const books = [
    {
      id: 5,
      language_code: 'en',
      name: '大学英语六级高频词 (CET-6)',
      description: '六级核心词',
      source_type: 'builtin',
      catalog_code: 'en_cet6',
      cover_color: '#0284c7',
      daily_goal: 25,
      tags: ['六级', 'CET-6'],
      total_count: 22,
      new_count: 15,
      learning_count: 3,
      familiar_count: 0,
      mastered_count: 4,
      due_count: 18,
      progress_pct: 18.2,
      created_at: '2026-12-01T00:00:00Z',
      updated_at: '2026-12-01T00:00:00Z',
    },
  ]
  const html = renderToStaticMarkup(
    React.createElement(VocabBooksShelf, {
      books,
      totalVocab: 30,
      masteredVocab: 6,
      dueVocab: 20,
      selectedBookId: 5,
      canWrite: true,
      onSelectBook: () => {},
      onStartStudy: () => {},
      onOpenLibrary: () => {},
      onCreateBook: () => {},
      onEditBook: () => {},
      onDeleteBook: () => {},
    }),
  )
  assert.match(html, /大学英语六级高频词 \(CET-6\)/)
  assert.match(html, /全部词库/)
  assert.match(html, /aria-label="编辑单词本 大学英语六级高频词 \(CET-6\)"/)
})

test('vendor helpers filter by group/keyword and infer recommended tags', async () => {
  const { filterVendorFiles, suggestVendorTags } = await server.ssrLoadModule('/src/vocab-book.ts')

  const files = [
    { relative_path: '3.四级/四级新大纲词汇表.xlsx', group: '3.四级', title: '四级新大纲词汇表', format: 'xlsx', size_bytes: 306237 },
    { relative_path: '7.雅思/王陆807雅思词汇写作第2版.xlsx', group: '7.雅思', title: '王陆807雅思词汇写作第2版', format: 'xlsx', size_bytes: 93194 },
    { relative_path: '8.商务英语/BEC中级词汇精选.xlsx', group: '8.商务英语', title: 'BEC中级词汇精选', format: 'xlsx', size_bytes: 167231 },
  ]

  assert.equal(filterVendorFiles(files, undefined, '').length, 3)
  assert.deepEqual(
    filterVendorFiles(files, '7.雅思', '').map((f) => f.title),
    ['王陆807雅思词汇写作第2版'],
  )
  assert.deepEqual(
    filterVendorFiles(files, undefined, 'bec').map((f) => f.title),
    ['BEC中级词汇精选'],
  )

  assert.deepEqual(suggestVendorTags('lilinji/English', '3.四级', '四级新大纲词汇表'), ['四级'])
  assert.deepEqual(suggestVendorTags('lilinji/English', '7.托福', 'TOEFL核心词汇'), ['托福'])
  assert.deepEqual(suggestVendorTags('lilinji/English', '8.商务英语', 'BEC中级词汇精选'), ['工作', '商务英语'])
  assert.deepEqual(suggestVendorTags('Badestrand/russian-dictionary', '根目录', 'nouns'), ['OpenRussian', '俄语高频'])
})

test('wordbook shelf displays local vendor source badge cleanly in SSR', async () => {
  const { VocabBooksShelf } = await server.ssrLoadModule('/src/vocab-shelf.tsx')
  const html = renderToStaticMarkup(
    React.createElement(VocabBooksShelf, {
      books: [
        {
          id: 9,
          language_code: 'en',
          name: '四级新大纲词汇表',
          description: '',
          source_type: 'vendor',
          catalog_code: 'lilinji/English/3.四级/四级新大纲词汇表.xlsx',
          cover_color: '#0284c7',
          daily_goal: 25,
          tags: ['四级'],
          total_count: 3200,
          new_count: 3200,
          learning_count: 0,
          familiar_count: 0,
          mastered_count: 0,
          due_count: 3200,
          progress_pct: 0,
          created_at: '2026-12-02T00:00:00Z',
          updated_at: '2026-12-02T00:00:00Z',
        },
      ],
      totalVocab: 3200,
      masteredVocab: 0,
      dueVocab: 3200,
      canWrite: true,
      onSelectBook: () => {},
      onStartStudy: () => {},
      onOpenLibrary: () => {},
      onCreateBook: () => {},
      onEditBook: () => {},
      onDeleteBook: () => {},
    }),
  )
  assert.match(html, /本地 Vendor/)
  assert.match(html, /四级新大纲词汇表/)
})
