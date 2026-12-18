import { z } from 'zod'
import type { ScheduleSlot, ScheduleSlotInput } from '@/api/schedule.types'
import { clock } from '@/lib/week'

const TIME = /^([01]\d|2[0-3]):[0-5]\d$/

// Messages are field error codes mapped to translated text.
export const slotSchema = z
  .object({
    offeringId: z.string().min(1, 'required'),
    weekday: z.string().refine((v) => ['1', '2', '3', '4', '5', '6'].includes(v), 'required'),
    startsAt: z.string().regex(TIME, 'required'),
    endsAt: z.string().regex(TIME, 'required'),
    room: z.string().trim().max(40, 'too_long'),
  })
  .refine((v) => !TIME.test(v.startsAt) || !TIME.test(v.endsAt) || v.endsAt > v.startsAt, {
    path: ['endsAt'],
    message: 'out_of_range',
  })
export type SlotFormValues = z.infer<typeof slotSchema>

export function emptySlot(weekday: number): SlotFormValues {
  return { offeringId: '', weekday: String(weekday), startsAt: '', endsAt: '', room: '' }
}

export const slotToForm = (s: ScheduleSlot): SlotFormValues => ({
  offeringId: s.offeringId,
  weekday: String(s.weekday),
  startsAt: clock(s.startsAt),
  endsAt: clock(s.endsAt),
  room: s.room ?? '',
})

export const toSlotInput = (v: SlotFormValues): ScheduleSlotInput => ({
  offeringId: v.offeringId,
  weekday: Number(v.weekday),
  startsAt: v.startsAt,
  endsAt: v.endsAt,
  ...(v.room.trim() ? { room: v.room.trim() } : {}),
})
