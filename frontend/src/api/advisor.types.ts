import type { Achievement } from './achievements.types'
import type { AchievementLevel, AchievementStatus, AchievementType } from './common'

// Mirrors docs/api.md#achievements (advisor reviews).
/** achievement_points: {type: {level: points}} */
export type PointsTable = Record<AchievementType, Record<AchievementLevel, number>>

export interface ReviewInbox {
  items: Achievement[]
  total: number
  points: PointsTable
}

export interface ReviewInput {
  decision: 'APPROVE' | 'REJECT'
  level?: AchievementLevel
  comment?: string
}

export type ReviewStatus = AchievementStatus
