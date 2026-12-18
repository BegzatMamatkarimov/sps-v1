import type { DeanAnalytics, StaffStudentRow, StudentProfile } from '@/api/staff.types'
import type { Risk } from '@/api/student.types'
import { achievementsDb } from './achievements'
import {
  demoUsers,
  goldenAttendance,
  goldenGrades,
  goldenStudentSummary,
  goldenTrend,
} from './data'
import { mockPeers, mockRating } from './rating'

// The people behind the advisor and dean screens: the two groups of the rating mock (IS-23-1 with the
// golden student, IS-23-2) with deterministic attendance, points and a risk that follows the GPA.

const GOLDEN_ID = 'u-student'

function riskOf(gpa: number, isGolden: boolean): Risk {
  if (isGolden) return goldenStudentSummary.risk
  if (gpa < 2.3)
    return { level: 'HIGH', score: 5, reasons: ['LOW_GPA', 'LOW_ATTENDANCE'], method: 'RULES' }
  if (gpa < 2.75)
    return { level: 'MEDIUM', score: 3, reasons: ['ATTENDANCE_WARNING'], method: 'RULES' }
  return { level: 'LOW', score: 0, reasons: [], method: 'RULES' }
}

export function staffStudents(): StaffStudentRow[] {
  return mockPeers('course').map((p, i) => {
    const golden = p.id === GOLDEN_ID
    const risk = riskOf(p.gpa, golden)
    return {
      studentId: p.id,
      fullName: p.name,
      studentNumber: `2023-${String(101 + i).padStart(3, '0')}`,
      groupName: p.group,
      gpa: p.gpa,
      attendanceRate: golden
        ? 78.95
        : risk.level === 'HIGH'
          ? 62
          : risk.level === 'MEDIUM'
            ? 76.5
            : 93 - (i % 5),
      risk,
      points: golden ? 30 : p.points,
    }
  })
}

export const GROUPS = [
  { id: 'g-is-23-1', name: 'IS-23-1', course: 2, advisorName: demoUsers.ADVISOR.fullName },
  { id: 'g-is-23-2', name: 'IS-23-2', course: 2, advisorName: 'Серик Муратович Оспанов' },
]

/** The student page of any mock student; non-golden students get a short synthetic page. */
export function staffProfile(id: string): StudentProfile | undefined {
  const row = staffStudents().find((s) => s.studentId === id)
  if (!row) return undefined
  const group = GROUPS.find((g) => g.name === row.groupName)
  const user = {
    id,
    email: `${id}@demo.kz`,
    fullName: row.fullName,
    role: 'STUDENT' as const,
    locale: 'ru' as const,
    group: group && { id: group.id, name: group.name },
    studentNumber: row.studentNumber,
  }
  if (id === GOLDEN_ID) {
    return {
      user: demoUsers.STUDENT,
      summary: goldenStudentSummary,
      grades: goldenGrades(null)?.items ?? [],
      gpaTrend: goldenTrend,
      attendance: goldenAttendance(null) ?? { items: [] },
      achievements: achievementsDb.all().filter((a) => a.studentId === GOLDEN_ID),
    }
  }
  return {
    user,
    summary: {
      gpa: row.gpa,
      semesterGpa: row.gpa ?? undefined,
      creditsEarned: 12,
      attendanceRate: row.attendanceRate,
      rank: { gpa: { place: 1, of: 20 }, gpaPlus: { place: 1, of: 20 } },
      risk: row.risk,
      achievements: { approved: row.points > 0 ? 1 : 0, pending: 0, points: row.points },
    },
    grades: [],
    gpaTrend: {
      items:
        row.gpa === null ? [] : [{ semesterId: 'sem-prev', name: '2026 Spring', gpa: row.gpa }],
    },
    attendance: { rate: row.attendanceRate, items: [] },
    achievements: [],
  }
}

const LETTERS = ['A', 'A-', 'B+', 'B', 'B-', 'C+', 'C', 'C-', 'D+', 'D', 'FX', 'F']
const TYPES = ['HACKATHON', 'OLYMPIAD', 'CERTIFICATE', 'PUBLICATION', 'SPORT'] as const

const mean = (v: number[]) =>
  v.length ? Math.round((v.reduce((a, b) => a + b, 0) / v.length) * 100) / 100 : null

/** Faculty analytics of the mock people; the grade distribution is a fixed plausible curve. */
export function deanAnalytics(): DeanAnalytics {
  const people = staffStudents()
  const split = (rows: StaffStudentRow[]) => ({
    low: rows.filter((r) => r.risk.level === 'LOW').length,
    medium: rows.filter((r) => r.risk.level === 'MEDIUM').length,
    high: rows.filter((r) => r.risk.level === 'HIGH').length,
  })
  const rates = (rows: StaffStudentRow[]) =>
    mean(rows.flatMap((r) => (r.attendanceRate === undefined ? [] : [r.attendanceRate]))) ??
    undefined
  const gpas = (rows: StaffStudentRow[]) =>
    mean(rows.flatMap((r) => (r.gpa === null ? [] : [r.gpa])))
  const approved = achievementsDb.all().filter((a) => a.status === 'APPROVED')
  return {
    totals: {
      students: people.length,
      avgGpa: gpas(people),
      attendanceRate: rates(people),
      atRisk: people.filter((p) => p.risk.level !== 'LOW').length,
    },
    groups: GROUPS.map((g) => {
      const rows = people.filter((p) => p.groupName === g.name)
      return {
        id: g.id,
        name: g.name,
        course: g.course,
        students: rows.length,
        avgGpa: gpas(rows),
        attendanceRate: rates(rows),
        risk: split(rows),
        points: rows.reduce((n, r) => n + r.points, 0),
      }
    }),
    gradeDistribution: LETTERS.map((letter, i) => ({
      letter,
      count: [6, 9, 12, 15, 14, 11, 9, 6, 4, 3, 2, 1][i]!,
    })),
    achievementsByType: TYPES.map((type) => ({
      type,
      count: approved.filter((a) => a.type === type).length + (type === 'HACKATHON' ? 3 : 1),
    })),
    topStudents: mockRating('gpa_plus', 'course')
      .items.slice(0, 5)
      .map((r) => ({ ...r, isMe: false })),
  }
}
