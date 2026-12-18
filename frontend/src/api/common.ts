export type Role = 'STUDENT' | 'TEACHER' | 'ADVISOR' | 'DEAN'
export type Locale = 'ru' | 'kk' | 'en'

export const ROLES: readonly Role[] = ['STUDENT', 'TEACHER', 'ADVISOR', 'DEAN']

/** Home route of every role (docs/screens.md#shell). */
export const ROLE_HOME: Record<Role, string> = {
  STUDENT: '/student',
  TEACHER: '/teacher',
  ADVISOR: '/advisor',
  DEAN: '/dean',
}

export interface User {
  id: string
  email: string
  fullName: string
  role: Role
  locale: Locale
  group?: { id: string; name: string }
  studentNumber?: string
}

export type RiskLevel = 'LOW' | 'MEDIUM' | 'HIGH'
export type AchievementStatus = 'PENDING' | 'APPROVED' | 'REJECTED'
export type AchievementLevel = 'PARTICIPANT' | 'FINALIST' | 'PRIZE' | 'WINNER'
export type AchievementType = 'HACKATHON' | 'OLYMPIAD' | 'CERTIFICATE' | 'PUBLICATION' | 'SPORT'
export type EventType = 'HACKATHON' | 'OLYMPIAD' | 'CONFERENCE' | 'OTHER'

export const ACHIEVEMENT_TYPES: readonly AchievementType[] = [
  'HACKATHON',
  'OLYMPIAD',
  'CERTIFICATE',
  'PUBLICATION',
  'SPORT',
]
export const ACHIEVEMENT_LEVELS: readonly AchievementLevel[] = [
  'PARTICIPANT',
  'FINALIST',
  'PRIZE',
  'WINNER',
]
export const EVENT_TYPES: readonly EventType[] = ['HACKATHON', 'OLYMPIAD', 'CONFERENCE', 'OTHER']
