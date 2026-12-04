export type ParsedBirthDate = {
  year: number
  month: number
  day: number
}

export type ProfileAgeState = {
  birthDate: string
  hasBirthDate: boolean
  computedAge: number | undefined
}

/** Parses a strict YYYY-MM-DD calendar date and verifies it is a real date (e.g. rejects 2025-02-29). */
export function parseBirthDateString(raw: string | null | undefined): ParsedBirthDate | undefined {
  if (!raw) return undefined
  const trimmed = raw.trim()
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(trimmed)
  if (!match) return undefined
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  if (month < 1 || month > 12 || day < 1 || day > 31) return undefined
  const check = new Date(Date.UTC(year, month - 1, day))
  if (
    check.getUTCFullYear() !== year
    || check.getUTCMonth() + 1 !== month
    || check.getUTCDate() !== day
  ) {
    return undefined
  }
  return { year, month, day }
}

/** Calculates completed integer years of age (0..130) from YYYY-MM-DD, matching backend month/day comparison. */
export function calculateAgeFromBirthDate(birthDate: string | null | undefined, now = new Date()): number | undefined {
  const parsed = parseBirthDateString(birthDate)
  if (!parsed) return undefined
  const nowYear = now.getFullYear()
  const nowMonth = now.getMonth() + 1
  const nowDay = now.getDate()
  let years = nowYear - parsed.year
  if (nowMonth < parsed.month || (nowMonth === parsed.month && nowDay < parsed.day)) {
    years--
  }
  if (years < 0 || years > 130) return undefined
  return years
}

/** Normalizes a form value (dayjs-like object, string, or empty/null) into YYYY-MM-DD or empty string. */
export function formatBirthDateInput(value: unknown): string {
  if (!value) return ''
  if (typeof value === 'string') {
    return parseBirthDateString(value) ? value.trim() : ''
  }
  if (typeof value === 'object') {
    const candidate = value as { isValid?: () => boolean; format?: (fmt: string) => string }
    if (typeof candidate.format === 'function' && (typeof candidate.isValid !== 'function' || candidate.isValid())) {
      const formatted = candidate.format('YYYY-MM-DD')
      return parseBirthDateString(formatted) ? formatted : ''
    }
  }
  return ''
}

/** Derives canonical birthDate, lock state, and auto-calculated age for profile forms. */
export function resolveProfileAgeState(birthDateValue: unknown, now = new Date()): ProfileAgeState {
  const birthDate = formatBirthDateInput(birthDateValue)
  if (!birthDate) {
    return { birthDate: '', hasBirthDate: false, computedAge: undefined }
  }
  const computedAge = calculateAgeFromBirthDate(birthDate, now)
  if (computedAge === undefined) {
    return { birthDate: '', hasBirthDate: false, computedAge: undefined }
  }
  return {
    birthDate,
    hasBirthDate: true,
    computedAge,
  }
}
