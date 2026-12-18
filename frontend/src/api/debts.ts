import { useStudentSummary } from './student'

/**
 * Subjects with a debt (a completed offering below the failing threshold). The threshold lives in the
 * database settings, so the browser takes the debts from the risk reasons of the API (`DEBT:<subject>`)
 * instead of comparing totals with a number of its own.
 */
export function useDebtSubjects(): Set<string> {
  const { data } = useStudentSummary()
  const subjects = (data?.risk.reasons ?? [])
    .filter((r) => r.startsWith('DEBT:'))
    .map((r) => r.slice('DEBT:'.length))
  return new Set(subjects)
}
