/** A subject of the catalog with the number of offerings that use it. */
export interface Subject {
  id: string
  code: string
  name: string
  credits: number
  offerings: number
}

export interface GroupInput {
  name: string
  course: number
  advisorId?: string
}

export interface SubjectInput {
  code: string
  name: string
  credits: number
}

export interface SemesterInput {
  name: string
  startDate: string
  endDate: string
  isCurrent: boolean
}

/** An offering (subject × group × teacher × semester) of the structure page. */
export interface StructOffering {
  id: string
  subject: { id: string; code: string; name: string }
  group: { id: string; name: string }
  teacher: { id: string; name: string }
  semester: { id: string; name: string }
  grades: number
  attendance: number
}

export interface OfferingInput {
  subjectId: string
  groupId: string
  teacherId: string
  semesterId: string
}
