import type { Role } from './common'

/** An account in the dean's user list (docs/api.md#dean). */
export interface AdminUser {
  id: string
  email: string
  fullName: string
  role: Role
  isActive: boolean
  group?: { id: string; name: string }
  studentNumber?: string
}

export interface AdminUserFilters {
  role?: Role
  q?: string
  isActive?: boolean
  page: number
  limit: number
}

/** POST /dean/users. A student needs groupId and studentNumber; the others must not send them. */
export interface AdminUserCreate {
  email: string
  fullName: string
  role: Role
  groupId?: string
  studentNumber?: string
}

/** PATCH /dean/users/{id}; the role cannot change. */
export interface AdminUserUpdate {
  email: string
  fullName: string
  isActive: boolean
  groupId?: string
  studentNumber?: string
}
