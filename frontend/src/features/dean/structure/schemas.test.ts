import { describe, expect, it } from 'vitest'
import {
  groupSchema,
  offeringSchema,
  semesterSchema,
  subjectSchema,
  toGroupInput,
  toSemesterInput,
  toSubjectInput,
} from './schemas'

const codes = (r: { error?: { issues: { path: PropertyKey[]; message: string }[] } }) => {
  const out: Record<string, string> = {}
  for (const i of r.error?.issues ?? []) out[String(i.path[0])] ??= i.message // the first issue of a field wins
  return out
}

describe('structure forms', () => {
  it('group: course 1–4 and an optional advisor', () => {
    expect(codes(groupSchema.safeParse({ name: '', course: '5', advisorId: '' }))).toEqual({
      name: 'required',
      course: 'required',
    })
    expect(toGroupInput({ name: ' IS-24-1 ', course: '2', advisorId: '' })).toEqual({
      name: 'IS-24-1',
      course: 2,
    })
    expect(toGroupInput({ name: 'A', course: '1', advisorId: 'u1' }).advisorId).toBe('u1')
  })

  it('subject: credits are a whole number 1–10', () => {
    const base = { code: 'CS', name: 'Algo' }
    expect(codes(subjectSchema.safeParse({ ...base, credits: '' }))).toEqual({
      credits: 'required',
    })
    expect(codes(subjectSchema.safeParse({ ...base, credits: '2.5' }))).toEqual({
      credits: 'invalid',
    })
    expect(codes(subjectSchema.safeParse({ ...base, credits: '11' }))).toEqual({
      credits: 'out_of_range',
    })
    expect(toSubjectInput({ code: ' CS ', name: ' Algo ', credits: '5' })).toEqual({
      code: 'CS',
      name: 'Algo',
      credits: 5,
    })
  })

  it('semester: the end is after the start', () => {
    const v = { name: 'S', startDate: '2026-09-01', endDate: '2026-09-01', isCurrent: false }
    expect(codes(semesterSchema.safeParse(v))).toEqual({ endDate: 'out_of_range' })
    expect(semesterSchema.safeParse({ ...v, endDate: '2027-01-31' }).success).toBe(true)
    expect(toSemesterInput({ ...v, name: ' S ' }).name).toBe('S')
  })

  it('offering: every reference is required', () => {
    expect(
      Object.keys(
        codes(
          offeringSchema.safeParse({ subjectId: '', groupId: '', teacherId: '', semesterId: '' }),
        ),
      ),
    ).toEqual(['subjectId', 'groupId', 'teacherId', 'semesterId'])
  })
})
