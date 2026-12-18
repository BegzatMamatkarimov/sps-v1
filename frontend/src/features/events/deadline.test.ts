import { describe, expect, it } from 'vitest'
import { daysUntil, isDeadlineSoon } from './deadline'

describe('deadline', () => {
  const today = '2026-11-15'

  it('counts whole days', () => {
    expect(daysUntil('2026-11-15', today)).toBe(0)
    expect(daysUntil('2026-11-22', today)).toBe(7)
    expect(daysUntil('2026-11-14', today)).toBe(-1)
    expect(daysUntil('2027-01-01', today)).toBe(47)
  })

  it('is soon from today to 7 days ahead, not before and not after', () => {
    expect(isDeadlineSoon('2026-11-14', today)).toBe(false) // passed
    expect(isDeadlineSoon('2026-11-15', today)).toBe(true) // today
    expect(isDeadlineSoon('2026-11-22', today)).toBe(true) // exactly 7 days
    expect(isDeadlineSoon('2026-11-23', today)).toBe(false) // 8 days
    expect(isDeadlineSoon(undefined, today)).toBe(false)
  })
})
