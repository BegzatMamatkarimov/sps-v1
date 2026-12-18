import { ACHIEVEMENT_LEVELS, ACHIEVEMENT_TYPES } from '@/api/common'
import type { DeanSettings } from '@/api/settings.types'

/** The defaults of docs/data-model.md#defaults, editable through the mock handlers. */
function seed(): DeanSettings {
  const scale: [number, number, string, number][] = [
    [0, 24, 'F', 0],
    [25, 49, 'FX', 0.5],
    [50, 54, 'D', 1],
    [55, 59, 'D+', 1.33],
    [60, 64, 'C-', 1.67],
    [65, 69, 'C', 2],
    [70, 74, 'C+', 2.33],
    [75, 79, 'B-', 2.67],
    [80, 84, 'B', 3],
    [85, 89, 'B+', 3.33],
    [90, 94, 'A-', 3.67],
    [95, 100, 'A', 4],
  ]
  const points = { PARTICIPANT: 5, FINALIST: 10, PRIZE: 20, WINNER: 30 }
  return {
    settings: {
      score_weights: { rk1: 0.3, rk2: 0.3, exam: 0.4 },
      risk: { gpa_low: 2, att_low: 70, att_warn: 80, debt_below: 50 },
      rating: { bonus_max: 1, points_cap: 100 },
      risk_method: 'RULES',
      risk_ml: { medium: 0.35, high: 0.65 },
      recommend: { strong_min: 80, limit: 5 },
    },
    gradeScale: scale.map(([min, max, letter, p]) => ({ min, max, letter, points: p })),
    achievementPoints: ACHIEVEMENT_TYPES.flatMap((type) =>
      ACHIEVEMENT_LEVELS.map((level) => ({ type, level, points: points[level] })),
    ),
  }
}

let state = seed()

export const settingsDb = {
  get: () => state,
  set: (next: Partial<DeanSettings>) => {
    state = { ...state, ...next }
  },
}

export function resetSettings(): void {
  state = seed()
}
