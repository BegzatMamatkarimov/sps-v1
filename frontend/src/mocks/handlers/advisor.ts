import { http, HttpResponse } from 'msw'
import type { PointsTable, ReviewInput } from '@/api/advisor.types'
import type { AchievementLevel, AchievementType } from '@/api/common'
import { achievementsDb } from '../achievements'
import { currentSession } from './auth'

const error = (code: string, status: number, fields?: Record<string, string>) =>
  HttpResponse.json({ error: { code, message: code, fields } }, { status })

const LEVEL_POINTS: Record<AchievementLevel, number> = {
  PARTICIPANT: 5,
  FINALIST: 10,
  PRIZE: 20,
  WINNER: 30,
}
const TYPES: AchievementType[] = ['HACKATHON', 'OLYMPIAD', 'CERTIFICATE', 'PUBLICATION', 'SPORT']

/** The seed table: the same points for every type (docs/data-model.md#defaults). */
export const mockPointsTable = Object.fromEntries(
  TYPES.map((t) => [t, { ...LEVEL_POINTS }]),
) as PointsTable

export const advisorHandlers = [
  http.get('*/api/v1/advisor/reviews', ({ request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'ADVISOR') return error('forbidden', 403)
    const status = new URL(request.url).searchParams.get('status') ?? 'PENDING'
    const items = achievementsDb
      .all()
      .filter((a) => a.status === status)
      .sort((a, b) =>
        status === 'PENDING'
          ? a.createdAt.localeCompare(b.createdAt)
          : (b.reviewedAt ?? '').localeCompare(a.reviewedAt ?? ''),
      )
    return HttpResponse.json({ items, total: items.length, points: mockPointsTable })
  }),
  http.post('*/api/v1/achievements/:id/review', async ({ params, request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'ADVISOR') return error('forbidden', 403)
    const a = achievementsDb.find(String(params.id))
    if (!a) return error('not_found', 404)
    const input = (await request.json()) as ReviewInput
    if (input.decision === 'REJECT' && !input.comment)
      return error('validation', 422, { comment: 'required' })
    if (a.status !== 'PENDING') return error('conflict', 409)
    const level = input.decision === 'APPROVE' && input.level ? input.level : a.level
    const next = {
      ...a,
      level,
      reviewedAt: new Date().toISOString(),
      reviewerName: user.fullName,
      reviewComment: input.comment || undefined,
      status: input.decision === 'APPROVE' ? ('APPROVED' as const) : ('REJECTED' as const),
      points: input.decision === 'APPROVE' ? mockPointsTable[a.type][level] : 0,
    }
    achievementsDb.replace(next)
    return HttpResponse.json(next)
  }),
]
