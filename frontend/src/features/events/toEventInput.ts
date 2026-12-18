import type { EventInput, EventItem } from '@/api/events.types'
import type { EventType } from '@/api/common'
import { EMPTY_EVENT, type EventFormValues } from './eventSchema'

const opt = (s: string) => (s.trim() === '' ? undefined : s.trim())

/** The request body: an online event has no city, empty optional fields are dropped. */
export function toEventInput(v: EventFormValues): EventInput {
  return {
    type: v.type as EventType,
    title: v.title.trim(),
    organizer: v.organizer.trim(),
    description: opt(v.description),
    startDate: v.startDate,
    endDate: v.endDate,
    registrationDeadline: opt(v.registrationDeadline),
    url: opt(v.url),
    tags: v.tags,
    isOnline: v.isOnline,
    city: v.isOnline ? undefined : opt(v.city),
  }
}

export function fromEvent(e: EventItem): EventFormValues {
  return {
    ...EMPTY_EVENT,
    type: e.type,
    title: e.title,
    organizer: e.organizer,
    description: e.description,
    startDate: e.startDate,
    endDate: e.endDate,
    registrationDeadline: e.registrationDeadline ?? '',
    isOnline: e.isOnline,
    city: e.city ?? '',
    url: e.url ?? '',
    tags: e.tags,
  }
}
