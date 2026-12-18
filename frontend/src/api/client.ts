export type FieldErrors = Record<string, string>

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly fields: FieldErrors
  /** What blocks a delete (409): counts by kind, e.g. `{ students: 12 }`. */
  readonly blockers: Record<string, number>

  constructor(
    status: number,
    code: string,
    message: string,
    fields: FieldErrors = {},
    blockers: Record<string, number> = {},
  ) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.fields = fields
    this.blockers = blockers
  }
}

interface ErrorBody {
  error?: {
    code?: string
    message?: string
    fields?: FieldErrors
    blockers?: Record<string, number>
  }
}

export const API = '/api/v1'

let onUnauthorized: (() => void) | null = null

/** Registers what happens when any request answers 401 (the app sends the user to /login). */
export function setUnauthorizedHandler(fn: (() => void) | null): void {
  onUnauthorized = fn
}

/** For code that talks to the API without `request` (streams): the same reaction to a 401. */
export function notifyUnauthorized(): void {
  onUnauthorized?.()
}

export interface RequestOptions {
  /** Do not trigger the global 401 handler (login attempts and the session probe handle 401 themselves). */
  skipUnauthorizedHandler?: boolean
}

/** All HTTP goes through here: sends cookies, parses the error format of docs/api.md#conventions. */
export async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  options: RequestOptions = {},
): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'include',
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })

  if (!res.ok) {
    if (res.status === 401 && !options.skipUnauthorizedHandler) onUnauthorized?.()
    let parsed: ErrorBody | null = null
    try {
      parsed = (await res.json()) as ErrorBody | null
    } catch {
      // non-JSON error body: fall through to the generic error
    }
    const e = parsed?.error
    throw new ApiError(
      res.status,
      e?.code ?? 'internal',
      e?.message ?? res.statusText,
      e?.fields,
      e?.blockers,
    )
  }

  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}
