import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'

const server = await createServer({ root: fileURLToPath(new URL('../', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' })
after(() => server.close())
const {
  buildForest,
  visibleMap,
  ancestorPath,
  mapPositions,
  collectRelatedNeighborhood,
  countRelatedStats,
  buildRelationSubgraph,
  mapRadialPositions,
} = await server.ssrLoadModule('/src/knowledge-map.ts')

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

test('multi-hop relation BFS expands cross-domain neighbors and respects type filters', () => {
  const richGraph = {
    categories: [
      { id: 1, name: '数学', color: '#0ea5e9' },
      { id: 2, name: '物理', color: '#f59e0b' },
    ],
    nodes: [
      { id: 1, name: '代数', domain_id: 1 },
      { id: 2, name: '一元一次方程', domain_id: 1, parent_id: 1 },
      { id: 3, name: '函数', domain_id: 1, parent_id: 1 },
      { id: 4, name: '牛顿力学', domain_id: 2 },
      { id: 5, name: '匀加速运动', domain_id: 2, parent_id: 4 },
      { id: 6, name: '动能定理', domain_id: 2, parent_id: 5 },
    ],
    links: [
      { source: 1, target: 2, type: 'contains' },
      { source: 1, target: 3, type: 'contains' },
      { source: 4, target: 5, type: 'contains' },
      { source: 5, target: 6, type: 'contains' },
      { id: 10, source: 2, target: 3, type: 'prerequisite' },
      { id: 11, source: 3, target: 5, type: 'related' },
      { id: 12, source: 5, target: 6, type: 'extends' },
    ],
  }

  // 1-hop around point 3 includes 2 (prerequisite in) and 5 (related out), excludes 6
  const hop1 = collectRelatedNeighborhood(richGraph, 3, { hops: 1 })
  assert.deepEqual([...hop1.nodeIds].sort(), ['2', '3', '5'])
  assert.equal(hop1.hopsByNode.get('5'), 1)

  // 2-hop around point 3 reaches 6 across domains
  const hop2 = collectRelatedNeighborhood(richGraph, 3, { hops: 2 })
  assert.deepEqual([...hop2.nodeIds].sort(), ['2', '3', '5', '6'])
  assert.equal(hop2.hopsByNode.get('6'), 2)

  // Filtering only prerequisite excludes 5 and 6
  const prereqOnly = collectRelatedNeighborhood(richGraph, 3, { hops: 2, types: ['prerequisite'] })
  assert.deepEqual([...prereqOnly.nodeIds].sort(), ['2', '3'])

  // countRelatedStats tracks hidden neighbors accurately
  const visibleOnly3 = new Set(['d1', '1', '3'])
  assert.deepEqual(countRelatedStats(richGraph, 3, visibleOnly3), { total: 2, hidden: 2 })
  assert.deepEqual(countRelatedStats(richGraph, 3, new Set(['d1', '1', '2', '3'])), { total: 2, hidden: 1 })

  // Pinned cross-domain neighbor pulls ONLY its spine cleanly even when domain d2 isn't expanded
  const forest = buildForest(richGraph)
  const vis = visibleMap(forest, new Set(['d1', '1']), 160, '3', hop2.nodeIds)
  assert.ok(vis.nodes.some(e => e.node.id === '5'))
  assert.ok(vis.nodes.some(e => e.node.id === '6'))
  assert.ok(vis.nodes.some(e => e.node.id === 'd2'))

  // Subgraph focuses only on center + reachable neighbors and builds radial coords
  const sub = buildRelationSubgraph(richGraph, forest, 3, { hops: 1 })
  assert.deepEqual(sub.nodes.map(e => e.node.id).sort(), ['2', '3', '5'])
  assert.equal(sub.links.length, 2)
  const radial = mapRadialPositions(sub.nodes)
  assert.deepEqual(radial.get('3'), { x: 0, y: 0 })
  assert.ok(radial.get('5').x !== 0 || radial.get('5').y !== 0)
})
