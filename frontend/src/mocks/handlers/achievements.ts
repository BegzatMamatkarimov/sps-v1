import { http, HttpResponse } from 'msw'
import type { AchievementInput } from '@/api/achievements.types'
import { achievementsDb } from '../achievements'
import { currentSession } from './auth'

const error = (code: string, status: number) =>
  HttpResponse.json({ error: { code, message: code } }, { status })

export const achievementHandlers = [
  http.get('*/api/v1/achievements', ({ request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'STUDENT') return error('forbidden', 403)
    const params = new URL(request.url).searchParams
    const status = params.get('status')
    const type = params.get('type')
    const items = achievementsDb
      .forStudent(user.id)
      .filter((a) => (!status || a.status === status) && (!type || a.type === type))
      .sort((a, b) => b.date.localeCompare(a.date))
    return HttpResponse.json({ items, total: items.length })
  }),
  http.post('*/api/v1/achievements', async ({ request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'STUDENT') return error('forbidden', 403)
    const input = (await request.json()) as AchievementInput
    return HttpResponse.json(achievementsDb.add(user.id, user.fullName, input), { status: 201 })
  }),
  http.get('*/api/v1/achievements/:id', ({ params }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    const a = achievementsDb.find(String(params.id))
    const visible =
      a &&
      (user.role === 'STUDENT'
        ? a.studentId === user.id
        : user.role === 'ADVISOR' || user.role === 'DEAN')
    return visible ? HttpResponse.json(a) : error('not_found', 404)
  }),
  http.patch('*/api/v1/achievements/:id', async ({ params, request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    const a = achievementsDb.find(String(params.id))
    if (!a || a.studentId !== user.id) return error('not_found', 404)
    if (a.status === 'APPROVED') return error('conflict', 409)
    return HttpResponse.json(
      achievementsDb.update(a.id, (await request.json()) as AchievementInput),
    )
  }),
  http.delete('*/api/v1/achievements/:id', ({ params }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    const a = achievementsDb.find(String(params.id))
    if (!a || a.studentId !== user.id) return error('not_found', 404)
    if (a.status === 'APPROVED') return error('conflict', 409)
    achievementsDb.remove(a.id)
    return new HttpResponse(null, { status: 204 })
  }),
]
