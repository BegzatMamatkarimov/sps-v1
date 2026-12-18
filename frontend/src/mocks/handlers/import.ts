import { http, HttpResponse } from 'msw'
import type { ImportKind, ImportResult } from '@/api/import.types'
import { currentSession } from './auth'

const error = (code: string, status: number, fields?: Record<string, string>) =>
  HttpResponse.json({ error: { code, message: code, fields } }, { status })

const KINDS: ImportKind[] = ['students', 'grades', 'attendance']

/**
 * The mock decides by the file name or content: containing "bad" produces two row errors,
 * anything else is a clean file (students: 2 new accounts with passwords).
 */
export function importFixture(kind: ImportKind, marker: string, dryRun: boolean): ImportResult {
  if (marker.toLowerCase().includes('bad')) {
    return {
      dryRun,
      rows: 5,
      created: 0,
      updated: 0,
      unchanged: 0,
      errors: [
        { row: 3, column: kind === 'students' ? 'email' : 'score', code: 'invalid' },
        { row: 5, column: kind === 'students' ? 'group' : 'subject_code', code: 'unknown' },
      ],
    }
  }
  const result: ImportResult = {
    dryRun,
    rows: 4,
    created: kind === 'students' ? 2 : 3,
    updated: 1,
    unchanged: 1,
    errors: [],
  }
  if (kind === 'students' && !dryRun) {
    result.credentials = [
      { email: 'new.one@demo.kz', fullName: 'New One', password: 'Xk7-demo-0001' },
      { email: 'new.two@demo.kz', fullName: 'New Two', password: 'Xk7-demo-0002' },
    ]
  }
  return result
}

function guard() {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (user.role !== 'DEAN') return error('forbidden', 403)
  return null
}

export const importHandlers = [
  ...KINDS.map((kind) =>
    http.get(
      `*/api/v1/dean/import/${kind}/template`,
      () =>
        guard() ??
        new HttpResponse(new Uint8Array([0x50, 0x4b]), {
          headers: {
            'Content-Type': 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
          },
        }),
    ),
  ),
  ...KINDS.map((kind) =>
    http.post(`*/api/v1/dean/import/${kind}`, async ({ request }) => {
      const denied = guard()
      if (denied) return denied
      // Not `instanceof File`: the form parser and the DOM may come from different File classes.
      const file = (await request.formData()).get('file')
      if (!file || typeof file === 'string') return error('validation', 422, { file: 'required' })
      const dryRun = new URL(request.url).searchParams.get('dryRun') === 'true'
      // The marker is a demo convenience: a real binary workbook only matches by its file name.
      // jsdom (tests) loses the file name on the way, so the content is checked as well
      const marker = `${file.name} ${await file.text()}`
      const result = importFixture(kind, marker, dryRun)
      return HttpResponse.json(result, { status: result.errors.length && !dryRun ? 422 : 200 })
    }),
  ),
]
