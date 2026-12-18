import { z } from 'zod'
import type { GroupInput, OfferingInput, SemesterInput, SubjectInput } from '@/api/structure.types'

// Messages are field error codes (required, invalid, too_long, out_of_range) mapped to translated text.

export const groupSchema = z.object({
  name: z.string().trim().min(1, 'required').max(40, 'too_long'),
  course: z.string().refine((v) => ['1', '2', '3', '4'].includes(v), 'required'),
  advisorId: z.string(),
})
export type GroupFormValues = z.infer<typeof groupSchema>
export const EMPTY_GROUP: GroupFormValues = { name: '', course: '', advisorId: '' }

export function toGroupInput(v: GroupFormValues): GroupInput {
  return {
    name: v.name.trim(),
    course: Number(v.course),
    ...(v.advisorId ? { advisorId: v.advisorId } : {}),
  }
}

export const subjectSchema = z.object({
  code: z.string().trim().min(1, 'required').max(20, 'too_long'),
  name: z.string().trim().min(1, 'required').max(160, 'too_long'),
  credits: z
    .string()
    .trim()
    .min(1, 'required')
    .refine((v) => /^\d+$/.test(v), 'invalid')
    .refine((v) => Number(v) >= 1 && Number(v) <= 10, 'out_of_range'),
})
export type SubjectFormValues = z.infer<typeof subjectSchema>
export const EMPTY_SUBJECT: SubjectFormValues = { code: '', name: '', credits: '' }

export const toSubjectInput = (v: SubjectFormValues): SubjectInput => ({
  code: v.code.trim(),
  name: v.name.trim(),
  credits: Number(v.credits),
})

export const semesterSchema = z
  .object({
    name: z.string().trim().min(1, 'required').max(60, 'too_long'),
    startDate: z.string().min(1, 'required'),
    endDate: z.string().min(1, 'required'),
    isCurrent: z.boolean(),
  })
  .superRefine((v, ctx) => {
    if (v.startDate && v.endDate && v.endDate <= v.startDate)
      ctx.addIssue({ code: 'custom', path: ['endDate'], message: 'out_of_range' }) // end after start
  })
export type SemesterFormValues = z.infer<typeof semesterSchema>
export const EMPTY_SEMESTER: SemesterFormValues = {
  name: '',
  startDate: '',
  endDate: '',
  isCurrent: false,
}
export const toSemesterInput = (v: SemesterFormValues): SemesterInput => ({
  ...v,
  name: v.name.trim(),
})

export const offeringSchema = z.object({
  subjectId: z.string().min(1, 'required'),
  groupId: z.string().min(1, 'required'),
  teacherId: z.string().min(1, 'required'),
  semesterId: z.string().min(1, 'required'),
})
export type OfferingFormValues = z.infer<typeof offeringSchema>
export const EMPTY_OFFERING: OfferingFormValues = {
  subjectId: '',
  groupId: '',
  teacherId: '',
  semesterId: '',
}
export const toOfferingInput = (v: OfferingFormValues): OfferingInput => ({ ...v })
