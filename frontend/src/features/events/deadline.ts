import { DEADLINE_WARNING_DAYS, todayISO } from '@/lib/format'

const DAY = 86_400_000

/** Whole days from today (browser time zone) to a YYYY-MM-DD date; negative when it has passed. */
export function daysUntil(date: string, today: string = todayISO()): number {
  return Math.round((Date.parse(`${date}T00:00:00Z`) - Date.parse(`${today}T00:00:00Z`)) / DAY)
}

/** A registration deadline gets the warning style when 7 days or fewer are left (and it has not passed). */
export function isDeadlineSoon(deadline: string | undefined, today?: string): boolean {
  if (!deadline) return false
  const days = daysUntil(deadline, today)
  return days >= 0 && days <= DEADLINE_WARNING_DAYS
}
