import type { AdminUser } from '@/api/admin.types'
import { demoUsers } from './data'
import { GROUPS } from './staff'

/** In-memory accounts of the dean's user list (tests and the VITE_MOCK browser mode). */
function seed(): AdminUser[] {
  const group = GROUPS[0]!
  const people: AdminUser[] = [
    { ...demoUsers.DEAN, isActive: true },
    { ...demoUsers.ADVISOR, isActive: true },
    { ...demoUsers.TEACHER, isActive: true },
    { ...demoUsers.STUDENT, isActive: true },
    {
      id: 'u-student-2',
      email: 'aibek@demo.kz',
      fullName: 'Айбек Серикович Омаров',
      role: 'STUDENT',
      isActive: true,
      group: { id: group.id, name: group.name },
      studentNumber: '2023-102',
    },
    {
      id: 'u-teacher-2',
      email: 'old.teacher@demo.kz',
      fullName: 'Рустем Болатович Касенов',
      role: 'TEACHER',
      isActive: false,
    },
  ]
  return people
}

let db = seed()
let counter = 1

export const adminUsersDb = {
  all: () => db,
  find: (id: string) => db.find((u) => u.id === id),
  emailTaken: (email: string, exceptId?: string) =>
    db.some((u) => u.email === email.trim().toLowerCase() && u.id !== exceptId),
  add(user: Omit<AdminUser, 'id' | 'isActive'>): AdminUser {
    const created: AdminUser = {
      ...user,
      email: user.email.trim().toLowerCase(),
      id: `u-new-${counter++}`,
      isActive: true,
    }
    db = [...db, created]
    return created
  },
  update(id: string, changes: Partial<AdminUser>): AdminUser | undefined {
    const cur = db.find((u) => u.id === id)
    if (!cur) return undefined
    const next = { ...cur, ...changes }
    db = db.map((u) => (u.id === id ? next : u))
    return next
  },
}

export function resetAdminUsers(): void {
  db = seed()
  counter = 1
}
