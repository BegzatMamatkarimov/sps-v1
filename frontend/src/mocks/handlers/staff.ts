import { http, HttpResponse } from 'msw'
import type { AdvisorOverview } from '@/api/staff.types'
import { achievementsDb } from '../achievements'
import { mockRating } from '../rating'
import { deanAnalytics, GROUPS, staffProfile, staffStudents } from '../staff'
import { currentSession } from './auth'

const error = (code: string, status: number, fields?: Record<string, string>) =>
  HttpResponse.json({ error: { code, message: code, fields } }, { status })

/** Own group of the mock advisor: IS-23-1, the golden student's group. */
const GROUP = GROUPS[0]!
const mean = (v: number[]) =>
  v.length ? Math.round((v.reduce((a, b) => a + b, 0) / v.length) * 100) / 100 : null

function guard(...roles: string[]) {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (!roles.includes(user.role)) return error('forbidden', 403)
  return null
}

const groupStudents = () => staffStudents().filter((s) => s.groupName === GROUP.name)

export const staffHandlers = [
  http.get('*/api/v1/advisor/overview', () => {
    const denied = guard('ADVISOR')
    if (denied) return denied
    const rows = groupStudents()
    const overview: AdvisorOverview = {
      group: { id: GROUP.id, name: GROUP.name, course: GROUP.course },
      studentCount: rows.length,
      avgGpa: mean(rows.flatMap((r) => (r.gpa === null ? [] : [r.gpa]))),
      attendanceRate:
        mean(rows.flatMap((r) => (r.attendanceRate === undefined ? [] : [r.attendanceRate]))) ??
        undefined,
      risk: {
        low: rows.filter((r) => r.risk.level === 'LOW').length,
        medium: rows.filter((r) => r.risk.level === 'MEDIUM').length,
        high: rows.filter((r) => r.risk.level === 'HIGH').length,
      },
      pendingReviews: achievementsDb.all().filter((a) => a.status === 'PENDING').length,
    }
    return HttpResponse.json(overview)
  }),
  http.get('*/api/v1/advisor/students', ({ request }) => {
    const denied = guard('ADVISOR')
    if (denied) return denied
    const p = new URL(request.url).searchParams
    const q = p.get('q')?.toLowerCase().trim()
    const risk = p.get('risk')
    const items = groupStudents()
      .filter((s) => !risk || s.risk.level === risk)
      .filter(
        (s) => !q || s.fullName.toLowerCase().includes(q) || (s.studentNumber ?? '').includes(q),
      )
    return HttpResponse.json({ items, total: items.length })
  }),
  http.get('*/api/v1/advisor/rating', ({ request }) => {
    const denied = guard('ADVISOR')
    if (denied) return denied
    const mode = new URL(request.url).searchParams.get('mode') ?? 'gpa'
    if (mode !== 'gpa' && mode !== 'gpa_plus') return error('validation', 422, { mode: 'invalid' })
    return HttpResponse.json({
      items: mockRating(mode, 'group').items.map((r) => ({ ...r, isMe: false })),
    })
  }),
  http.get('*/api/v1/students/:id', ({ params }) => {
    const denied = guard('ADVISOR', 'DEAN')
    if (denied) return denied
    const profile = staffProfile(String(params.id))
    const user = currentSession()
    // an advisor sees only their own group
    if (!profile || (user?.role === 'ADVISOR' && profile.user.group?.name !== GROUP.name))
      return error('not_found', 404)
    return HttpResponse.json(profile)
  }),
  http.get('*/api/v1/dean/analytics', () => guard('DEAN') ?? HttpResponse.json(deanAnalytics())),
  http.get('*/api/v1/dean/groups', () => {
    const denied = guard('DEAN')
    if (denied) return denied
    const items = GROUPS.map((g) => ({
      ...g,
      students: staffStudents().filter((s) => s.groupName === g.name).length,
    }))
    return HttpResponse.json({ items })
  }),
  http.get('*/api/v1/dean/students', ({ request }) => {
    const denied = guard('DEAN')
    if (denied) return denied
    const p = new URL(request.url).searchParams
    const q = p.get('q')?.toLowerCase().trim()
    const groupId = p.get('groupId')
    const risk = p.get('risk')
    const page = Number(p.get('page') ?? 1)
    const limit = Number(p.get('limit') ?? 20)
    const group = groupId ? GROUPS.find((g) => g.id === groupId) : undefined
    if (groupId && !group) return error('not_found', 404)
    const rows = staffStudents()
      .filter((s) => !group || s.groupName === group.name)
      .filter((s) => !risk || s.risk.level === risk)
      .filter(
        (s) => !q || s.fullName.toLowerCase().includes(q) || (s.studentNumber ?? '').includes(q),
      )
      .sort((a, b) => a.fullName.localeCompare(b.fullName))
    return HttpResponse.json({
      items: rows.slice((page - 1) * limit, page * limit),
      total: rows.length,
    })
  }),
]
