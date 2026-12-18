import { http, HttpResponse } from 'msw'
import type { RatingMode, RatingScope } from '@/api/student.types'
import {
  goldenAttendance,
  goldenGrades,
  goldenStudentSummary,
  goldenTrend,
  semesters,
} from '../data'
import { mockRating } from '../rating'
import { currentSession } from './auth'

const error = (code: string, status: number) =>
  HttpResponse.json({ error: { code, message: code } }, { status })

/** 401 without a session, 403 for a non-student; null when the request may proceed. */
function guard() {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (user.role !== 'STUDENT') return error('forbidden', 403)
  return null
}

export const studentHandlers = [
  http.get('*/api/v1/semesters', () =>
    currentSession() ? HttpResponse.json({ items: semesters }) : error('unauthorized', 401),
  ),
  http.get('*/api/v1/student/summary', () => guard() ?? HttpResponse.json(goldenStudentSummary)),
  http.get('*/api/v1/student/grades', ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const data = goldenGrades(new URL(request.url).searchParams.get('semesterId'))
    return data ? HttpResponse.json(data) : error('not_found', 404)
  }),
  http.get('*/api/v1/student/gpa-trend', () => guard() ?? HttpResponse.json(goldenTrend)),
  http.get('*/api/v1/student/attendance', ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const data = goldenAttendance(new URL(request.url).searchParams.get('semesterId'))
    return data ? HttpResponse.json(data) : error('not_found', 404)
  }),
  http.get('*/api/v1/student/rating', ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const params = new URL(request.url).searchParams
    const mode = (params.get('mode') ?? 'gpa') as RatingMode
    const scope = (params.get('scope') ?? 'group') as RatingScope
    if (!['gpa', 'gpa_plus'].includes(mode) || !['group', 'course'].includes(scope)) {
      return HttpResponse.json(
        { error: { code: 'validation', message: 'invalid', fields: { mode: 'invalid' } } },
        { status: 422 },
      )
    }
    return HttpResponse.json(mockRating(mode, scope))
  }),
]
