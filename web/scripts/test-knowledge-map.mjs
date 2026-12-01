import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'

const server = await createServer({ root: fileURLToPath(new URL('../', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' })
after(() => server.close())
const { buildForest, visibleMap, ancestorPath, mapPositions } = await server.ssrLoadModule('/src/knowledge-map.ts')
const graph = { categories: [{ id: 1, name: '数学', color: '#123456' }], nodes: [{ id: 1, name: '代数', domain_id: 1 }, { id: 2, name: '方程', domain_id: 1, parent_id: 1 }, { id: 3, name: '解方程', domain_id: 1, parent_id: 2 }], links: [] }
test('progressive expansion and collapse preserve ancestor navigation', () => {
  const forest = buildForest(graph)
  assert.deepEqual(visibleMap(forest, new Set(['d1'])).nodes.map(entry => entry.node.id), ['d1', '1'])
  assert.deepEqual(visibleMap(forest, new Set(['d1', '1'])).nodes.map(entry => entry.node.id), ['d1', '1', '2'])
  assert.deepEqual(ancestorPath(forest, '3'), ['d1', '1', '2', '3'])
  assert.equal(visibleMap(forest, new Set(['d1', '2'])).nodes.length, 2)
})
test('orphan and cycle nodes remain reachable; visible nodes are bounded', () => {
  const forest = buildForest({ ...graph, nodes: [{ ...graph.nodes[0], parent_id: 2 }, { ...graph.nodes[1], parent_id: 1 }, { ...graph.nodes[2], parent_id: 999 }] })
  for (const id of ['1', '2', '3']) assert.equal(ancestorPath(forest, id)[0], 'd1')
  const visible = visibleMap(forest, new Set(forest.keys()), 2)
  assert.equal(visible.nodes.length, 2)
  assert.equal(visible.truncated, true)
})
test('cross-domain parent links cannot move a point into another domain', () => {
  const forest = buildForest({ ...graph, categories: [...graph.categories, { id: 2, name: '物理', color: '#123456' }], nodes: [...graph.nodes, { id: 4, name: '力学', domain_id: 2, parent_id: 1 }] })
  assert.deepEqual(ancestorPath(forest, '4'), ['d2', '4'])
})
test('search focus remains visible when the chart reaches its node cap', () => {
  const forest = buildForest({ ...graph, nodes: Array.from({ length: 200 }, (_, index) => ({ id: index + 1, name: `知识点${index}`, domain_id: 1 })) })
  const visible = visibleMap(forest, new Set(['d1']), 160, '200')
  assert.ok(visible.nodes.some(entry => entry.node.id === '200'))
  const positions = mapPositions(visible.nodes)
  assert.equal(positions.get('d1').x, 0)
  assert.equal(positions.get('200').x, 240)
})
