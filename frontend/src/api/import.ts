import { useMutation } from '@tanstack/react-query'
import { API, ApiError, notifyUnauthorized } from './client'
import type { ImportKind, ImportResult } from './import.types'

export const importTemplateUrl = (kind: ImportKind) => `${API}/dean/import/${kind}/template`

interface Body extends Partial<ImportResult> {
  error?: { code?: string; message?: string; fields?: Record<string, string> }
}

/**
 * Sends the file as multipart. A commit with row errors answers 422 with the normal result body:
 * that is a result to show, not a failure, so it is returned instead of thrown.
 */
export async function runImport(
  kind: ImportKind,
  file: File,
  dryRun: boolean,
): Promise<ImportResult> {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch(`${API}/dean/import/${kind}?dryRun=${dryRun}`, {
    method: 'POST',
    credentials: 'include',
    body: form,
  })
  let body: Body = {}
  try {
    body = (await res.json()) as Body
  } catch {
    // not JSON: the generic error below
  }
  // A body without counts (e.g. an HTML fallback page) is not a result: it must never enable Commit.
  if (
    (res.ok || res.status === 422) &&
    typeof body.rows === 'number' &&
    Array.isArray(body.errors)
  ) {
    return body as ImportResult
  }
  if (res.status === 401) notifyUnauthorized()
  const e = body.error
  throw new ApiError(res.status, e?.code ?? 'internal', e?.message ?? res.statusText, e?.fields)
}

export function useImportRun(kind: ImportKind) {
  return useMutation({
    // The result may carry passwords: do not keep it in the cache.
    gcTime: 0,
    mutationFn: ({ file, dryRun }: { file: File; dryRun: boolean }) =>
      runImport(kind, file, dryRun),
  })
}
