import { http, HttpResponse } from 'msw'
import { currentSession } from './auth'

const ALLOWED = ['application/pdf', 'image/png', 'image/jpeg']
const MAX = 5 * 1024 * 1024
let counter = 1

export function resetUploads(): void {
  counter = 1
}

export const uploadHandlers = [
  http.post('*/api/v1/uploads', async ({ request }) => {
    const user = currentSession()
    if (!user)
      return HttpResponse.json({ error: { code: 'unauthorized', message: 'x' } }, { status: 401 })
    if (user.role !== 'STUDENT')
      return HttpResponse.json({ error: { code: 'forbidden', message: 'x' } }, { status: 403 })
    const file = (await request.formData()).get('file')
    const fail = (code: string) =>
      HttpResponse.json(
        { error: { code: 'validation', message: code, fields: { file: code } } },
        { status: 422 },
      )
    // duck typing: the File of jsdom (tests) and of undici are different classes
    if (!file || typeof file === 'string') return fail('required')
    if (file.size > MAX) return fail('too_long')
    if (!ALLOWED.includes(file.type)) return fail('invalid')
    const id = `file-up-${counter++}`
    return HttpResponse.json({ id, name: file.name, url: `/api/v1/uploads/${id}` }, { status: 201 })
  }),
]
