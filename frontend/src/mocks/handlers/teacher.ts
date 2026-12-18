import { http, HttpResponse } from 'msw'
import type { AttendanceMark, GradeChange } from '@/api/teacher.types'
import { teacherDb } from '../teacher'
import { currentSession } from './auth'

const error = (code: string, status: number, fields?: Record<string, string>) =>
  HttpResponse.json({ error: { code, message: code, fields } }, { status })

/** 401 without a session, 403 for a non-teacher; null when the request may proceed. */
function guard() {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (user.role !== 'TEACHER') return error('forbidden', 403)
  return null
}

export const teacherHandlers = [
  http.get(
    '*/api/v1/teacher/offerings',
    () => guard() ?? HttpResponse.json({ items: teacherDb.summaries() }),
  ),
  http.get(
    '*/api/v1/teacher/at-risk',
    () => guard() ?? HttpResponse.json({ items: teacherDb.atRisk() }),
  ),
  http.get('*/api/v1/teacher/offerings/:id', ({ params }) => {
    const detail = guard() ?? teacherDb.detail(String(params.id))
    if (detail instanceof Response) return detail
    return detail ? HttpResponse.json(detail) : error('not_found', 404)
  }),
  http.put('*/api/v1/teacher/offerings/:id/grades', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const { items } = (await request.json()) as { items: GradeChange[] }
    const res = teacherDb.saveGrades(String(params.id), items)
    if (res.fields) return error('validation', 422, res.fields)
    return res.detail ? HttpResponse.json(res.detail) : error('not_found', 404)
  }),
  http.get('*/api/v1/teacher/offerings/:id/attendance', ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const day = teacherDb.attendance(
      String(params.id),
      new URL(request.url).searchParams.get('date') ?? undefined,
    )
    return day ? HttpResponse.json(day) : error('not_found', 404)
  }),
  http.put('*/api/v1/teacher/offerings/:id/attendance', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const body = (await request.json()) as { date: string; items: AttendanceMark[] }
    const res = teacherDb.saveAttendance(String(params.id), body.date, body.items)
    if (res.fields) return error('validation', 422, res.fields)
    return res.day ? HttpResponse.json(res.day) : error('not_found', 404)
  }),
]
