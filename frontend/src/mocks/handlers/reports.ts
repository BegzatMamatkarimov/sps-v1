import { http, HttpResponse } from 'msw'
import { currentSession } from './auth'

const XLSX = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'

/** A stand-in file for the download links in mock mode (the real documents come from the API). */
function file(request: Request, name: string, roles: string[]) {
  const user = currentSession()
  if (!user)
    return HttpResponse.json({ error: { code: 'unauthorized', message: '' } }, { status: 401 })
  if (!roles.includes(user.role))
    return HttpResponse.json({ error: { code: 'forbidden', message: '' } }, { status: 403 })
  const xlsx = new URL(request.url).searchParams.get('format') === 'xlsx'
  return new HttpResponse(xlsx ? new Uint8Array([0x50, 0x4b]) : '%PDF-1.4\n%%EOF\n', {
    headers: {
      'Content-Type': xlsx ? XLSX : 'application/pdf',
      'Content-Disposition': `attachment; filename="${name}.${xlsx ? 'xlsx' : 'pdf'}"`,
    },
  })
}

export const reportHandlers = [
  http.get('*/api/v1/reports/transcript', ({ request }) =>
    file(request, 'transcript', ['STUDENT', 'ADVISOR', 'DEAN']),
  ),
  http.get('*/api/v1/reports/portfolio', ({ request }) =>
    file(request, 'portfolio', ['STUDENT', 'ADVISOR', 'DEAN']),
  ),
  http.get('*/api/v1/reports/group/:id', ({ request }) =>
    file(request, 'group', ['ADVISOR', 'DEAN']),
  ),
]
