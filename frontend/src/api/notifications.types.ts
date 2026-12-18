export type NoticeKind = 'ACHIEVEMENT_REVIEWED' | 'RISK_CHANGED' | 'EVENT_CREATED'

/** A notice of `GET /notifications`. The text is never stored: the page builds it from the kind and the payload. */
export interface Notice {
  id: string
  kind: NoticeKind
  /** Kind-specific fields; read through the guards in `features/notifications/describe.ts`. */
  payload: unknown
  readAt: string | null
  createdAt: string
}

export interface NoticePage {
  items: Notice[]
  total: number
}
