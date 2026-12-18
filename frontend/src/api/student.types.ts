import type { RiskLevel } from './common'

// Mirrors docs/api.md#shared-types and #student.
export type RiskMethod = 'RULES' | 'ML'

export interface Risk {
  level: RiskLevel
  score: number
  reasons: string[]
  /** how the level was computed (stage F-C); under ML `probability` is the model's estimate */
  method: RiskMethod
  probability?: number
}

export interface StudentSummary {
  /** null until the first semester is completed */
  gpa: number | null
  semesterGpa?: number
  creditsEarned: number
  attendanceRate?: number
  /** places within the student's group */
  rank: {
    gpa: { place: number; of: number }
    gpaPlus: { place: number; of: number }
  }
  risk: Risk
  achievements: { approved: number; pending: number; points: number }
}

export interface Semester {
  id: string
  name: string
  startDate: string
  endDate: string
  isCurrent: boolean
}

export interface GradeRow {
  offeringId: string
  subject: { code: string; name: string; credits: number }
  teacherName: string
  rk1?: number
  rk2?: number
  exam?: number
  total?: number
  letter?: string
  points?: number
}

export interface GradesResponse {
  items: GradeRow[]
  semesterGpa?: number
}

export interface GpaTrendResponse {
  items: { semesterId: string; name: string; gpa: number }[]
}

export interface AttendanceRow {
  offeringId: string
  subjectName: string
  present: number
  late: number
  absent: number
  excused: number
  rate?: number
}

export interface AttendanceResponse {
  rate?: number
  items: AttendanceRow[]
}

export type RatingMode = 'gpa' | 'gpa_plus'
export type RatingScope = 'group' | 'course'

export interface RatingRow {
  rank: number
  studentId: string
  fullName: string
  groupName: string
  gpa: number
  points: number
  score: number
  isMe: boolean
}

export interface RatingResponse {
  items: RatingRow[]
  me: RatingRow
}
