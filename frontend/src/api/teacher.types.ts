// Mirrors docs/api.md#teacher.
import type { Risk } from './student.types'

export interface Subject {
  code: string
  name: string
  credits: number
}

export interface OfferingSummary {
  id: string
  subject: Subject
  groupName: string
  studentCount: number
  avgTotal?: number
  atRiskCount: number
}

export interface OfferingStudent {
  studentId: string
  fullName: string
  rk1?: number
  rk2?: number
  exam?: number
  total?: number
  letter?: string
  attendanceRate?: number
  risk: Risk
}

export interface OfferingHeader {
  id: string
  subject: Subject
  groupName: string
  semesterId: string
  semesterName: string
  startDate: string
  endDate: string
}

export interface OfferingDetail {
  offering: OfferingHeader
  students: OfferingStudent[]
}

export type GradeKind = 'RK1' | 'RK2' | 'EXAM'

/** One changed cell of the gradebook; `null` deletes the grade. */
export interface GradeChange {
  studentId: string
  kind: GradeKind
  score: number | null
}

export type AttendanceStatus = 'PRESENT' | 'LATE' | 'ABSENT' | 'EXCUSED'

export interface AttendanceItem {
  studentId: string
  fullName: string
  status?: AttendanceStatus
}

export interface AttendanceDay {
  date: string
  startDate: string
  endDate: string
  items: AttendanceItem[]
}

export interface AttendanceMark {
  studentId: string
  status: AttendanceStatus
}

export interface AtRiskStudent {
  studentId: string
  fullName: string
  groupName: string
  risk: Risk
}
