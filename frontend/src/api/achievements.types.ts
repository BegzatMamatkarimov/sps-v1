import type { AchievementLevel, AchievementStatus, AchievementType } from './common'

// Mirrors docs/api.md#shared-types and #achievements.
export interface FileRef {
  id: string
  name: string
  url: string
}

export interface HackathonDetails {
  teamName: string
  teamMembers: string[]
  projectName: string
  projectDescription?: string
  githubUrl?: string
  demoUrl?: string
}

export interface Achievement {
  id: string
  studentId: string
  studentName?: string
  type: AchievementType
  title: string
  date: string
  level: AchievementLevel
  description?: string
  file?: FileRef
  eventId?: string
  status: AchievementStatus
  points: number
  reviewComment?: string
  reviewedAt?: string
  reviewerName?: string
  hackathon?: HackathonDetails
  createdAt: string
}

/** Body of POST and PATCH /achievements. */
export interface AchievementInput {
  type: AchievementType
  title: string
  date: string
  level: AchievementLevel
  description?: string
  fileId?: string
  eventId?: string
  hackathon?: HackathonDetails
}

export interface AchievementList {
  items: Achievement[]
  total: number
}
