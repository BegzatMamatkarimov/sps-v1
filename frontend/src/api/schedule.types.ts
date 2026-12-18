/** A lesson of the weekly pattern (docs/api.md#schedule). `date` is present only in the week view. */
export interface ScheduleSlot {
  id: string
  offeringId: string
  subject: { id: string; code: string; name: string }
  /** Absent in the student's own week view (it is their group). */
  group?: { id: string; name: string }
  teacher: { id: string; name: string }
  /** ISO weekday: 1 = Monday … 6 = Saturday. */
  weekday: number
  /** `HH:MM`. */
  startsAt: string
  endsAt: string
  room: string | null
  /** `YYYY-MM-DD`, set by `GET /schedule/me`. */
  date?: string
}

export interface ScheduleSlotInput {
  offeringId: string
  weekday: number
  startsAt: string
  endsAt: string
  room?: string
}

export interface ScheduleWeek {
  /** The Monday of the week, `YYYY-MM-DD`. */
  weekStart: string
  items: ScheduleSlot[]
}

export interface ScheduleFilter {
  groupId?: string
  teacherId?: string
}

export const WEEKDAYS = [1, 2, 3, 4, 5, 6] as const
