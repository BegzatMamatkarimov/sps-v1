import { http, HttpResponse } from 'msw'
import { notificationsDb } from '../notifications'
import { currentSession } from './auth'

const error = (code: string, status: number) =>
  HttpResponse.json({ error: { code, message: code } }, { status })

export const notificationHandlers = [
  http.get('*/api/v1/notifications', ({ request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    const q = new URL(request.url).searchParams
    const page = Number(q.get('page') ?? 1)
    const limit = Number(q.get('limit') ?? 20)
    const all = notificationsDb.list(user.role)
    return HttpResponse.json({
      items: all.slice((page - 1) * limit, page * limit),
      total: all.length,
    })
  }),
  http.get('*/api/v1/notifications/unread-count', () => {
    const user = currentSession()
    return user
      ? HttpResponse.json({ count: notificationsDb.unread(user.role) })
      : error('unauthorized', 401)
  }),
  http.post('*/api/v1/notifications/read-all', () => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    notificationsDb.markAll(user.role)
    return new HttpResponse(null, { status: 204 })
  }),
  http.post('*/api/v1/notifications/:id/read', ({ params }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    return notificationsDb.markRead(user.role, String(params.id))
      ? new HttpResponse(null, { status: 204 })
      : error('not_found', 404)
  }),
]
