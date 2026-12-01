import type { Graph } from './api/client'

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

export function visibleMap(forest: KnowledgeForest, expanded: Set<string>, limit = 160, focus?: string) {
  const nodes: { node: MapNode; depth: number }[] = []
  const seen = new Set<string>()
  let truncated = false
  const priority = new Set(focus ? ancestorPath(forest, focus) : [])
  const ordered = (ids: string[]) => [...ids].sort((left, right) => Number(priority.has(right)) - Number(priority.has(left)))
  const visit = (id: string, depth: number) => {
    if (seen.has(id)) return
    if (nodes.length >= limit) { truncated = true; return }
    const node = forest.get(id)
    if (!node) return
    seen.add(id)
    nodes.push({ node, depth })
    if (expanded.has(id)) ordered(node.children).forEach(child => visit(child, depth + 1))
  }
  ordered([...forest.values()].filter(node => !node.parent).map(node => node.id)).forEach(id => visit(id, 0))
  return { nodes, truncated }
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
