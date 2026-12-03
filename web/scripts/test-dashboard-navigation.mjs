import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'

const server = await createServer({
  root: fileURLToPath(new URL('../', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: 'custom',
})
after(() => server.close())

const {
  computeUnlearnedPoints,
  dashboardLinks,
  filterMasteriesByLevel,
  parseBoolFlag,
  parseLanguageTab,
  parseMasteryLevel,
  parsePositiveInt,
  parseProfileTab,
  resolvePieLevel,
  resolveRadarDomainId,
} = await server.ssrLoadModule('/src/dashboard-navigation.ts')

test('parsers validate query parameters safely', () => {
  for (const bad of [null, undefined, '', '0', '-3', '1.5', '1e2', '9007199254740992', 'abc']) {
    assert.equal(parsePositiveInt(bad), undefined)
  }
  assert.equal(parsePositiveInt('42'), 42)

  for (const bad of [null, undefined, '', '-1', '5', '01', 'high']) {
    assert.equal(parseMasteryLevel(bad), undefined)
  }
  for (const lvl of [0, 1, 2, 3, 4]) {
    assert.equal(parseMasteryLevel(String(lvl)), lvl)
  }

  assert.equal(parseBoolFlag('1'), true)
  assert.equal(parseBoolFlag('true'), true)
  assert.equal(parseBoolFlag('0'), false)
  assert.equal(parseBoolFlag(null), false)

  assert.equal(parseProfileTab('subjects'), 'subjects')
  assert.equal(parseProfileTab('family'), 'family')
  assert.equal(parseProfileTab('unknown'), 'profile')

  assert.equal(parseLanguageTab('grammar', 'ru'), 'grammar')
  assert.equal(parseLanguageTab('english-1000h', 'en'), 'english-1000h')
  assert.equal(parseLanguageTab('english-1000h', 'ru'), 'vocab')
  assert.equal(parseLanguageTab('bad', 'en'), 'vocab')
})

test('dashboardLinks builds canonical deep-link URLs', () => {
  assert.equal(dashboardLinks.profile('subjects'), '/profile?tab=subjects')
  assert.equal(dashboardLinks.mastery(), '/mastery')
  assert.equal(dashboardLinks.mastery({ due: true }), '/mastery?due=1')
  assert.equal(dashboardLinks.mastery({ level: 0 }), '/mastery?level=0')
  assert.equal(dashboardLinks.learning(), '/learning')
  assert.equal(dashboardLinks.learning(15), '/learning?log=15')
  assert.equal(dashboardLinks.graph(), '/graph')
  assert.equal(dashboardLinks.graph({ domainId: 3 }), '/graph?domain=3')
  assert.equal(dashboardLinks.graph({ pointId: 9, tab: 'practice' }), '/graph?point=9&tab=practice')
  assert.equal(dashboardLinks.language({ lang: 'en', tab: 'vocab', due: true }), '/language?lang=en&tab=vocab&due=1')
  assert.equal(dashboardLinks.language({ lang: 'en', tab: 'english-1000h' }), '/language?lang=en&tab=english-1000h')
})

test('ECharts radar and pie click resolvers identify clicked domain or level', () => {
  const domains = [
    { domain_id: 10, name: '数学' },
    { domain_id: 12, name: '英语' },
    { domain_id: 15, name: '物理' },
  ]
  assert.equal(resolveRadarDomainId({ name: '英语', componentType: 'radar' }, domains), 12)
  assert.equal(resolveRadarDomainId({ name: '  数学  ' }, domains), 10)
  assert.equal(resolveRadarDomainId({ dimensionIndex: 2 }, domains), 15)
  assert.equal(resolveRadarDomainId({ name: '掌握度' }, domains), undefined)
  assert.equal(resolveRadarDomainId({ name: '掌握度' }, [{ domain_id: 10, name: '数学' }]), 10)

  const levelNames = ['未学习', '入门', '理解', '熟练', '精通']
  assert.equal(resolvePieLevel({ data: { level: 3 }, name: '熟练' }, levelNames), 3)
  assert.equal(resolvePieLevel({ name: '精通' }, levelNames), 4)
  assert.equal(resolvePieLevel({ name: '未学习' }, levelNames), 0)
  assert.equal(resolvePieLevel({ name: '未知' }, levelNames), undefined)
})

test('filterMasteriesByLevel and computeUnlearnedPoints slice levels accurately', () => {
  const masteries = [
    { point_id: 1, level: 1 },
    { point_id: 2, level: 4 },
    { point_id: 3, level: 1 },
  ]
  assert.deepEqual(filterMasteriesByLevel(masteries, 1).map((m) => m.point_id), [1, 3])
  assert.deepEqual(filterMasteriesByLevel(masteries, undefined).map((m) => m.point_id), [1, 2, 3])

  const points = [{ id: 1, name: 'A' }, { id: 2, name: 'B' }, { id: 3, name: 'C' }, { id: 4, name: 'D' }]
  assert.deepEqual(computeUnlearnedPoints(points, masteries).map((p) => p.id), [4])
})
