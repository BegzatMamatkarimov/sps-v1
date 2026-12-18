import type { AchievementLevel, AchievementType } from './common'
import type { RiskMethod } from './student.types'

export interface ScaleRow {
  min: number
  max: number
  letter: string
  points: number
}

export interface PointsCell {
  type: AchievementType
  level: AchievementLevel
  points: number
}

/** Most settings are objects of numbers; `risk_method` is the string `RULES` or `ML`. */
export type SettingValue = Record<string, number> | string

/** The numbers of an object setting; empty when the key is missing or holds a string. */
export function numbersOf(
  settings: Record<string, SettingValue>,
  key: string,
): Record<string, number> {
  const v = settings[key]
  return typeof v === 'object' ? v : {}
}

/** The risk method; `RULES` when the key is missing or unknown. */
export function riskMethodOf(settings: Record<string, SettingValue>): RiskMethod {
  return settings.risk_method === 'ML' ? 'ML' : 'RULES'
}

/** GET /dean/settings: every setting by key, plus the grade scale and the points table. */
export interface DeanSettings {
  settings: Record<string, SettingValue>
  gradeScale: ScaleRow[]
  achievementPoints: PointsCell[]
}
