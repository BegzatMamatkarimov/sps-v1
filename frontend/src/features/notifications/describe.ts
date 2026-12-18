import type { TFunction } from 'i18next'
import type { Role } from '@/api/common'
import type { Notice } from '@/api/notifications.types'

const str = (o: unknown, key: string): string => {
  const v = typeof o === 'object' && o !== null ? (o as Record<string, unknown>)[key] : undefined
  return typeof v === 'string' ? v : ''
}

const LEVELS = ['LOW', 'MEDIUM', 'HIGH']

export interface Described {
  text: string
  /** Where the notice leads; undefined when nothing sensible can be opened. */
  to?: string
}

/** Builds the text and the target of a notice from its kind and payload, for the reader's role. */
export function describeNotice(t: TFunction, n: Notice, role: Role | undefined): Described {
  const p = n.payload
  switch (n.kind) {
    case 'ACHIEVEMENT_REVIEWED': {
      const status = str(p, 'status') === 'REJECTED' ? 'REJECTED' : 'APPROVED'
      const id = str(p, 'achievementId')
      return {
        text: t(`notifications:kinds.ACHIEVEMENT_REVIEWED.${status}`, { title: str(p, 'title') }),
        to: id ? `/student/achievements/${encodeURIComponent(id)}` : '/student/achievements',
      }
    }
    case 'EVENT_CREATED':
      return {
        text: t('notifications:kinds.EVENT_CREATED', { title: str(p, 'title') }),
        to: '/student/events',
      }
    case 'RISK_CHANGED': {
      const own = role === 'STUDENT'
      const from = str(p, 'from')
      const to = str(p, 'to')
      if (!LEVELS.includes(from) || !LEVELS.includes(to))
        return { text: t('notifications:unknown') }
      const level = (v: string) => t(`enums:risk.${v}`)
      const studentId = str(p, 'studentId')
      return {
        text: t(
          own ? 'notifications:kinds.RISK_CHANGED.own' : 'notifications:kinds.RISK_CHANGED.other',
          {
            name: str(p, 'studentName'),
            from: level(from),
            to: level(to),
          },
        ),
        to: own
          ? '/student'
          : studentId
            ? `/advisor/students/${encodeURIComponent(studentId)}`
            : undefined,
      }
    }
    default:
      return { text: t('notifications:unknown') }
  }
}
