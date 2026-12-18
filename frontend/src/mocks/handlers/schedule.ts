import { http, HttpResponse } from 'msw'
import type { ScheduleSlotInput } from '@/api/schedule.types'
import { todayISO } from '@/lib/format'
import { demoUsers } from '../data'
import { scheduleDb, STUDENT_GROUP_ID } from '../schedule'
import { currentSession } from './auth'

const error = (
  code: string,
  status: number,
  extra: { fields?: Record<string, string>; blockers?: Record<string, number> } = {},
) => HttpResponse.json({ error: { code, message: code, ...extra } }, { status })

function guard(...roles: string[]) {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (!roles.includes(user.role)) return error('forbidden', 403)
  return null
}

const TIME = /^([01]\d|2[0-3]):[0-5]\d$/

function invalid(b: ScheduleSlotInput): Record<string, string> | null {
  const fields: Record<string, string> = {}
  if (!TIME.test(b.startsAt ?? '')) fields.startsAt = 'invalid'
  if (!TIME.test(b.endsAt ?? '')) fields.endsAt = 'invalid'
  if (!fields.startsAt && !fields.endsAt && b.endsAt <= b.startsAt) fields.endsAt = 'out_of_range'
  if (!(b.weekday >= 1 && b.weekday <= 6)) fields.weekday = 'invalid'
  return Object.keys(fields).length > 0 ? fields : null
}

async function write(request: Request, id?: string) {
  const denied = guard('DEAN')
  if (denied) return denied
  const b = (await request.json()) as ScheduleSlotInput
  const fields = invalid(b)
  if (fields) return error('validation', 422, { fields })
  const busy = scheduleDb.blockers(b, id)
  if (Object.keys(busy).length > 0) return error('conflict', 409, { blockers: busy })
  const saved = scheduleDb.save(b, id)
  if (!saved) return error('validation', 422, { fields: { offeringId: 'invalid' } })
  return HttpResponse.json(saved, { status: id ? 200 : 201 })
}

export const scheduleHandlers = [
  http.get('*/api/v1/dean/schedule', ({ request }) => {
    const denied = guard('DEAN')
    if (denied) return denied
    const q = new URL(request.url).searchParams
    const groupId = q.get('groupId')
    const teacherId = q.get('teacherId')
    const items = groupId
      ? scheduleDb.inGroup(groupId)
      : teacherId
        ? scheduleDb.ofTeacher(teacherId)
        : scheduleDb.all()
    return HttpResponse.json({ items })
  }),
  http.post('*/api/v1/dean/schedule', ({ request }) => write(request)),
  http.patch('*/api/v1/dean/schedule/:id', ({ request, params }) =>
    write(request, String(params.id)),
  ),
  http.delete('*/api/v1/dean/schedule/:id', ({ params }) => {
    const denied = guard('DEAN')
    if (denied) return denied
    return scheduleDb.remove(String(params.id))
      ? new HttpResponse(null, { status: 204 })
      : error('not_found', 404)
  }),
  http.get('*/api/v1/schedule/me', ({ request }) => {
    const denied = guard('STUDENT', 'TEACHER', 'ADVISOR', 'DEAN')
    if (denied) return denied
    const user = currentSession()
    if (user?.role !== 'STUDENT' && user?.role !== 'TEACHER') return error('forbidden', 403)
    const day = new URL(request.url).searchParams.get('weekStart') || todayISO()
    return HttpResponse.json(
      user.role === 'STUDENT'
        ? scheduleDb.week(scheduleDb.inGroup(STUDENT_GROUP_ID), day, false)
        : scheduleDb.week(scheduleDb.ofTeacher(demoUsers.TEACHER.id), day, true),
    )
  }),
]
