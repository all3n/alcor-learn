import type { AIArtifact, Graph } from './api/client'

export type PlanItem = AIArtifact['plan_items'][number]
export type KnowledgeTab = 'read' | 'explain' | 'practice'

export const actionLabels = { read: '阅读理解', explain: 'AI 图解', practice: '巩固练习', review: '复习回顾' }

export function parsePoint(value: string | null) {
  if (!value || !/^[1-9]\d*$/.test(value)) return undefined
  const id = Number(value)
  return Number.isSafeInteger(id) ? id : undefined
}

export function parseKnowledgeTab(value: string | null): KnowledgeTab {
  return value === 'explain' || value === 'practice' ? value : 'read'
}

export function resolvePlanPoint(value: string, learner: string | null, perspective: number | undefined, graph: Graph) {
  if (learner !== null && learner !== String(perspective)) return undefined
  const id = parsePoint(value)
  return graph.nodes.find(point => point.id === id)?.id
}

export function taskLink(item: PlanItem) {
  if (!parsePoint(String(item.point_id || ''))) return undefined
  const tab = item.action === 'explain' ? 'explain' : item.action === 'practice' || item.action === 'review' ? 'practice' : 'read'
  return `/graph?point=${item.point_id}&tab=${tab}`
}

export function groupPlan(items: PlanItem[]) {
  const days = new Map<number, { day: number; minutes: number; completed: number; items: { item: PlanItem; index: number }[] }>()
  items.forEach((item, index) => {
    const group = days.get(item.day) || { day: item.day, minutes: 0, completed: 0, items: [] }
    group.minutes += item.duration_minutes
    group.completed += Number(item.done)
    group.items.push({ item, index })
    days.set(item.day, group)
  })
  return [...days.values()].sort((first, second) => first.day - second.day)
}
