import type { TFunction } from 'i18next'
import { ApiError } from '@/api/client'
import { errorText } from '@/lib/errors'

/**
 * Text of a failed delete. A 409 that names its blockers says which children stop it
 * ("students: 12, offerings: 3"); every other error falls back to the generic text.
 */
export function deleteErrorText(t: TFunction, error: unknown): string {
  if (error instanceof ApiError && error.status === 409) {
    const list = Object.entries(error.blockers)
      .filter(([, n]) => n > 0)
      .map(([kind, n]) => `${t(`dean:structure.blockers.${kind}`, { defaultValue: kind })}: ${n}`)
      .join(', ')
    if (list) return t('dean:structure.blocked', { list })
  }
  return errorText(t, error)
}
