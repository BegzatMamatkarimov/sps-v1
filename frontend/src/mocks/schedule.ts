import type { ScheduleSlot, ScheduleSlotInput } from '@/api/schedule.types'
import { addDays, mondayOf } from '@/lib/week'
import { CURRENT_SEMESTER_ID } from './data'
import { structureDb } from './structure'

/** In-memory weekly pattern for the schedule pages (tests and the VITE_MOCK browser mode). */

export const STUDENT_GROUP_ID = 'g-is-23-1'

function slot(
  id: string,
  offeringId: string,
  weekday: number,
  startsAt: string,
  endsAt: string,
  room: string | null,
): ScheduleSlot {
  const o = structureDb.get().offerings.find((x) => x.id === offeringId)
  if (!o) throw new Error(`no offering ${offeringId}`)
  return {
    id,
    offeringId,
    subject: o.subject,
    group: o.group,
    teacher: o.teacher,
    weekday,
    startsAt,
    endsAt,
    room,
  }
}

function seed(): ScheduleSlot[] {
  return [
    slot('slot-1', 'off-alg', 1, '09:00', '10:30', 'A-101'),
    slot('slot-2', 'off-alg', 3, '11:00', '12:30', 'A-101'),
    slot('slot-3', 'off-db', 2, '09:00', '10:30', 'B-204'),
  ]
}

let slots = seed()
let counter = 1

export const scheduleDb = {
  all: () => slots,
  inGroup: (groupId: string) => slots.filter((s) => s.group?.id === groupId),
  ofTeacher: (teacherId: string) => slots.filter((s) => s.teacher.id === teacherId),
  /** A week view: every slot gets the date of its weekday; `group` is dropped for a student. */
  week(items: ScheduleSlot[], day: string, withGroup: boolean) {
    const weekStart = mondayOf(day)
    return {
      weekStart,
      items: items.map((s) => ({
        ...s,
        date: addDays(weekStart, s.weekday - 1),
        ...(withGroup ? {} : { group: undefined }),
      })),
    }
  },
  /** Which of group, teacher and room are busy at that time (touching slots do not overlap). */
  blockers(input: ScheduleSlotInput, ignoreId?: string): Record<string, number> {
    const o = structureDb.get().offerings.find((x) => x.id === input.offeringId)
    const out: Record<string, number> = {}
    for (const s of slots) {
      if (s.id === ignoreId || s.weekday !== input.weekday) continue
      if (!(s.startsAt < input.endsAt && input.startsAt < s.endsAt)) continue
      if (o && s.group?.id === o.group.id) out.group = (out.group ?? 0) + 1
      if (o && s.teacher.id === o.teacher.id) out.teacher = (out.teacher ?? 0) + 1
      if (input.room && s.room?.toLowerCase() === input.room.toLowerCase())
        out.room = (out.room ?? 0) + 1
    }
    return out
  },
  save(input: ScheduleSlotInput, id?: string): ScheduleSlot | null {
    const o = structureDb.get().offerings.find((x) => x.id === input.offeringId)
    if (!o || o.semester.id !== CURRENT_SEMESTER_ID) return null
    const next = slot(
      id ?? `slot-new-${counter++}`,
      input.offeringId,
      input.weekday,
      input.startsAt,
      input.endsAt,
      input.room ?? null,
    )
    slots = id ? slots.map((s) => (s.id === id ? next : s)) : [...slots, next]
    return next
  },
  remove(id: string): boolean {
    const had = slots.some((s) => s.id === id)
    slots = slots.filter((s) => s.id !== id)
    return had
  },
}

export function resetSchedule(): void {
  slots = seed()
  counter = 1
}
