import { describe, expect, it } from 'vitest'
import {
  DASH,
  formatDate,
  formatDateTime,
  formatDecimal,
  formatSigned,
  formatRelativeDate,
  formatGpa,
  formatPercent,
  formatScore,
  initials,
} from './format'

describe('format', () => {
  it('GPA has 2 decimals', () => {
    expect(formatGpa(3.33)).toBe('3.33')
    expect(formatGpa(2.6767)).toBe('2.68')
    expect(formatGpa(4)).toBe('4.00')
  })

  it('scores are integers', () => {
    expect(formatScore(85.4)).toBe('85')
    expect(formatScore(85.5)).toBe('86')
    expect(formatScore(0)).toBe('0')
  })

  it('percent is an integer with %', () => {
    expect(formatPercent(78.9)).toBe('79%')
    expect(formatPercent(0)).toBe('0%')
  })

  it('a missing value is a dash', () => {
    for (const f of [formatGpa, formatScore, formatPercent, formatDate]) {
      expect(f(null)).toBe(DASH)
      expect(f(undefined)).toBe(DASH)
    }
    expect(formatGpa(Number.NaN)).toBe(DASH)
    expect(formatDate('not a date')).toBe(DASH)
    expect(initials(null)).toBe(DASH)
  })

  it('dates follow the language', () => {
    expect(formatDate('2026-11-04', 'ru')).toBe('04.11.2026')
    expect(formatDate('2026-11-04', 'kk')).toBe('04.11.2026')
    expect(formatDate('2026-11-04', 'en')).toBe('Nov 4, 2026')
  })

  it('uses the active language by default', async () => {
    const { i18n } = await import('@/i18n')
    await i18n.changeLanguage('en')
    expect(formatDate('2026-11-04')).toBe('Nov 4, 2026')
    await i18n.changeLanguage('ru')
    expect(formatDate('2026-11-04')).toBe('04.11.2026')
  })

  it('a calendar date does not shift with the time zone', () => {
    expect(formatDate('2026-01-01', 'ru')).toBe('01.01.2026')
    expect(formatDate('2026-12-31', 'ru')).toBe('31.12.2026')
  })

  it('initials are the first letters of two words', () => {
    expect(initials('Айгерим Талгатовна Касымова')).toBe('АТ')
    expect(initials('  dean  ')).toBe('D')
  })
})

describe('formatRelativeDate', () => {
  const now = new Date(2026, 10, 15, 12, 0) // 15 November 2026, local time

  it('says today and yesterday in words', () => {
    expect(formatRelativeDate(new Date(2026, 10, 15, 8, 0), now, 'en')).toBe('today')
    expect(formatRelativeDate(new Date(2026, 10, 14, 23, 59), now, 'en')).toBe('yesterday')
  })

  it('counts days for the last week', () => {
    expect(formatRelativeDate(new Date(2026, 10, 12, 10, 0), now, 'en')).toBe('3 days ago')
    expect(formatRelativeDate(new Date(2026, 10, 8, 10, 0), now, 'en')).toBe('7 days ago')
  })

  it('falls back to the date after a week and for the future', () => {
    expect(formatRelativeDate(new Date(2026, 10, 7, 10, 0), now, 'en')).toBe(
      formatDate(new Date(2026, 10, 7, 10, 0), 'en'),
    )
    expect(formatRelativeDate(new Date(2026, 10, 16, 10, 0), now, 'en')).toBe(
      formatDate(new Date(2026, 10, 16, 10, 0), 'en'),
    )
  })

  it('shows a dash for nothing or garbage', () => {
    expect(formatRelativeDate(null, now, 'en')).toBe(DASH)
    expect(formatRelativeDate('nope', now, 'en')).toBe(DASH)
  })
})

describe('formatDecimal, formatSigned, formatDateTime', () => {
  it('uses a decimal comma in ru and kk and a point in en', () => {
    expect(formatDecimal(0.941, 3, 'ru')).toBe('0,941')
    expect(formatDecimal(0.941, 3, 'kk')).toBe('0,941')
    expect(formatDecimal(0.941, 3, 'en')).toBe('0.941')
    expect(formatDecimal(null)).toBe(DASH)
  })

  it('signs positive numbers only', () => {
    expect(formatSigned(0.71, 2, 'en')).toBe('+0.71')
    expect(formatSigned(-1.42, 2, 'en')).toBe('-1.42')
    expect(formatSigned(undefined)).toBe(DASH)
  })

  it('shows a dash for a missing or invalid moment and the time for a valid one', () => {
    expect(formatDateTime(undefined)).toBe(DASH)
    expect(formatDateTime('not a date')).toBe(DASH)
    expect(formatDateTime('2026-10-01T09:30:00Z', 'en')).toMatch(/\d{1,2}:\d{2}/)
  })
})
