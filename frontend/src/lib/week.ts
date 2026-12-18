/** Calendar arithmetic on `YYYY-MM-DD` strings. Everything runs in UTC so a time zone never shifts a date. */

const DAY_MS = 86_400_000

function parse(iso: string): Date {
  return new Date(`${iso}T00:00:00Z`)
}

function toISO(d: Date): string {
  return d.toISOString().slice(0, 10)
}

export function addDays(iso: string, days: number): string {
  return toISO(new Date(parse(iso).getTime() + days * DAY_MS))
}

/** The Monday of the week that contains `iso`. */
export function mondayOf(iso: string): string {
  const weekday = (parse(iso).getUTCDay() + 6) % 7 // Monday = 0
  return addDays(iso, -weekday)
}

/** The date of ISO weekday `weekday` (1 = Monday) in the week that starts on `weekStart`. */
export function dateOfWeekday(weekStart: string, weekday: number): string {
  return addDays(weekStart, weekday - 1)
}

/** `HH:MM[:SS]` → `HH:MM`, for the times the API returns. */
export function clock(v: string): string {
  return v.slice(0, 5)
}
