import { z } from 'zod'

import { EVENT_TYPES } from '@/api/common'

export { EVENT_TYPES }

// Messages are field error codes (required, invalid, too_long, out_of_range) mapped to translated text.
export const eventSchema = z
  .object({
    type: z.string().refine((v) => (EVENT_TYPES as readonly string[]).includes(v), 'required'),
    title: z.string().trim().min(1, 'required').max(160, 'too_long'),
    organizer: z.string().trim().min(1, 'required').max(160, 'too_long'),
    description: z.string().max(2000, 'too_long'),
    startDate: z.string().min(1, 'required'),
    endDate: z.string().min(1, 'required'),
    registrationDeadline: z.string(),
    isOnline: z.boolean(),
    city: z.string().max(100, 'too_long'),
    url: z
      .string()
      .trim()
      .refine((v) => v === '' || v.startsWith('https://'), 'invalid'),
    tags: z.array(z.string()).max(8, 'out_of_range'),
  })
  .superRefine((v, ctx) => {
    const issue = (path: string, message: string) =>
      ctx.addIssue({ code: 'custom', path: [path], message })
    if (v.startDate && v.endDate && v.endDate < v.startDate) issue('endDate', 'out_of_range') // end ≥ start
    if (v.startDate && v.registrationDeadline && v.registrationDeadline > v.startDate)
      issue('registrationDeadline', 'out_of_range') // deadline ≤ start
  })

export type EventFormValues = z.infer<typeof eventSchema>

export const EMPTY_EVENT: EventFormValues = {
  type: '',
  title: '',
  organizer: '',
  description: '',
  startDate: '',
  endDate: '',
  registrationDeadline: '',
  isOnline: false,
  city: '',
  url: '',
  tags: [],
}
