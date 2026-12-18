import { z } from 'zod'
import type { AdminUser, AdminUserCreate, AdminUserUpdate } from '@/api/admin.types'
import { ROLES, type Role } from '@/api/common'

// Messages are field error codes (required, invalid, too_long) mapped to translated text.
const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export const userSchema = z
  .object({
    role: z.string().refine((v) => (ROLES as readonly string[]).includes(v), 'required'),
    email: z.string().trim().min(1, 'required').max(254, 'too_long').regex(EMAIL, 'invalid'),
    fullName: z.string().trim().min(1, 'required').max(120, 'too_long'),
    groupId: z.string(),
    studentNumber: z.string().trim().max(30, 'too_long'),
  })
  .superRefine((v, ctx) => {
    if (v.role !== 'STUDENT') return
    if (!v.groupId) ctx.addIssue({ code: 'custom', path: ['groupId'], message: 'required' })
    if (!v.studentNumber)
      ctx.addIssue({ code: 'custom', path: ['studentNumber'], message: 'required' })
  })

export type UserFormValues = z.infer<typeof userSchema>

export const EMPTY_USER: UserFormValues = {
  role: '',
  email: '',
  fullName: '',
  groupId: '',
  studentNumber: '',
}

/** The group and the student number belong to students only. */
function studentFields(v: UserFormValues) {
  return v.role === 'STUDENT'
    ? { groupId: v.groupId, studentNumber: v.studentNumber.trim() }
    : ({} as { groupId?: string; studentNumber?: string })
}

export function toCreateInput(v: UserFormValues): AdminUserCreate {
  return {
    email: v.email.trim().toLowerCase(),
    fullName: v.fullName.trim(),
    role: v.role as Role,
    ...studentFields(v),
  }
}

/** The role cannot change after creation, so it is not part of the update body. */
export function toUpdateInput(v: UserFormValues, isActive: boolean): AdminUserUpdate {
  return {
    email: v.email.trim().toLowerCase(),
    fullName: v.fullName.trim(),
    isActive,
    ...studentFields(v),
  }
}

export function fromUser(u: AdminUser): UserFormValues {
  return {
    role: u.role,
    email: u.email,
    fullName: u.fullName,
    groupId: u.group?.id ?? '',
    studentNumber: u.studentNumber ?? '',
  }
}
