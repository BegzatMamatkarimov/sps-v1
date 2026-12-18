/** The numeric settings the dean edits: key → field names in screen order. Labels are `dean:settings.fields.<key>.<field>`. */
export const NUMBER_SETTINGS = {
  score_weights: ['rk1', 'rk2', 'exam'],
  risk: ['gpa_low', 'att_low', 'att_warn', 'debt_below'],
  rating: ['bonus_max', 'points_cap'],
} as const

export type NumberSettingKey = keyof typeof NUMBER_SETTINGS
