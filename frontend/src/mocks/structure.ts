import type { DeanGroupInfo } from '@/api/staff.types'
import type { Semester } from '@/api/student.types'
import type { StructOffering, Subject } from '@/api/structure.types'
import { adminUsersDb } from './admin'
import { CURRENT_SEMESTER_ID, demoUsers, semesters as seedSemesters } from './data'
import { GROUPS, staffStudents } from './staff'

/** In-memory study structure for the dean's structure page (tests and the VITE_MOCK browser mode). */
interface State {
  groups: DeanGroupInfo[]
  subjects: Subject[]
  semesters: Semester[]
  offerings: StructOffering[]
}

function seed(): State {
  const groups = GROUPS.map((g) => ({
    ...g,
    advisorId: g.id === 'g-is-23-1' ? demoUsers.ADVISOR.id : null,
    students: staffStudents().filter((s) => s.groupName === g.name).length,
  }))
  const subjects: Subject[] = [
    {
      id: 'sub-alg',
      code: 'ALG',
      name: 'Algorithms and Data Structures',
      credits: 5,
      offerings: 1,
    },
    { id: 'sub-db', code: 'DB', name: 'Databases', credits: 4, offerings: 1 },
    { id: 'sub-empty', code: 'ETH', name: 'IT Ethics', credits: 2, offerings: 0 },
  ]
  const offerings: StructOffering[] = [
    {
      id: 'off-alg',
      subject: { id: 'sub-alg', code: 'ALG', name: 'Algorithms and Data Structures' },
      group: { id: 'g-is-23-1', name: 'IS-23-1' },
      teacher: { id: demoUsers.TEACHER.id, name: demoUsers.TEACHER.fullName },
      semester: { id: CURRENT_SEMESTER_ID, name: '2026 Autumn' },
      grades: 12,
      attendance: 40,
    },
    {
      id: 'off-db',
      subject: { id: 'sub-db', code: 'DB', name: 'Databases' },
      group: { id: 'g-is-23-2', name: 'IS-23-2' },
      teacher: { id: demoUsers.TEACHER.id, name: demoUsers.TEACHER.fullName },
      semester: { id: CURRENT_SEMESTER_ID, name: '2026 Autumn' },
      grades: 0,
      attendance: 0,
    },
  ]
  return { groups, subjects, semesters: seedSemesters.map((s) => ({ ...s })), offerings }
}

let state = seed()
let counter = 1

export const structureDb = {
  get: () => state,
  nextId: (prefix: string) => `${prefix}-new-${counter++}`,
  advisorName: (id?: string | null) => (id && adminUsersDb.find(id)?.fullName) || '',
  set(next: Partial<State>) {
    state = { ...state, ...next }
  },
}

export function resetStructure(): void {
  state = seed()
  counter = 1
}
