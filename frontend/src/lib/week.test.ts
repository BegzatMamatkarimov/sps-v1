import { describe, expect, it } from 'vitest'
import { addDays, clock, dateOfWeekday, mondayOf } from './week'

describe('week helpers', () => {
  it('finds the Monday of any day, including Sunday and a month boundary', () => {
    expect(mondayOf('2026-11-16')).toBe('2026-11-16') // Monday
    expect(mondayOf('2026-11-22')).toBe('2026-11-16') // Sunday belongs to the week before
    expect(mondayOf('2026-12-02')).toBe('2026-11-30')
    expect(mondayOf('2027-01-01')).toBe('2026-12-28') // year boundary
  })

  it('adds days across months and leap days', () => {
    expect(addDays('2026-11-30', 1)).toBe('2026-12-01')
    expect(addDays('2028-02-28', 1)).toBe('2028-02-29')
    expect(addDays('2026-03-01', -1)).toBe('2026-02-28')
  })

  it('maps a weekday to its date', () => {
    expect(dateOfWeekday('2026-11-16', 1)).toBe('2026-11-16')
    expect(dateOfWeekday('2026-11-16', 6)).toBe('2026-11-21')
  })

  it('trims seconds from a time', () => {
    expect(clock('09:30:00')).toBe('09:30')
    expect(clock('09:30')).toBe('09:30')
  })
})
