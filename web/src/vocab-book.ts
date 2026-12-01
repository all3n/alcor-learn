import type { LanguageVendorFile, VocabReviewOutcome } from './api/client'

export interface ParsedVocabPreviewItem {
  term: string
  phonetic: string
  part_of_speech: string
  meaning: string
  example: string
}

export interface ParsedVocabPreviewResult {
  items: ParsedVocabPreviewItem[]
  skipped: number
}

const headerKeywords = new Set(['单词', '词汇', '词条', '英文', 'word', 'term', 'headword', 'bare'])
const txtPOSLinePattern = /^([A-Za-z][A-Za-z0-9\s'’./-]{0,60}?)\s+((?:n|v|vt|vi|adj|adv|prep|conj|pron|num|art|int|interj|aux|abbr|phr|pl|modal)\.\s*.*)$/
const txtPhoneticLinePattern = /^([A-Za-z][A-Za-z0-9\s'’./-]{0,60}?)\s+(\[[^\]]+\]|\/[^/]+\/)\s+(.+)$/
const leadingPOSPattern = /^\s*([a-zA-Z]{1,6}\.)/

export function normalizeTagsInput(raw: string[]): string[] {
  const out: string[] = []
  const seen = new Set<string>()
  for (const entry of raw) {
    for (const part of String(entry || '').split(/[,，]/)) {
      const cleaned = part.trim().slice(0, 32)
      if (!cleaned) continue
      const key = cleaned.toLowerCase()
      if (seen.has(key)) continue
      seen.add(key)
      out.push(cleaned)
      if (out.length >= 12) return out
    }
  }
  return out
}

function extractLeadingPOS(meaning: string): string {
  const match = leadingPOSPattern.exec(meaning)
  return match ? match[1].toLowerCase() : ''
}

export function parsePastedVocabPreview(rawText: string): ParsedVocabPreviewResult {
  const lines = String(rawText || '')
    .replace(/\r\n/g, '\n')
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0 && !line.startsWith('#'))

  if (lines.length === 0) return { items: [], skipped: 0 }

  const items: ParsedVocabPreviewItem[] = []
  let skipped = 0

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const delim = line.includes('\t') ? '\t' : line.includes('|') ? '|' : null

    if (delim) {
      const cols = line.split(delim).map((c) => c.trim())
      if (i === 0 && cols[0] && headerKeywords.has(cols[0].toLowerCase())) {
        continue
      }
      if (cols.length < 2 || !cols[0] || !cols[cols.length >= 4 ? 3 : cols.length - 1]) {
        skipped++
        continue
      }
      if (cols.length === 2) {
        items.push({ term: cols[0], phonetic: '', part_of_speech: extractLeadingPOS(cols[1]), meaning: cols[1], example: '' })
      } else if (cols.length === 3) {
        const secondIsPhonetic = (cols[1].startsWith('/') && cols[1].endsWith('/')) || (cols[1].startsWith('[') && cols[1].endsWith(']'))
        items.push({
          term: cols[0],
          phonetic: secondIsPhonetic ? cols[1] : '',
          part_of_speech: secondIsPhonetic ? extractLeadingPOS(cols[2]) : cols[1],
          meaning: cols[2],
          example: '',
        })
      } else {
        items.push({
          term: cols[0],
          phonetic: cols[1],
          part_of_speech: cols[2] || extractLeadingPOS(cols[3]),
          meaning: cols[3],
          example: cols[4] || '',
        })
      }
      continue
    }

    const phonMatch = txtPhoneticLinePattern.exec(line)
    if (phonMatch) {
      items.push({
        term: phonMatch[1].trim(),
        phonetic: phonMatch[2].trim(),
        part_of_speech: extractLeadingPOS(phonMatch[3]),
        meaning: phonMatch[3].trim(),
        example: '',
      })
      continue
    }

    const posMatch = txtPOSLinePattern.exec(line)
    if (posMatch) {
      items.push({
        term: posMatch[1].trim(),
        phonetic: '',
        part_of_speech: extractLeadingPOS(posMatch[2]),
        meaning: posMatch[2].trim(),
        example: '',
      })
      continue
    }

    const spaceIdx = line.indexOf(' ')
    if (spaceIdx > 0) {
      const term = line.slice(0, spaceIdx).trim()
      const meaning = line.slice(spaceIdx + 1).trim()
      if (term && meaning) {
        if (i === 0 && headerKeywords.has(term.toLowerCase())) continue
        items.push({ term, phonetic: '', part_of_speech: extractLeadingPOS(meaning), meaning, example: '' })
        continue
      }
    }
    skipped++
  }

  return { items, skipped }
}

export interface FlashcardStats {
  reviewed: number
  known: number
  fuzzy: number
  forgot: number
  mastered: number
}

export interface FlashcardSessionState<T extends { id: number }> {
  queue: T[]
  index: number
  revealed: boolean
  completed: boolean
  requeuedIds: number[]
  stats: FlashcardStats
}

export function createFlashcardSession<T extends { id: number }>(cards: T[]): FlashcardSessionState<T> {
  return {
    queue: [...cards],
    index: 0,
    revealed: false,
    completed: cards.length === 0,
    requeuedIds: [],
    stats: { reviewed: 0, known: 0, fuzzy: 0, forgot: 0, mastered: 0 },
  }
}

export function currentFlashcard<T extends { id: number }>(state: FlashcardSessionState<T>): T | undefined {
  if (state.completed || state.index >= state.queue.length) return undefined
  return state.queue[state.index]
}

export function revealFlashcard<T extends { id: number }>(state: FlashcardSessionState<T>): FlashcardSessionState<T> {
  if (state.completed || state.revealed) return state
  return { ...state, revealed: true }
}

export function recordFlashcardOutcome<T extends { id: number }>(
  state: FlashcardSessionState<T>,
  outcome: VocabReviewOutcome,
): FlashcardSessionState<T> {
  const card = currentFlashcard(state)
  if (!card) return state

  const nextQueue = [...state.queue]
  const nextRequeued = [...state.requeuedIds]

  if (outcome === 'forgot' && !nextRequeued.includes(card.id)) {
    nextQueue.push(card)
    nextRequeued.push(card.id)
  }

  const nextIndex = state.index + 1
  const completed = nextIndex >= nextQueue.length
  return {
    queue: nextQueue,
    index: nextIndex,
    revealed: false,
    completed,
    requeuedIds: nextRequeued,
    stats: {
      reviewed: state.stats.reviewed + 1,
      known: state.stats.known + (outcome === 'known' ? 1 : 0),
      fuzzy: state.stats.fuzzy + (outcome === 'fuzzy' ? 1 : 0),
      forgot: state.stats.forgot + (outcome === 'forgot' ? 1 : 0),
      mastered: state.stats.mastered + (outcome === 'mastered' ? 1 : 0),
    },
  }
}

export interface ShortcutKeyEventLike {
  key: string
  ctrlKey?: boolean
  metaKey?: boolean
  altKey?: boolean
  target?: {
    tagName?: string
    isContentEditable?: boolean
    closest?: (selector: string) => unknown
  } | null
}

const interactiveTags = new Set(['INPUT', 'TEXTAREA', 'SELECT'])

export function shouldHandleStudyShortcut(event: ShortcutKeyEventLike, modalOpen = false): boolean {
  if (modalOpen) return false
  if (event.ctrlKey || event.metaKey || event.altKey) return false
  const target = event.target
  if (target) {
    const tag = String(target.tagName || '').toUpperCase()
    if (interactiveTags.has(tag) || target.isContentEditable) return false
    if (typeof target.closest === 'function' && target.closest('.ant-modal, .ant-drawer, [role="dialog"]')) {
      return false
    }
  }
  return event.key === ' ' || event.key === '1' || event.key === '2' || event.key === '3' || event.key === '4'
}

export function filterVendorFiles(
  files: LanguageVendorFile[],
  group?: string,
  keyword?: string,
): LanguageVendorFile[] {
  const kw = String(keyword || '').trim().toLowerCase()
  return files.filter((file) => {
    if (group && file.group !== group) return false
    if (!kw) return true
    return (
      file.title.toLowerCase().includes(kw) ||
      file.relative_path.toLowerCase().includes(kw) ||
      file.group.toLowerCase().includes(kw)
    )
  })
}

export function suggestVendorTags(repo: string, group: string, title: string): string[] {
  const combined = `${group} ${title}`.toLowerCase()
  if (repo.toLowerCase().includes('russian-dictionary')) {
    return ['OpenRussian', '俄语高频']
  }
  const tags: string[] = []
  if (combined.includes('四级') || combined.includes('cet4') || combined.includes('cet-4')) tags.push('四级')
  if (combined.includes('六级') || combined.includes('cet6') || combined.includes('cet-6')) tags.push('六级')
  if (combined.includes('托福') || combined.includes('toefl')) tags.push('托福')
  if (combined.includes('雅思') || combined.includes('ielts')) tags.push('雅思')
  if (combined.includes('商务') || combined.includes('bec') || combined.includes('职场') || combined.includes('工作')) {
    tags.push('工作', '商务英语')
  }
  if (combined.includes('考研')) tags.push('考研')
  if (combined.includes('新概念')) tags.push('新概念')
  if (combined.includes('it') || combined.includes('java') || combined.includes('python') || combined.includes('计算机')) {
    tags.push('工作', 'IT英语')
  }
  if (tags.length === 0 && group && group !== '根目录') {
    tags.push(group.replace(/^\d+\./, '').slice(0, 24))
  }
  return normalizeTagsInput(tags)
}
