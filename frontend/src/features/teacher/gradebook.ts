import type { GradeChange, GradeKind, OfferingStudent } from '@/api/teacher.types'

export const KINDS: GradeKind[] = ['RK1', 'RK2', 'EXAM']
export const MAX_SCORE = 100

export const cellKey = (studentId: string, kind: GradeKind) => `${studentId}|${kind}`

export function serverScore(s: OfferingStudent, kind: GradeKind): number | undefined {
  return kind === 'RK1' ? s.rk1 : kind === 'RK2' ? s.rk2 : s.exam
}

/** What an input shows for a stored score. */
export const scoreText = (v: number | undefined) => (v === undefined ? '' : String(v))

export type Parsed = { ok: true; value: number | null } | { ok: false }

/** An empty field means "no grade" (null deletes); anything but an integer 0–100 is invalid. */
export function parseScore(raw: string): Parsed {
  const text = raw.trim()
  if (text === '') return { ok: true, value: null }
  if (!/^\d{1,3}$/.test(text)) return { ok: false }
  const n = Number(text)
  return n <= MAX_SCORE ? { ok: true, value: n } : { ok: false }
}

export interface Pending {
  /** Changed cells that can be sent. */
  changes: GradeChange[]
  /** Cells whose text is not a valid score. */
  invalid: Set<string>
  /** Cells that differ from the server (valid or not): the number shown in "n unsaved changes". */
  dirty: Set<string>
}

/** Compares the typed texts with the stored scores. Only cells that really change a score are sent. */
export function pendingOf(students: OfferingStudent[], edits: Record<string, string>): Pending {
  const out: Pending = { changes: [], invalid: new Set(), dirty: new Set() }
  for (const s of students) {
    for (const kind of KINDS) {
      const key = cellKey(s.studentId, kind)
      const raw = edits[key]
      if (raw === undefined) continue
      const before = serverScore(s, kind)
      const parsed = parseScore(raw)
      if (!parsed.ok) {
        out.invalid.add(key)
        out.dirty.add(key)
        continue
      }
      if ((parsed.value ?? undefined) === before) continue // typed back to the stored value
      out.dirty.add(key)
      out.changes.push({ studentId: s.studentId, kind, score: parsed.value })
    }
  }
  return out
}
