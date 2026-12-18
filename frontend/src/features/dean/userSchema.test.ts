import { describe, expect, it } from 'vitest'
import {
  EMPTY_USER,
  toCreateInput,
  toUpdateInput,
  userSchema,
  type UserFormValues,
} from './userSchema'

const student: UserFormValues = {
  role: 'STUDENT',
  email: ' New.Student@Demo.kz ',
  fullName: ' New Student ',
  groupId: 'g1',
  studentNumber: ' S-900 ',
}

const codes = (v: UserFormValues) =>
  Object.fromEntries(
    (userSchema.safeParse(v).error?.issues ?? []).map((i) => [String(i.path[0]), i.message]),
  )

describe('userSchema', () => {
  it('accepts a complete student and a teacher without group fields', () => {
    expect(userSchema.safeParse(student).success).toBe(true)
    expect(
      userSchema.safeParse({ ...EMPTY_USER, role: 'TEACHER', email: 't@demo.kz', fullName: 'T' })
        .success,
    ).toBe(true)
  })

  it('requires a group and a number for a student only', () => {
    expect(codes({ ...student, groupId: '', studentNumber: '' })).toEqual({
      groupId: 'required',
      studentNumber: 'required',
    })
    expect(codes({ ...EMPTY_USER, role: 'ADVISOR', email: 'a@demo.kz', fullName: 'A' })).toEqual({})
  })

  it('checks the role, the email and the name', () => {
    expect(codes({ ...student, role: '' }).role).toBe('required')
    expect(codes({ ...student, email: 'nope' }).email).toBe('invalid')
    expect(codes({ ...student, email: 'a@b' }).email).toBe('invalid')
    expect(codes({ ...student, fullName: '  ' }).fullName).toBe('required')
  })
})

describe('request bodies', () => {
  it('creates a student with a normalised email and the group fields', () => {
    expect(toCreateInput(student)).toEqual({
      email: 'new.student@demo.kz',
      fullName: 'New Student',
      role: 'STUDENT',
      groupId: 'g1',
      studentNumber: 'S-900',
    })
  })

  it('drops the group fields of everybody else', () => {
    const body = toCreateInput({ ...student, role: 'TEACHER' })
    expect(body).toEqual({ email: 'new.student@demo.kz', fullName: 'New Student', role: 'TEACHER' })
    expect('groupId' in body).toBe(false)
  })

  it('an update has no role and keeps the activity flag it is given', () => {
    const body = toUpdateInput(student, false)
    expect(body).toMatchObject({ isActive: false, groupId: 'g1', studentNumber: 'S-900' })
    expect('role' in body).toBe(false)
  })
})
