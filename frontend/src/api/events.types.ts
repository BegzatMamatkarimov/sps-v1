import type { EventType } from './common'

// Mirrors docs/api.md#shared-types and #events.
export interface EventItem {
  id: string
  type: EventType
  title: string
  description: string
  organizer: string
  startDate: string
  endDate: string
  registrationDeadline?: string
  url?: string
  tags: string[]
  isOnline: boolean
  city?: string
}

/** Body of POST and PATCH /events. */
export interface EventInput {
  type: EventType
  title: string
  description?: string
  organizer: string
  startDate: string
  endDate: string
  registrationDeadline?: string
  url?: string
  tags: string[]
  isOnline: boolean
  city?: string
}

export type EventWhen = 'upcoming' | 'past' | 'all'

export interface EventFilters {
  when?: EventWhen
  type?: EventType
  q?: string
}

/** One item of GET /student/events/recommended: the event, its score and the tags that matched. */
export interface RecommendedEvent {
  event: EventItem
  score: number
  matched: string[]
}
