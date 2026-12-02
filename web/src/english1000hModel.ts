export function safeLessonUrlTransform(value: string): string {
  const raw = String(value || '').trim()
  if (!raw) return ''
  if (raw.startsWith('alcor-audio://') || raw.startsWith('alcor-img://')) {
    return raw
  }
  try {
    const parsed = new URL(raw)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:' ? parsed.href : ''
  } catch {
    return ''
  }
}

export function extractAssetPathFromScheme(url: string, prefix: 'alcor-audio://' | 'alcor-img://'): string | null {
  if (!url.startsWith(prefix)) return null
  const rel = url.slice(prefix.length).trim()
  if (!rel || rel.includes('..') || rel.includes('\\') || rel.startsWith('/')) {
    return null
  }
  return rel
}

export function parsePhoneticCode(raw: string): string | null {
  const text = String(raw || '').trim()
  if (text.startsWith('⟦') && text.endsWith('⟧') && text.length > 2) {
    return text.slice(1, -1)
  }
  return null
}

export function splitPracticeSentences(text: string): string[] {
  const clean = String(text || '').replace(/\r\n/g, '\n').trim()
  if (!clean) return []
  const chunks: string[] = []
  for (const para of clean.split(/\n+/)) {
    const line = para.trim()
    if (!line) continue
    const parts = line.match(/[^.!?]+[.!?]+(?:\s+|$)|[^.!?]+$/g) || [line]
    for (const part of parts) {
      const s = part.trim()
      if (s) chunks.push(s)
    }
  }
  return chunks
}

export function nextMilestoneProgress(totalHours: number, nextMilestoneHours: number): number {
  if (!Number.isFinite(nextMilestoneHours) || nextMilestoneHours <= 0) return 0
  if (!Number.isFinite(totalHours) || totalHours <= 0) return 0
  return Math.max(0, Math.min(100, Math.round((totalHours / nextMilestoneHours) * 100)))
}

export function formatHoursProgress(totalMinutes: number, targetHours = 1000): string {
  const mins = Math.max(0, Number.isFinite(totalMinutes) ? Math.floor(totalMinutes) : 0)
  const hours = (mins / 60).toFixed(1)
  return `${hours} / ${targetHours} 小时（共 ${mins} 分钟）`
}
