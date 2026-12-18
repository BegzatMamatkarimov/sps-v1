import type { Notice } from '@/api/notifications.types'
import type { Role } from '@/api/common'

/** In-memory notices per role for the bell (tests and the VITE_MOCK browser mode). */

const at = (hoursAgo: number) => new Date(Date.now() - hoursAgo * 3_600_000).toISOString()

function seed(): Record<Role, Notice[]> {
  return {
    STUDENT: [
      {
        id: 'n-3',
        kind: 'EVENT_CREATED',
        payload: { eventId: 'e-1', title: 'Autumn Hackathon' },
        readAt: null,
        createdAt: at(1),
      },
      {
        id: 'n-2',
        kind: 'ACHIEVEMENT_REVIEWED',
        payload: { achievementId: 'a-1', title: 'Hackathon winner', status: 'APPROVED' },
        readAt: null,
        createdAt: at(5),
      },
      {
        id: 'n-1',
        kind: 'RISK_CHANGED',
        payload: {
          studentId: 's-1',
          studentName: 'Demo Student',
          from: 'MEDIUM',
          to: 'LOW',
          method: 'RULES',
        },
        readAt: at(2),
        createdAt: at(30),
      },
    ],
    ADVISOR: [
      {
        id: 'n-a1',
        kind: 'RISK_CHANGED',
        payload: {
          studentId: 's-1',
          studentName: 'Demo Student',
          from: 'LOW',
          to: 'HIGH',
          method: 'RULES',
        },
        readAt: null,
        createdAt: at(3),
      },
    ],
    TEACHER: [],
    DEAN: [],
  }
}

let state = seed()

export const notificationsDb = {
  list: (role: Role) => state[role],
  unread: (role: Role) => state[role].filter((n) => n.readAt === null).length,
  markRead(role: Role, id: string): boolean {
    const found = state[role].some((n) => n.id === id)
    state = {
      ...state,
      [role]: state[role].map((n) =>
        n.id === id && !n.readAt ? { ...n, readAt: new Date().toISOString() } : n,
      ),
    }
    return found
  },
  markAll(role: Role) {
    state = {
      ...state,
      [role]: state[role].map((n) => (n.readAt ? n : { ...n, readAt: new Date().toISOString() })),
    }
  },
}

export function resetNotifications(): void {
  state = seed()
}
