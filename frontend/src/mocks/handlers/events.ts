import { http, HttpResponse } from 'msw'
import type { EventInput } from '@/api/events.types'
import { eventsDb } from '../events'
import { currentSession } from './auth'

const error = (code: string, status: number) =>
  HttpResponse.json({ error: { code, message: code } }, { status })

const today = () => new Date().toISOString().slice(0, 10)

/** Tags the demo student is strong in; the real server derives them from grades (docs/api.md). */
const STRONG_TAGS = ['ai', 'hackathon', 'olympiad']

export const eventHandlers = [
  http.get('*/api/v1/student/events/recommended', () => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'STUDENT') return error('forbidden', 403)
    const items = eventsDb
      .all()
      .filter((e) => e.endDate >= today())
      .map((event) => {
        const matched = event.tags.filter((tag) => STRONG_TAGS.includes(tag))
        return { event, score: matched.length, matched }
      })
      .filter((r) => r.score > 0)
      .sort((a, b) => b.score - a.score || a.event.startDate.localeCompare(b.event.startDate))
      .slice(0, 5)
    return HttpResponse.json({ items })
  }),
  http.get('*/api/v1/events', ({ request }) => {
    if (!currentSession()) return error('unauthorized', 401)
    const p = new URL(request.url).searchParams
    const when = p.get('when') ?? 'upcoming'
    const type = p.get('type')
    const q = p.get('q')?.toLowerCase()
    const items = eventsDb
      .all()
      .filter((e) => !type || e.type === type)
      .filter(
        (e) => when === 'all' || (when === 'upcoming' ? e.endDate >= today() : e.endDate < today()),
      )
      .filter(
        (e) => !q || `${e.title} ${e.organizer} ${e.tags.join(' ')}`.toLowerCase().includes(q),
      )
      .sort((a, b) =>
        when === 'upcoming'
          ? a.startDate.localeCompare(b.startDate)
          : b.startDate.localeCompare(a.startDate),
      )
    return HttpResponse.json({ items, total: items.length })
  }),
  http.get('*/api/v1/events/:id', ({ params }) => {
    if (!currentSession()) return error('unauthorized', 401)
    const e = eventsDb.find(String(params.id))
    return e ? HttpResponse.json(e) : error('not_found', 404)
  }),
  http.post('*/api/v1/events', async ({ request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'DEAN') return error('forbidden', 403)
    return HttpResponse.json(eventsDb.add((await request.json()) as EventInput), { status: 201 })
  }),
  http.patch('*/api/v1/events/:id', async ({ params, request }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'DEAN') return error('forbidden', 403)
    const e = eventsDb.update(String(params.id), (await request.json()) as EventInput)
    return e ? HttpResponse.json(e) : error('not_found', 404)
  }),
  http.delete('*/api/v1/events/:id', ({ params }) => {
    const user = currentSession()
    if (!user) return error('unauthorized', 401)
    if (user.role !== 'DEAN') return error('forbidden', 403)
    if (!eventsDb.find(String(params.id))) return error('not_found', 404)
    eventsDb.remove(String(params.id))
    return new HttpResponse(null, { status: 204 })
  }),
]
