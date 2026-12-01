import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'

const server = await createServer({ root: fileURLToPath(new URL('../', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' })
after(() => server.close())
const { groupPlan, taskLink, parsePoint, parseKnowledgeTab, resolvePlanPoint } = await server.ssrLoadModule('/src/study-plan.ts')
const graph = { nodes: [{ id: 1, name: '分数', domain_id: 1 }], links: [], categories: [{ id: 1, name: '数学' }] }
const task = { title: '理解分数', day: 1, duration_minutes: 10, done: false, point_id: 1, action: 'explain' }

test('grouping preserves source indexes for updates while ordering days and totaling minutes', () => {
  const items = [{ ...task, day: 2 }, { ...task, done: true }, { ...task, duration_minutes: 5 }]
  const groups = groupPlan(items)
  assert.deepEqual(groups.map(group => [group.day, group.minutes, group.completed]), [[1, 15, 1], [2, 10, 0]])
  assert.deepEqual(groups[0].items.map(entry => entry.index), [1, 2])
  assert.equal(groups[1].items[0].index, 0)
  assert.equal(items[0].day, 2)
  assert.deepEqual(groupPlan([]), [])
})

test('task links select the correct learning tab and legacy tasks have no fabricated target', () => {
  for (const [action, tab] of [['read', 'read'], ['explain', 'explain'], ['practice', 'practice'], ['review', 'practice']]) {
    assert.equal(taskLink({ ...task, action }), `/graph?point=1&tab=${tab}`)
  }
  assert.equal(taskLink({ ...task, point_id: undefined, action: undefined }), undefined)
  assert.equal(taskLink({ ...task, point_id: -1 }), undefined)
})

test('navigation rejects malformed IDs and unsafe tabs; prefill stays in the intended learner', () => {
  for (const value of [null, '', '0', '-1', '1.5', '1e2', '9007199254740992', 'javascript:alert(1)']) assert.equal(parsePoint(value), undefined)
  assert.equal(parsePoint('123'), 123)
  assert.equal(parseKnowledgeTab('practice'), 'practice')
  assert.equal(parseKnowledgeTab('explain'), 'explain')
  assert.equal(parseKnowledgeTab('https://example.test'), 'read')
  assert.equal(resolvePlanPoint('1', '42', 42, graph), 1)
  assert.equal(resolvePlanPoint('1', '42', 43, graph), undefined)
  assert.equal(resolvePlanPoint('999', null, 42, graph), undefined)
})

test('plan rendering shows budgets, actions and navigation; deleted targets and legacy plans remain usable', async () => {
  const { createElement } = await import('react')
  const { renderToStaticMarkup } = await import('react-dom/server')
  const { MemoryRouter } = await import('react-router-dom')
  const { AIPlanTasks } = await server.ssrLoadModule('/src/ai-plan.tsx')
  const artifact = { plan_items: [task], plan_settings: { goal: '掌握分数', days: 7, daily_minutes: 20, points: [{ id: 1, name: '分数' }] } }
  const render = (plan, source = graph, canWrite = true) => renderToStaticMarkup(createElement(MemoryRouter, null, createElement(AIPlanTasks, { artifact: plan, graph: source, canWrite, pending: false, onUpdate() {} })))
  const html = render(artifact)
  assert.match(html, /掌握分数/)
  assert.match(html, /10 \/ 20/)
  assert.match(html, /AI 图解/)
  assert.match(html, /href="\/graph\?point=1&amp;tab=explain"/)
  const hidden = render(artifact, { ...graph, nodes: [] })
  assert.match(hidden, /知识点已删除或不可访问/)
  assert.doesNotMatch(hidden, /href="\/graph/)
  const legacy = render({ plan_items: [{ title: '旧任务', day: 1, duration_minutes: 30, done: true, learning_log_id: 1 }] })
  assert.match(legacy, /旧任务/)
  assert.match(legacy, /已记入学习记录/)
  assert.doesNotMatch(legacy, /href="\/graph/)
  const readonly = render(artifact, graph, false)
  assert.match(readonly, /<input(?=[^>]*type="checkbox")(?=[^>]*disabled)[^>]*>/)
  assert.match(readonly, /<button[^>]*disabled[^>]*>.*?完成并记入学习记录/s)
})
