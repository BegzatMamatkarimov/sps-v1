import type { Risk } from '@/api/student.types'
import type {
  AttendanceDay,
  AttendanceMark,
  AttendanceStatus,
  GradeChange,
  OfferingDetail,
  OfferingStudent,
  OfferingSummary,
  Subject,
} from '@/api/teacher.types'
import { CURRENT_SEMESTER_ID, semesters } from './data'

// In-memory workspace of the demo teacher (and of tests): three offerings of the current semester with
// students, grades and attendance. Totals and letters are computed like the server does
// (weights 0.3/0.3/0.4, the scale of docs/data-model.md#defaults), so a save "replaces" them honestly.

const SCALE: [number, string][] = [
  [95, 'A'],
  [90, 'A-'],
  [85, 'B+'],
  [80, 'B'],
  [75, 'B-'],
  [70, 'C+'],
  [65, 'C'],
  [60, 'C-'],
  [55, 'D+'],
  [50, 'D'],
  [25, 'FX'],
  [0, 'F'],
]

export function totalOf(rk1?: number, rk2?: number, exam?: number): number | undefined {
  if (rk1 === undefined || rk2 === undefined || exam === undefined) return undefined
  return Math.floor(0.3 * rk1 + 0.3 * rk2 + 0.4 * exam + 0.5)
}

const letterOf = (total: number) => SCALE.find(([min]) => total >= min)?.[1]

interface Row {
  studentId: string
  fullName: string
  rk1?: number
  rk2?: number
  exam?: number
  risk: Risk
  attendance: Record<string, AttendanceStatus> // date → status
}

interface Offering {
  id: string
  subject: Subject
  groupName: string
  rows: Row[]
}

const LOW: Risk = { level: 'LOW', score: 0, reasons: [], method: 'RULES' }

const NAMES = [
  'Айгерим Талгатовна Касымова',
  'Алия Нурпеисова',
  'Данияр Сейткалиев',
  'Мадина Байжанова',
  'Ерлан Жумабаев',
  'Томирис Ахметова',
  'Арман Кенжебаев',
  'Сабина Омарова',
]

function rows(
  prefix: string,
  grades: [number?, number?, number?][],
  risks: Record<number, Risk> = {},
): Row[] {
  return grades.map(([rk1, rk2, exam], i) => ({
    studentId: `${prefix}-s${i + 1}`,
    fullName: NAMES[i] ?? `Студент ${i + 1}`,
    rk1,
    rk2,
    exam,
    risk: risks[i] ?? LOW,
    attendance: {},
  }))
}

const MEDIUM: Risk = {
  level: 'MEDIUM',
  score: 3,
  reasons: ['ATTENDANCE_WARNING', 'DEBT:Discrete Mathematics'],
  method: 'RULES',
}
const HIGH: Risk = {
  level: 'HIGH',
  score: 5,
  reasons: ['LOW_ATTENDANCE', 'LOW_GPA'],
  method: 'RULES',
}

function seed(): Offering[] {
  return [
    {
      id: 'off-os',
      subject: { code: 'CS301', name: 'Operating Systems', credits: 4 },
      groupName: 'IS-23-1',
      rows: rows(
        'os',
        [
          [78, 82, 90],
          [95, 91, 97],
          [60, 55, 58],
          [84, 80],
          [70],
          [88, 92, 85],
          [45, 50, 40],
          [76, 79, 81],
        ],
        { 0: MEDIUM, 6: HIGH },
      ),
    },
    {
      id: 'off-net',
      subject: { code: 'CS302', name: 'Computer Networks', credits: 3 },
      groupName: 'IS-23-1',
      rows: rows('net', [[84, 88], [91, 94], [66, 70], [72], [80, 83], [58], [90, 90], [77, 74]], {
        0: MEDIUM,
      }),
    },
    {
      id: 'off-db',
      subject: { code: 'CS201', name: 'Databases', credits: 3 },
      groupName: 'IS-23-2',
      rows: rows(
        'db',
        [
          [88, 90, 95],
          [72, 68, 75],
          [55, 60, 52],
          [93, 96, 98],
          [81, 79, 84],
          [67, 70, 66],
        ],
        { 2: MEDIUM },
      ),
    },
  ]
}

let db = seed()

export function resetTeacher(): void {
  db = seed()
}

const today = () => new Date().toISOString().slice(0, 10)

function studentOf(r: Row): OfferingStudent {
  const total = totalOf(r.rk1, r.rk2, r.exam)
  const marks = Object.values(r.attendance).filter((s) => s !== 'EXCUSED')
  const present = marks.filter((s) => s === 'PRESENT' || s === 'LATE').length
  return {
    studentId: r.studentId,
    fullName: r.fullName,
    rk1: r.rk1,
    rk2: r.rk2,
    exam: r.exam,
    total,
    letter: total === undefined ? undefined : letterOf(total),
    attendanceRate: marks.length ? Math.round((present / marks.length) * 10000) / 100 : undefined,
    risk: r.risk,
  }
}

export const teacherDb = {
  summaries(): OfferingSummary[] {
    return db.map((o) => {
      const totals = o.rows
        .map((r) => totalOf(r.rk1, r.rk2, r.exam))
        .filter((t): t is number => t !== undefined)
      return {
        id: o.id,
        subject: o.subject,
        groupName: o.groupName,
        studentCount: o.rows.length,
        avgTotal: totals.length
          ? Math.round((totals.reduce((a, b) => a + b, 0) / totals.length) * 100) / 100
          : undefined,
        atRiskCount: o.rows.filter((r) => r.risk.level !== 'LOW').length,
      }
    })
  },
  atRisk() {
    const seen = new Set<string>()
    return db
      .flatMap((o) => o.rows.map((r) => ({ o, r })))
      .filter(({ r }) => r.risk.level !== 'LOW')
      .filter(({ r }) => (seen.has(r.fullName) ? false : (seen.add(r.fullName), true)))
      .sort((a, b) => b.r.risk.score - a.r.risk.score)
      .map(({ o, r }) => ({
        studentId: r.studentId,
        fullName: r.fullName,
        groupName: o.groupName,
        risk: r.risk,
      }))
  },
  detail(id: string): OfferingDetail | undefined {
    const o = db.find((x) => x.id === id)
    const sem = semesters.find((s) => s.id === CURRENT_SEMESTER_ID)!
    return (
      o && {
        offering: {
          id: o.id,
          subject: o.subject,
          groupName: o.groupName,
          semesterId: sem.id,
          semesterName: sem.name,
          startDate: sem.startDate,
          endDate: sem.endDate,
        },
        students: o.rows.map(studentOf),
      }
    )
  },
  /** Applies changes like the server: unknown students → field errors; returns the refreshed offering. */
  saveGrades(
    id: string,
    items: GradeChange[],
  ): { fields?: Record<string, string>; detail?: OfferingDetail } {
    const o = db.find((x) => x.id === id)
    if (!o) return {}
    const fields: Record<string, string> = {}
    items.forEach((c, i) => {
      if (!o.rows.some((r) => r.studentId === c.studentId))
        fields[`items[${i}].studentId`] = 'invalid'
      if (c.score !== null && (c.score < 0 || c.score > 100))
        fields[`items[${i}].score`] = 'out_of_range'
      else if (c.score !== null && !Number.isInteger(c.score))
        fields[`items[${i}].score`] = 'invalid'
    })
    if (Object.keys(fields).length) return { fields }
    for (const c of items) {
      const r = o.rows.find((x) => x.studentId === c.studentId)!
      const key = c.kind === 'RK1' ? 'rk1' : c.kind === 'RK2' ? 'rk2' : 'exam'
      r[key] = c.score ?? undefined
    }
    return { detail: this.detail(id) }
  },
  attendance(id: string, date?: string): AttendanceDay | undefined {
    const o = db.find((x) => x.id === id)
    const sem = semesters.find((s) => s.id === CURRENT_SEMESTER_ID)!
    if (!o) return undefined
    const day = date ?? [today(), sem.startDate, sem.endDate].sort()[1]!
    return {
      date: day,
      startDate: sem.startDate,
      endDate: sem.endDate,
      items: o.rows.map((r) => ({
        studentId: r.studentId,
        fullName: r.fullName,
        status: r.attendance[day],
      })),
    }
  },
  saveAttendance(
    id: string,
    date: string,
    items: AttendanceMark[],
  ): { fields?: Record<string, string>; day?: AttendanceDay } {
    const o = db.find((x) => x.id === id)
    if (!o) return {}
    const sem = semesters.find((s) => s.id === CURRENT_SEMESTER_ID)!
    if (date > today() || date < sem.startDate || date > sem.endDate)
      return { fields: { date: 'out_of_range' } }
    for (const m of items) {
      const r = o.rows.find((x) => x.studentId === m.studentId)
      if (r) r.attendance[date] = m.status
    }
    return { day: this.attendance(id, date) }
  },
}
