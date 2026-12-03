export type ProfileTab = 'profile' | 'subjects' | 'family'
export type LanguageTab = 'vocab' | 'grammar' | 'english-1000h'
export type MasteryLevel = 0 | 1 | 2 | 3 | 4
export type KnowledgeTab = 'read' | 'explain' | 'practice'

/** Parses a positive safe integer query parameter cleanly, rejecting floats, exponents, and <= 0 values. */
export function parsePositiveInt(raw: string | null | undefined): number | undefined {
  if (!raw || !/^[1-9]\d*$/.test(raw)) return undefined
  const value = Number(raw)
  return Number.isSafeInteger(value) && value > 0 ? value : undefined
}

/** Parses a mastery level query parameter ('0' through '4'). */
export function parseMasteryLevel(raw: string | null | undefined): MasteryLevel | undefined {
  if (!raw || !/^[0-4]$/.test(raw)) return undefined
  return Number(raw) as MasteryLevel
}

/** Parses a boolean flag query parameter ('1' or 'true'). */
export function parseBoolFlag(raw: string | null | undefined): boolean {
  return raw === '1' || raw === 'true'
}

/** Parses a profile tab query parameter, defaulting to 'profile'. */
export function parseProfileTab(raw: string | null | undefined): ProfileTab {
  if (raw === 'subjects' || raw === 'family') return raw
  return 'profile'
}

/** Parses a language sub-tab query parameter; english-1000h falls back to 'vocab' when languageCode is non-English. */
export function parseLanguageTab(raw: string | null | undefined, languageCode?: string): LanguageTab {
  if (raw === 'grammar') return 'grammar'
  if (raw === 'english-1000h' && (!languageCode || languageCode === 'en')) return 'english-1000h'
  return 'vocab'
}

function withQuery(path: string, params: Record<string, string | number | undefined>) {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      search.set(key, String(value))
    }
  }
  const qs = search.toString()
  return qs ? `${path}?${qs}` : path
}

/** Canonical deep-link route builders used across Dashboard cards, charts, and lists. */
export const dashboardLinks = {
  profile(tab?: ProfileTab) {
    return withQuery('/profile', { tab })
  },
  mastery(opts?: { due?: boolean; level?: MasteryLevel }) {
    return withQuery('/mastery', {
      due: opts?.due ? '1' : undefined,
      level: opts?.level !== undefined ? opts.level : undefined,
    })
  },
  learning(logId?: number) {
    return withQuery('/learning', { log: logId && logId > 0 ? logId : undefined })
  },
  graph(opts?: { domainId?: number; pointId?: number; tab?: KnowledgeTab }) {
    return withQuery('/graph', {
      domain: opts?.domainId && opts.domainId > 0 ? opts.domainId : undefined,
      point: opts?.pointId && opts.pointId > 0 ? opts.pointId : undefined,
      tab: opts?.tab,
    })
  },
  language(opts?: { lang?: string; tab?: LanguageTab; due?: boolean }) {
    return withQuery('/language', {
      lang: opts?.lang,
      tab: opts?.tab,
      due: opts?.due ? '1' : undefined,
    })
  },
}

/** Resolves a domain_id from an ECharts radar chart click event (axis indicator or point click). */
export function resolveRadarDomainId(
  params: { name?: unknown; componentType?: unknown; dimensionIndex?: unknown; dataIndex?: unknown },
  domains: Array<{ domain_id: number; name: string }>,
): number | undefined {
  if (!domains.length) return undefined
  if (typeof params.name === 'string') {
    const trimmed = params.name.trim()
    const matched = domains.find((d) => d.name === trimmed)
    if (matched) return matched.domain_id
  }
  if (typeof params.dimensionIndex === 'number' && Number.isInteger(params.dimensionIndex)) {
    const target = domains[params.dimensionIndex]
    if (target) return target.domain_id
  }
  if (domains.length === 1) return domains[0].domain_id
  return undefined
}

/** Resolves a mastery level (0..4) from an ECharts pie chart click event. */
export function resolvePieLevel(
  params: { data?: { level?: unknown }; name?: unknown },
  levelNames: readonly string[],
): MasteryLevel | undefined {
  const rawLevel = params.data?.level
  if (typeof rawLevel === 'number' && Number.isInteger(rawLevel) && rawLevel >= 0 && rawLevel <= 4) {
    return rawLevel as MasteryLevel
  }
  if (typeof params.name === 'string') {
    const idx = levelNames.indexOf(params.name.trim())
    if (idx >= 0 && idx <= 4) return idx as MasteryLevel
  }
  return undefined
}

/** Filters tracked mastery records to a specific mastery level when provided. */
export function filterMasteriesByLevel<T extends { level: number }>(items: readonly T[], level?: MasteryLevel): T[] {
  if (level === undefined) return [...items]
  return items.filter((item) => item.level === level)
}

/** Computes points without any mastery record yet (representing level 0 / 未学习). */
export function computeUnlearnedPoints<P extends { id: number }>(
  allPoints: readonly P[],
  trackedMasteries: ReadonlyArray<{ point_id: number }>,
): P[] {
  const trackedIds = new Set(trackedMasteries.map((m) => m.point_id))
  return allPoints.filter((p) => !trackedIds.has(p.id))
}
