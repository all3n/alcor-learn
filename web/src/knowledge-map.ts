import type { Graph } from './api/client'

export type RelationKind = 'contains' | 'prerequisite' | 'related' | 'extends'
export const NON_CONTAINS_RELATIONS: RelationKind[] = ['prerequisite', 'related', 'extends']

export type MapNode = {
  id: string
  name: string
  parent?: string
  pointId?: number
  color: string
  domainId: number
  mastery?: number | null
  children: string[]
}
export type KnowledgeForest = Map<string, MapNode>

export function buildForest(graph: Graph): KnowledgeForest {
  const forest: KnowledgeForest = new Map()
  for (const domain of graph.categories) forest.set(`d${domain.id}`, { id: `d${domain.id}`, name: domain.name, domainId: domain.id, color: domain.color, children: [] })
  for (const point of graph.nodes) {
    const domain = forest.get(`d${point.domain_id}`)
    if (domain) forest.set(String(point.id), { id: String(point.id), pointId: point.id, name: point.name, domainId: point.domain_id, parent: point.parent_id ? String(point.parent_id) : domain.id, color: domain.color, mastery: point.mastery, children: [] })
  }
  for (const point of graph.nodes) {
    const node = forest.get(String(point.id))
    if (!node) continue
    const seen = new Set([node.id])
    let parent = forest.get(node.parent || '')
    while (parent?.pointId) {
      if (seen.has(parent.id)) { node.parent = `d${point.domain_id}`; break }
      seen.add(parent.id)
      parent = forest.get(parent.parent || '')
    }
    if (forest.get(node.parent || '')?.domainId !== point.domain_id) node.parent = `d${point.domain_id}`
  }
  for (const node of forest.values()) if (node.parent) forest.get(node.parent)?.children.push(node.id)
  return forest
}

export function ancestorPath(forest: KnowledgeForest, id: string): string[] {
  const path: string[] = []
  const seen = new Set<string>()
  let current: string | undefined = id
  while (current && forest.has(current) && !seen.has(current)) {
    seen.add(current)
    path.unshift(current)
    current = forest.get(current)?.parent
  }
  return path
}

export function collectRelatedNeighborhood(
  graph: Graph,
  centerPointId: number,
  options: { hops?: 1 | 2; types?: Iterable<string> } = {},
) {
  const hops = options.hops === 2 ? 2 : 1
  const allowed = new Set(options.types ?? NON_CONTAINS_RELATIONS)
  const validNodeIds = new Set(graph.nodes.map(n => n.id))
  const centerKey = String(centerPointId)
  const hopsByNode = new Map<string, number>()
  const nodeIds = new Set<string>()
  const visitedNumeric = new Set<number>()

  if (validNodeIds.has(centerPointId)) {
    visitedNumeric.add(centerPointId)
    nodeIds.add(centerKey)
    hopsByNode.set(centerKey, 0)
  }

  let frontier: number[] = validNodeIds.has(centerPointId) ? [centerPointId] : []
  for (let step = 1; step <= hops && frontier.length > 0; step++) {
    const next: number[] = []
    for (const current of frontier) {
      for (const link of graph.links) {
        if (link.type === 'contains' || !allowed.has(link.type)) continue
        const other = link.source === current ? link.target : link.target === current ? link.source : null
        if (other === null || !validNodeIds.has(other) || visitedNumeric.has(other)) continue
        visitedNumeric.add(other)
        const key = String(other)
        nodeIds.add(key)
        hopsByNode.set(key, step)
        next.push(other)
      }
    }
    frontier = next
  }

  const links = graph.links.filter(link =>
    link.type !== 'contains' &&
    allowed.has(link.type) &&
    nodeIds.has(String(link.source)) &&
    nodeIds.has(String(link.target)),
  )
  return { nodeIds, hopsByNode, links }
}

export function countRelatedStats(
  graph: Graph,
  pointId: number,
  visibleIds: Set<string>,
  types?: Iterable<string>,
): { total: number; hidden: number } {
  const allowed = new Set(types ?? NON_CONTAINS_RELATIONS)
  const neighbors = new Set<string>()
  for (const link of graph.links) {
    if (link.type === 'contains' || !allowed.has(link.type)) continue
    const other = link.source === pointId ? link.target : link.target === pointId ? link.source : null
    if (other !== null) neighbors.add(String(other))
  }
  let hidden = 0
  for (const id of neighbors) {
    if (!visibleIds.has(id)) hidden++
  }
  return { total: neighbors.size, hidden }
}

export function visibleMap(
  forest: KnowledgeForest,
  expanded: Set<string>,
  limit = 160,
  focus?: string,
  pinned?: Set<string>,
) {
  const nodes: { node: MapNode; depth: number }[] = []
  const seen = new Set<string>()
  let truncated = false
  const priority = new Set(focus ? ancestorPath(forest, focus) : [])
  const pinnedAncestors = new Set<string>()
  if (pinned) {
    for (const id of pinned) {
      for (const anc of ancestorPath(forest, id)) {
        pinnedAncestors.add(anc)
        priority.add(anc)
      }
    }
  }
  const ordered = (ids: string[]) => [...ids].sort((left, right) => Number(priority.has(right)) - Number(priority.has(left)))
  const visit = (id: string, depth: number) => {
    if (seen.has(id)) return
    if (nodes.length >= limit) { truncated = true; return }
    const node = forest.get(id)
    if (!node) return
    seen.add(id)
    nodes.push({ node, depth })
    if (expanded.has(id)) {
      ordered(node.children).forEach(child => visit(child, depth + 1))
    } else if (pinnedAncestors.has(id)) {
      ordered(node.children.filter(child => pinnedAncestors.has(child))).forEach(child => visit(child, depth + 1))
    }
  }
  ordered([...forest.values()].filter(node => !node.parent).map(node => node.id)).forEach(id => visit(id, 0))
  return { nodes, truncated }
}

export function buildRelationSubgraph(
  graph: Graph,
  forest: KnowledgeForest,
  centerPointId: number,
  options: { hops?: 1 | 2; types?: Iterable<string>; includeContains?: boolean } = {},
) {
  const neighborhood = collectRelatedNeighborhood(graph, centerPointId, options)
  const nodes: { node: MapNode; hop: number }[] = []
  for (const id of neighborhood.nodeIds) {
    const entry = forest.get(id)
    if (!entry) continue
    nodes.push({ node: entry, hop: neighborhood.hopsByNode.get(id) ?? 0 })
  }
  nodes.sort((a, b) => a.hop - b.hop || Number(a.node.id) - Number(b.node.id))
  const links = graph.links.filter((link) => {
    if (!neighborhood.nodeIds.has(String(link.source)) || !neighborhood.nodeIds.has(String(link.target))) {
      return false
    }
    if (link.type === 'contains') return Boolean(options.includeContains)
    const allowed = new Set(options.types ?? NON_CONTAINS_RELATIONS)
    return allowed.has(link.type)
  })
  return { nodes, links, nodeIds: neighborhood.nodeIds, hopsByNode: neighborhood.hopsByNode }
}

export function mapRadialPositions(nodes: { node: MapNode; hop: number }[]) {
  const positions = new Map<string, { x: number; y: number }>()
  const byHop = new Map<number, MapNode[]>()
  for (const entry of nodes) {
    const list = byHop.get(entry.hop) || []
    list.push(entry.node)
    byHop.set(entry.hop, list)
  }
  for (const [hop, list] of byHop.entries()) {
    if (hop === 0) {
      for (const n of list) positions.set(n.id, { x: 0, y: 0 })
      continue
    }
    const radius = hop === 1 ? 230 : 410
    list.forEach((n, idx) => {
      const angle = (2 * Math.PI * idx) / list.length - Math.PI / 2
      positions.set(n.id, {
        x: Math.round(Math.cos(angle) * radius),
        y: Math.round(Math.sin(angle) * radius),
      })
    })
  }
  return positions
}

export function mapPositions(nodes: { node: MapNode; depth: number }[]) {
  const positions = new Map<string, { x: number; y: number }>()
  let leaf = 0
  for (let index = nodes.length - 1; index >= 0; index--) {
    const { node, depth } = nodes[index]
    const children = node.children.map(id => positions.get(id)).filter((position): position is { x: number; y: number } => Boolean(position))
    const y = children.length ? children.reduce((sum, child) => sum + child.y, 0) / children.length : leaf++ * 80
    positions.set(node.id, { x: depth * 240, y })
  }
  return positions
}

export const relationLabels: Record<string, string> = { contains: '层级', prerequisite: '前置', related: '相关', extends: '延伸' }
