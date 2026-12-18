import { i18n } from '@/i18n'

/** Today as YYYY-MM-DD in the browser's time zone. */
export function todayISO(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

/** A registration deadline this many days away (or fewer) is shown as urgent. */
export const DEADLINE_WARNING_DAYS = 7

/** Shown for a missing value. */
export const DASH = '—'

type Nullable<T> = T | null | undefined

function missing(v: Nullable<number>): v is null | undefined {
  return v === null || v === undefined || Number.isNaN(v)
}

/** GPA: 2 decimals (3.33). */
export function formatGpa(v: Nullable<number>): string {
  return missing(v) ? DASH : v.toFixed(2)
}

/** Scores are integers. */
export function formatScore(v: Nullable<number>): string {
  return missing(v) ? DASH : String(Math.round(v))
}

/** Percent: integer with %. */
export function formatPercent(v: Nullable<number>): string {
  return missing(v) ? DASH : `${Math.round(v)}%`
}

/** A decimal number with a fixed count of digits in the active language (ru and kk use a comma). */
export function formatDecimal(
  v: Nullable<number>,
  digits = 2,
  language: string = i18n.language,
): string {
  if (missing(v)) return DASH
  return new Intl.NumberFormat(INTL_LOCALE[language.slice(0, 2)] ?? 'ru-RU', {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(v)
}

/** Like formatDecimal with an explicit `+` for positive values. */
export function formatSigned(v: Nullable<number>, digits = 2, language: string = i18n.language) {
  if (missing(v)) return DASH
  return `${v > 0 ? '+' : ''}${formatDecimal(v, digits, language)}`
}

const INTL_LOCALE: Record<string, string> = { ru: 'ru-RU', kk: 'kk-KZ', en: 'en-US' }

/**
 * Dates: ru and kk `dd.MM.yyyy`, en `MMM d, yyyy`, in the active language.
 * A plain `YYYY-MM-DD` is a calendar date and never shifts with the time zone.
 */
export function formatDate(v: Nullable<string | Date>, language: string = i18n.language): string {
  if (v === null || v === undefined || v === '') return DASH
  const dateOnly = typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v)
  const date = typeof v === 'string' ? new Date(dateOnly ? `${v}T00:00:00Z` : v) : v
  if (Number.isNaN(date.getTime())) return DASH
  const lang = language.slice(0, 2)
  const options: Intl.DateTimeFormatOptions =
    lang === 'en'
      ? { year: 'numeric', month: 'short', day: 'numeric' }
      : { year: 'numeric', month: '2-digit', day: '2-digit' }
  return new Intl.DateTimeFormat(INTL_LOCALE[lang] ?? 'ru-RU', {
    ...options,
    ...(dateOnly ? { timeZone: 'UTC' } : {}),
  }).format(date)
}

/** A moment with the time of day, in the browser's time zone and the active language. */
export function formatDateTime(v: Nullable<string>, language: string = i18n.language): string {
  if (!v) return DASH
  const date = new Date(v)
  if (Number.isNaN(date.getTime())) return DASH
  const lang = language.slice(0, 2)
  return new Intl.DateTimeFormat(INTL_LOCALE[lang] ?? 'ru-RU', {
    dateStyle: 'short',
    timeStyle: 'short',
  }).format(date)
}

/** Initials for avatars: first letters of the first two words. */
export function initials(fullName: Nullable<string>): string {
  if (!fullName) return DASH
  return fullName
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((w) => w[0]?.toUpperCase() ?? '')
    .join('')
}

const DAY_MS = 24 * 60 * 60 * 1000
const RELATIVE_DAYS = 7

/** "today", "yesterday", "3 days ago" for the last week, a plain date for anything older. */
export function formatRelativeDate(
  v: Nullable<string | Date>,
  now: Date = new Date(),
  language: string = i18n.language,
): string {
  if (!v) return DASH
  const d = typeof v === 'string' ? new Date(v) : v
  if (Number.isNaN(d.getTime())) return DASH
  const startOfDay = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const days = Math.round((startOfDay(d) - startOfDay(now)) / DAY_MS)
  if (days > 0 || days < -RELATIVE_DAYS) return formatDate(d, language)
  return new Intl.RelativeTimeFormat(language, { numeric: 'auto' }).format(days, 'day')
}
