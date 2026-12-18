import type {
  AttendanceResponse,
  GpaTrendResponse,
  GradeRow,
  GradesResponse,
  Semester,
  StudentSummary,
} from '@/api/student.types'
import { mockPlace } from './rating'
import type { Role, User } from '@/api/common'

// Shared by tests and the VITE_MOCK browser mode. Mirrors the seed (docs/data-model.md#seed).
export const DEMO_PASSWORD = 'demo1234'

export const demoUsers: Record<Role, User> = {
  STUDENT: {
    id: 'u-student',
    email: 'student@demo.kz',
    fullName: 'Айгерим Талгатовна Касымова',
    role: 'STUDENT',
    locale: 'ru',
    group: { id: 'g-is-23-1', name: 'IS-23-1' },
    studentNumber: '2023-101',
  },
  TEACHER: {
    id: 'u-teacher',
    email: 'teacher@demo.kz',
    fullName: 'Данияр Нурланович Ахметов',
    role: 'TEACHER',
    locale: 'ru',
  },
  ADVISOR: {
    id: 'u-advisor',
    email: 'advisor@demo.kz',
    fullName: 'Гульнара Сериковна Абдрахманова',
    role: 'ADVISOR',
    locale: 'ru',
  },
  DEAN: {
    id: 'u-dean',
    email: 'dean@demo.kz',
    fullName: 'Ержан Муратович Бекмухамедов',
    role: 'DEAN',
    locale: 'ru',
  },
}

/**
 * The golden student's numbers (docs/testing.md#golden), rounded to 2 decimals like the API:
 * GPA = 40.15 / 15, attendance = 30 / 38 (28 present + 2 late of 38 counted sessions).
 * Ranks come from the mock rating of 20 students (src/mocks/rating.ts).
 */
export const goldenStudentSummary: StudentSummary = {
  gpa: 2.68,
  creditsEarned: 12,
  attendanceRate: 78.95,
  rank: { gpa: mockPlace('gpa'), gpaPlus: mockPlace('gpa_plus') },
  risk: {
    level: 'MEDIUM',
    score: 3,
    reasons: ['ATTENDANCE_WARNING', 'DEBT:Discrete Mathematics'],
    method: 'RULES',
  },
  achievements: { approved: 1, pending: 1, points: 30 },
}

export const PREVIOUS_SEMESTER_ID = 'sem-prev'
export const CURRENT_SEMESTER_ID = 'sem-curr'

/** Newest first, like the API. */
export const semesters: Semester[] = [
  {
    id: CURRENT_SEMESTER_ID,
    name: '2026 Autumn',
    startDate: '2026-09-07',
    endDate: '2026-12-25',
    isCurrent: true,
  },
  {
    id: PREVIOUS_SEMESTER_ID,
    name: '2026 Spring',
    startDate: '2026-02-02',
    endDate: '2026-05-29',
    isCurrent: false,
  },
]

const subject = (code: string, name: string, credits: number) => ({ code, name, credits })

/** Previous semester: complete, totals 85 / 68 / 97 / 48 (docs/testing.md#golden). */
const goldenPreviousGrades: GradeRow[] = [
  {
    offeringId: 'off-alg',
    subject: subject('ALG', 'Algorithms and Data Structures', 5),
    teacherName: 'Данияр Нурланович Ахметов',
    rk1: 90,
    rk2: 85,
    exam: 82,
    total: 85,
    letter: 'B+',
    points: 3.33,
  },
  {
    offeringId: 'off-db',
    subject: subject('DB', 'Databases', 3),
    teacherName: 'Ольга Петровна Смирнова',
    rk1: 70,
    rk2: 76,
    exam: 60,
    total: 68,
    letter: 'C',
    points: 2,
  },
  {
    offeringId: 'off-dm',
    subject: subject('DM', 'Discrete Mathematics', 3),
    teacherName: 'Асель Кайратовна Жумабаева',
    rk1: 50,
    rk2: 56,
    exam: 40,
    total: 48,
    letter: 'FX',
    points: 0.5,
  },
  {
    offeringId: 'off-web',
    subject: subject('WEB', 'Web Development', 4),
    teacherName: 'Данияр Нурланович Ахметов',
    rk1: 96,
    rk2: 100,
    exam: 95,
    total: 97,
    letter: 'A',
    points: 4,
  },
]

/** Current semester: RK1 only, no totals. */
const goldenCurrentGrades: GradeRow[] = [
  {
    offeringId: 'off-net',
    subject: subject('NET', 'Computer Networks', 3),
    teacherName: 'Тимур Русланович Омаров',
    rk1: 84,
  },
  {
    offeringId: 'off-os',
    subject: subject('OS', 'Operating Systems', 4),
    teacherName: 'Данияр Нурланович Ахметов',
    rk1: 78,
  },
  {
    offeringId: 'off-se',
    subject: subject('SE', 'Software Engineering', 4),
    teacherName: 'Данияр Нурланович Ахметов',
    rk1: 71,
  },
  {
    offeringId: 'off-stat',
    subject: subject('STAT', 'Probability and Statistics', 3),
    teacherName: 'Елена Сергеевна Морозова',
    rk1: 66,
  },
]

export function goldenGrades(semesterId: string | null): GradesResponse | null {
  if (semesterId === null || semesterId === CURRENT_SEMESTER_ID)
    return { items: goldenCurrentGrades }
  if (semesterId === PREVIOUS_SEMESTER_ID) return { items: goldenPreviousGrades, semesterGpa: 2.68 }
  return null
}

export const goldenTrend: GpaTrendResponse = {
  items: [{ semesterId: PREVIOUS_SEMESTER_ID, name: '2026 Spring', gpa: 2.68 }],
}

/** Current semester: 28 present, 2 late, 8 absent, 2 excused (30 of 38 = 79%). */
const currentAttendance: AttendanceResponse = {
  rate: 78.95,
  items: [
    {
      offeringId: 'off-net',
      subjectName: 'Computer Networks',
      present: 7,
      late: 1,
      absent: 2,
      excused: 0,
      rate: 80,
    },
    {
      offeringId: 'off-os',
      subjectName: 'Operating Systems',
      present: 8,
      late: 1,
      absent: 1,
      excused: 0,
      rate: 90,
    },
    {
      offeringId: 'off-se',
      subjectName: 'Software Engineering',
      present: 7,
      late: 0,
      absent: 2,
      excused: 1,
      rate: 77.78,
    },
    {
      offeringId: 'off-stat',
      subjectName: 'Probability and Statistics',
      present: 6,
      late: 0,
      absent: 3,
      excused: 1,
      rate: 66.67,
    },
  ],
}

const previousAttendance: AttendanceResponse = {
  rate: 100,
  items: goldenPreviousGrades.map((g) => ({
    offeringId: g.offeringId,
    subjectName: g.subject.name,
    present: 32,
    late: 0,
    absent: 0,
    excused: 0,
    rate: 100,
  })),
}

export function goldenAttendance(semesterId: string | null): AttendanceResponse | null {
  if (semesterId === null || semesterId === CURRENT_SEMESTER_ID) return currentAttendance
  if (semesterId === PREVIOUS_SEMESTER_ID) return previousAttendance
  return null
}
