import type { ScaleRow } from '@/api/settings.types'

/** A row of the scale editor; the inputs hold text. */
export interface ScaleDraft {
  min: string
  max: string
  letter: string
  points: string
}

/** Parses a number typed by a person: `0,3` and `0.3` are both accepted; empty or garbage is null. */
export function parseNumber(text: string): number | null {
  const s = text.trim().replace(',', '.')
  if (s === '') return null
  const n = Number(s)
  return Number.isFinite(n) ? n : null
}

export const toDraft = (r: ScaleRow): ScaleDraft => ({
  min: String(r.min),
  max: String(r.max),
  letter: r.letter,
  points: String(r.points),
})

export type ScaleProblem =
  | { kind: 'invalid'; row: number } // a number is missing or not a whole 0..100
  | { kind: 'inverted'; row: number } // max below min
  | { kind: 'gap'; from: number } // `from` is not covered
  | { kind: 'overlap'; at: number }
  | { kind: 'start' } // does not start at 0
  | { kind: 'end' } // does not end at 100
  | { kind: 'letter'; row: number }
  | { kind: 'points'; row: number }

/**
 * Checks that the rows cover 0..100 exactly once, the same rule the server applies
 * (domain.NewScale). Returns the first problem, or null.
 */
export function checkScale(rows: ScaleDraft[]): ScaleProblem | null {
  if (rows.length === 0) return { kind: 'start' }
  const parsed = rows.map((r, row) => ({
    row,
    min: parseNumber(r.min),
    max: parseNumber(r.max),
    letter: r.letter.trim(),
    points: parseNumber(r.points),
  }))
  for (const r of parsed) {
    if (r.min === null || r.max === null || !Number.isInteger(r.min) || !Number.isInteger(r.max))
      return { kind: 'invalid', row: r.row }
    if (r.min < 0 || r.max > 100) return { kind: 'invalid', row: r.row }
    if (r.letter === '') return { kind: 'letter', row: r.row }
    if (r.points === null || r.points < 0) return { kind: 'points', row: r.row }
  }
  const sorted = [...parsed].sort((a, b) => a.min! - b.min!)
  let next = 0
  for (const r of sorted) {
    if (r.max! < r.min!) return { kind: 'inverted', row: r.row }
    if (r.min! > next) return { kind: 'gap', from: next }
    if (r.min! < next) return { kind: 'overlap', at: r.min! }
    next = r.max! + 1
  }
  return next === 101 ? null : { kind: 'end' }
}

/** The request body; call only when `checkScale` found no problem. */
export function toScaleRows(rows: ScaleDraft[]): ScaleRow[] {
  return rows
    .map((r) => ({
      min: parseNumber(r.min)!,
      max: parseNumber(r.max)!,
      letter: r.letter.trim(),
      points: parseNumber(r.points)!,
    }))
    .sort((a, b) => a.min - b.min)
}
