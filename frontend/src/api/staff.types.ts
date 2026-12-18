// Mirrors docs/api.md#advisor, #staff and #dean.
import type { Achievement } from './achievements.types'
import type { AchievementType, User } from './common'
import type {
  AttendanceResponse,
  GpaTrendResponse,
  GradeRow,
  RatingRow,
  Risk,
  StudentSummary,
} from './student.types'

export interface GroupRef {
  id: string
  name: string
  course: number
}

export interface RiskSplit {
  low: number
  medium: number
  high: number
}

export interface AdvisorOverview {
  group: GroupRef
  studentCount: number
  avgGpa: number | null
  attendanceRate?: number
  risk: RiskSplit
  pendingReviews: number
}

/** A row of the advisor's and the dean's student lists. */
export interface StaffStudentRow {
  studentId: string
  fullName: string
  studentNumber?: string
  groupName?: string
  gpa: number | null
  attendanceRate?: number
  risk: Risk
  points: number
}

export interface StudentProfile {
  user: User
  summary: StudentSummary
  /** Current semester. */
  grades: GradeRow[]
  gpaTrend: GpaTrendResponse
  attendance: AttendanceResponse
  achievements: Achievement[]
}

export interface DeanTotals {
  students: number
  avgGpa: number | null
  attendanceRate?: number
  atRisk: number
}

export interface DeanGroupRow {
  id: string
  name: string
  course: number
  students: number
  avgGpa: number | null
  attendanceRate?: number
  risk: RiskSplit
  points: number
}

export interface DeanAnalytics {
  totals: DeanTotals
  groups: DeanGroupRow[]
  gradeDistribution: { letter: string; count: number }[]
  achievementsByType: { type: AchievementType; count: number }[]
  topStudents: RatingRow[]
}

export interface DeanGroupInfo {
  id: string
  name: string
  course: number
  advisorId?: string | null
  advisorName: string
  students: number
}
