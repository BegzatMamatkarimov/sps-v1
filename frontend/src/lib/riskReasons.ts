import type { TFunction } from 'i18next'

const DEBT_PREFIX = 'DEBT:'

/** The subjects of the `DEBT:<subject>` reasons: the browser never compares totals with a threshold of its own. */
export function debtSubjects(reasons: string[]): Set<string> {
  return new Set(
    reasons.filter((r) => r.startsWith(DEBT_PREFIX)).map((r) => r.slice(DEBT_PREFIX.length)),
  )
}

/** Plain-words text of a risk reason code (`DEBT:<subject>` carries the subject name). */
export function reasonText(t: TFunction, code: string): string {
  if (code.startsWith('DEBT:'))
    return t('student:risk.reasons.DEBT', { subject: code.slice('DEBT:'.length) })
  const known = ['LOW_GPA', 'LOW_ATTENDANCE', 'ATTENDANCE_WARNING']
  return known.includes(code) ? t(`student:risk.reasons.${code}`) : code
}
