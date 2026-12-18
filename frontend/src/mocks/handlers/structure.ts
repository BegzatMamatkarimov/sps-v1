import { http, HttpResponse } from 'msw'
import type {
  GroupInput,
  OfferingInput,
  SemesterInput,
  Subject,
  SubjectInput,
} from '@/api/structure.types'
import { adminUsersDb } from '../admin'
import { structureDb } from '../structure'
import { currentSession } from './auth'

const error = (
  code: string,
  status: number,
  extra: { fields?: Record<string, string>; blockers?: Record<string, number> } = {},
) => HttpResponse.json({ error: { code, message: code, ...extra } }, { status })

function guard() {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (user.role !== 'DEAN') return error('forbidden', 403)
  return null
}

const blocked = (counts: Record<string, number>) => {
  const blockers = Object.fromEntries(Object.entries(counts).filter(([, n]) => n > 0))
  return Object.keys(blockers).length > 0 ? error('conflict', 409, { blockers }) : null
}

export const structureHandlers = [
  // the lists the other screens already read, now backed by editable state
  http.get('*/api/v1/dean/groups', () => {
    const denied = guard()
    return denied ?? HttpResponse.json({ items: structureDb.get().groups })
  }),
  http.get('*/api/v1/semesters', () => {
    if (!currentSession()) return error('unauthorized', 401)
    return HttpResponse.json({ items: structureDb.get().semesters })
  }),
  http.get('*/api/v1/dean/subjects', () => {
    const denied = guard()
    return denied ?? HttpResponse.json({ items: structureDb.get().subjects })
  }),

  // groups
  http.post('*/api/v1/dean/groups', async ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const b = (await request.json()) as GroupInput
    const { groups } = structureDb.get()
    if (groups.some((g) => g.name === b.name.trim())) return error('conflict', 409)
    const group = {
      id: structureDb.nextId('g'),
      name: b.name.trim(),
      course: b.course,
      advisorId: b.advisorId ?? null,
      advisorName: structureDb.advisorName(b.advisorId),
      students: 0,
    }
    structureDb.set({ groups: [...groups, group] })
    return HttpResponse.json(group, { status: 201 })
  }),
  http.patch('*/api/v1/dean/groups/:id', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const b = (await request.json()) as GroupInput
    const { groups } = structureDb.get()
    const cur = groups.find((g) => g.id === params.id)
    if (!cur) return error('not_found', 404)
    if (groups.some((g) => g.id !== cur.id && g.name === b.name.trim()))
      return error('conflict', 409)
    const next = {
      ...cur,
      name: b.name.trim(),
      course: b.course,
      advisorId: b.advisorId ?? null,
      advisorName: structureDb.advisorName(b.advisorId),
    }
    structureDb.set({ groups: groups.map((g) => (g.id === cur.id ? next : g)) })
    return HttpResponse.json(next)
  }),
  http.delete('*/api/v1/dean/groups/:id', ({ params }) => {
    const denied = guard()
    if (denied) return denied
    const { groups, offerings } = structureDb.get()
    const cur = groups.find((g) => g.id === params.id)
    if (!cur) return error('not_found', 404)
    const stop = blocked({
      students: cur.students,
      offerings: offerings.filter((o) => o.group.id === cur.id).length,
    })
    if (stop) return stop
    structureDb.set({ groups: groups.filter((g) => g.id !== cur.id) })
    return new HttpResponse(null, { status: 204 })
  }),

  // subjects
  http.post('*/api/v1/dean/subjects', async ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const b = (await request.json()) as SubjectInput
    const { subjects } = structureDb.get()
    if (subjects.some((s) => s.code === b.code.trim())) return error('conflict', 409)
    const subject: Subject = {
      id: structureDb.nextId('sub'),
      ...b,
      code: b.code.trim(),
      offerings: 0,
    }
    structureDb.set({ subjects: [...subjects, subject] })
    return HttpResponse.json(subject, { status: 201 })
  }),
  http.patch('*/api/v1/dean/subjects/:id', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const b = (await request.json()) as SubjectInput
    const { subjects } = structureDb.get()
    const cur = subjects.find((s) => s.id === params.id)
    if (!cur) return error('not_found', 404)
    if (subjects.some((s) => s.id !== cur.id && s.code === b.code.trim()))
      return error('conflict', 409)
    const next = { ...cur, ...b, code: b.code.trim() }
    structureDb.set({ subjects: subjects.map((s) => (s.id === cur.id ? next : s)) })
    return HttpResponse.json(next)
  }),
  http.delete('*/api/v1/dean/subjects/:id', ({ params }) => {
    const denied = guard()
    if (denied) return denied
    const { subjects } = structureDb.get()
    const cur = subjects.find((s) => s.id === params.id)
    if (!cur) return error('not_found', 404)
    const stop = blocked({ offerings: cur.offerings })
    if (stop) return stop
    structureDb.set({ subjects: subjects.filter((s) => s.id !== cur.id) })
    return new HttpResponse(null, { status: 204 })
  }),

  // semesters
  http.post('*/api/v1/dean/semesters', async ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const b = (await request.json()) as SemesterInput
    if (b.endDate <= b.startDate)
      return error('validation', 422, { fields: { endDate: 'out_of_range' } })
    const { semesters } = structureDb.get()
    const created = { id: structureDb.nextId('sem'), ...b }
    const all = [...semesters.map((s) => (b.isCurrent ? { ...s, isCurrent: false } : s)), created]
    structureDb.set({ semesters: all.sort((a, c) => c.startDate.localeCompare(a.startDate)) })
    return HttpResponse.json(created, { status: 201 })
  }),
  http.patch('*/api/v1/dean/semesters/:id', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const b = (await request.json()) as SemesterInput
    const { semesters } = structureDb.get()
    const cur = semesters.find((s) => s.id === params.id)
    if (!cur) return error('not_found', 404)
    if (b.endDate <= b.startDate)
      return error('validation', 422, { fields: { endDate: 'out_of_range' } })
    if (cur.isCurrent && !b.isCurrent)
      return error('validation', 422, { fields: { isCurrent: 'invalid' } })
    const next = { ...cur, ...b }
    structureDb.set({
      semesters: semesters
        .map((s) => (s.id === cur.id ? next : b.isCurrent ? { ...s, isCurrent: false } : s))
        .sort((a, c) => c.startDate.localeCompare(a.startDate)),
    })
    return HttpResponse.json(next)
  }),
  http.delete('*/api/v1/dean/semesters/:id', ({ params }) => {
    const denied = guard()
    if (denied) return denied
    const { semesters, offerings } = structureDb.get()
    const cur = semesters.find((s) => s.id === params.id)
    if (!cur) return error('not_found', 404)
    const stop = blocked({
      offerings: offerings.filter((o) => o.semester.id === cur.id).length,
      current: cur.isCurrent ? 1 : 0,
    })
    if (stop) return stop
    structureDb.set({ semesters: semesters.filter((s) => s.id !== cur.id) })
    return new HttpResponse(null, { status: 204 })
  }),

  // offerings
  http.get('*/api/v1/dean/offerings', ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const p = new URL(request.url).searchParams
    const items = structureDb
      .get()
      .offerings.filter((o) => !p.get('semesterId') || o.semester.id === p.get('semesterId'))
      .filter((o) => !p.get('groupId') || o.group.id === p.get('groupId'))
    return HttpResponse.json({ items })
  }),
  http.post('*/api/v1/dean/offerings', async ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const made = buildOffering((await request.json()) as OfferingInput)
    if (made instanceof Response) return made
    const { offerings } = structureDb.get()
    if (isDuplicate(offerings, made)) return error('conflict', 409)
    structureDb.set({ offerings: [...offerings, made] })
    return HttpResponse.json(made, { status: 201 })
  }),
  http.patch('*/api/v1/dean/offerings/:id', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const { offerings } = structureDb.get()
    const cur = offerings.find((o) => o.id === params.id)
    if (!cur) return error('not_found', 404)
    const made = buildOffering((await request.json()) as OfferingInput)
    if (made instanceof Response) return made
    const next = { ...made, id: cur.id, grades: cur.grades, attendance: cur.attendance }
    if (
      isDuplicate(
        offerings.filter((o) => o.id !== cur.id),
        next,
      )
    )
      return error('conflict', 409)
    structureDb.set({ offerings: offerings.map((o) => (o.id === cur.id ? next : o)) })
    return HttpResponse.json(next)
  }),
  http.delete('*/api/v1/dean/offerings/:id', ({ params }) => {
    const denied = guard()
    if (denied) return denied
    const { offerings } = structureDb.get()
    const cur = offerings.find((o) => o.id === params.id)
    if (!cur) return error('not_found', 404)
    const stop = blocked({ grades: cur.grades, attendance: cur.attendance })
    if (stop) return stop
    structureDb.set({ offerings: offerings.filter((o) => o.id !== cur.id) })
    return new HttpResponse(null, { status: 204 })
  }),
]

function isDuplicate(
  list: { subject: { id: string }; group: { id: string }; semester: { id: string } }[],
  o: { subject: { id: string }; group: { id: string }; semester: { id: string } },
) {
  return list.some(
    (x) =>
      x.subject.id === o.subject.id && x.group.id === o.group.id && x.semester.id === o.semester.id,
  )
}

/** Resolves the references of an offering body; a bad one is a 422 on that field. */
function buildOffering(b: OfferingInput) {
  const { subjects, groups, semesters } = structureDb.get()
  const subject = subjects.find((s) => s.id === b.subjectId)
  const group = groups.find((g) => g.id === b.groupId)
  const semester = semesters.find((s) => s.id === b.semesterId)
  const teacher = adminUsersDb.find(b.teacherId)
  const fields: Record<string, string> = {}
  if (!subject) fields.subjectId = 'invalid'
  if (!group) fields.groupId = 'invalid'
  if (!semester) fields.semesterId = 'invalid'
  if (teacher?.role !== 'TEACHER') fields.teacherId = 'invalid'
  if (!subject || !group || !semester || !teacher || Object.keys(fields).length > 0) {
    return error('validation', 422, { fields })
  }
  return {
    id: structureDb.nextId('off'),
    subject: { id: subject.id, code: subject.code, name: subject.name },
    group: { id: group.id, name: group.name },
    teacher: { id: teacher.id, name: teacher.fullName },
    semester: { id: semester.id, name: semester.name },
    grades: 0,
    attendance: 0,
  }
}
