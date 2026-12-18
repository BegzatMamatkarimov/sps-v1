import type { TFunction } from 'i18next'
import { ApiError } from '@/api/client'

const KNOWN_CODES = [
  'validation',
  'unauthorized',
  'forbidden',
  'not_found',
  'conflict',
  'rate_limited',
  'internal',
] as const

/** Text for an error by its API code (the server `message` is for logs, never shown). */
export function errorText(t: TFunction, error: unknown): string {
  if (error instanceof ApiError) {
    const code = (KNOWN_CODES as readonly string[]).includes(error.code) ? error.code : 'internal'
    return t(`errors:codes.${code}`)
  }
  if (error instanceof TypeError) return t('errors:codes.network') // fetch failed
  return t('errors:codes.internal')
}

/**
 * Puts the field codes of a 422 on the fields the form renders. Returns false when none of them
 * could be shown (the server rejected a field without an input, e.g. a stale file id), so the
 * caller falls back to a toast instead of leaving the user with no feedback.
 */
export function applyFieldErrors(
  error: unknown,
  isRendered: (path: string) => boolean,
  setError: (path: string, code: string) => void,
): boolean {
  if (!(error instanceof ApiError) || error.status !== 422) return false
  let shown = false
  for (const [path, code] of Object.entries(error.fields)) {
    if (!isRendered(path)) continue
    setError(path, code)
    shown = true
  }
  return shown
}

// API codes plus two that only client-side validation produces
const FIELD_CODES = [
  'required',
  'invalid',
  'too_long',
  'out_of_range',
  'too_short',
  'mismatch',
] as const

/** Text for a field error code from a 422 response. */
export function fieldErrorText(t: TFunction, code: string): string {
  return t(`errors:fields.${(FIELD_CODES as readonly string[]).includes(code) ? code : 'invalid'}`)
}
