import { http, HttpResponse } from 'msw'
import type { AdminUserCreate, AdminUserUpdate } from '@/api/admin.types'
import { adminUsersDb } from '../admin'
import { GROUPS } from '../staff'
import { currentSession } from './auth'

const error = (code: string, status: number, fields?: Record<string, string>) =>
  HttpResponse.json({ error: { code, message: code, fields } }, { status })

function guard() {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (user.role !== 'DEAN') return error('forbidden', 403)
  return null
}

const ROLES = ['STUDENT', 'TEACHER', 'ADVISOR', 'DEAN']

export const adminHandlers = [
  http.get('*/api/v1/dean/users', ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const p = new URL(request.url).searchParams
    const role = p.get('role')
    const q = p.get('q')?.toLowerCase().trim()
    const active = p.get('isActive')
    const page = Number(p.get('page') ?? 1)
    const limit = Number(p.get('limit') ?? 20)
    const rows = adminUsersDb
      .all()
      .filter((u) => !role || u.role === role)
      .filter((u) => active === null || u.isActive === (active === 'true'))
      .filter((u) => !q || `${u.fullName} ${u.email}`.toLowerCase().includes(q))
      .sort((a, b) => a.fullName.localeCompare(b.fullName, 'ru'))
    return HttpResponse.json({
      items: rows.slice((page - 1) * limit, page * limit),
      total: rows.length,
    })
  }),
  http.post('*/api/v1/dean/users', async ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const b = (await request.json()) as AdminUserCreate
    const fields: Record<string, string> = {}
    if (!b.email?.includes('@')) fields.email = 'invalid'
    if (!b.fullName?.trim()) fields.fullName = 'required'
    if (!ROLES.includes(b.role)) fields.role = 'invalid'
    const group = GROUPS.find((g) => g.id === b.groupId)
    if (b.role === 'STUDENT') {
      if (!group) fields.groupId = b.groupId ? 'invalid' : 'required'
      if (!b.studentNumber?.trim()) fields.studentNumber = 'required'
    } else {
      if (b.groupId) fields.groupId = 'invalid'
      if (b.studentNumber) fields.studentNumber = 'invalid'
    }
    if (Object.keys(fields).length > 0) return error('validation', 422, fields)
    if (adminUsersDb.emailTaken(b.email)) return error('conflict', 409)
    const user = adminUsersDb.add({
      email: b.email,
      fullName: b.fullName.trim(),
      role: b.role,
      group: group ? { id: group.id, name: group.name } : undefined,
      studentNumber: b.studentNumber?.trim() || undefined,
    })
    return HttpResponse.json({ user, password: 'Mock-pass-2027' }, { status: 201 })
  }),
  http.patch('*/api/v1/dean/users/:id', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const id = String(params.id)
    const cur = adminUsersDb.find(id)
    if (!cur) return error('not_found', 404)
    const b = (await request.json()) as AdminUserUpdate
    if (id === currentSession()?.id && !b.isActive) {
      return error('validation', 422, { isActive: 'invalid' })
    }
    if (adminUsersDb.emailTaken(b.email, id)) return error('conflict', 409)
    const group = GROUPS.find((g) => g.id === b.groupId)
    const next = adminUsersDb.update(id, {
      email: b.email.trim().toLowerCase(),
      fullName: b.fullName.trim(),
      isActive: b.isActive,
      ...(cur.role === 'STUDENT'
        ? {
            group: group ? { id: group.id, name: group.name } : cur.group,
            studentNumber: b.studentNumber?.trim() || cur.studentNumber,
          }
        : {}),
    })
    return HttpResponse.json(next)
  }),
  http.post('*/api/v1/dean/users/:id/password', ({ params }) => {
    const denied = guard()
    if (denied) return denied
    if (!adminUsersDb.find(String(params.id))) return error('not_found', 404)
    return HttpResponse.json({ password: 'Reset-pass-2027' })
  }),
]
