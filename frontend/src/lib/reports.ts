import { API } from '@/api/client'

export type ReportFormat = 'pdf' | 'xlsx'

function query(params: Record<string, string | undefined>): string {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) if (v) q.set(k, v)
  const s = q.toString()
  return s ? `?${s}` : ''
}

/** Download links of docs/api.md#reports. A student omits `studentId` (the server uses the caller). */
export const transcriptUrl = (format: ReportFormat, studentId?: string) =>
  `${API}/reports/transcript${query({ format, studentId })}`

export const portfolioUrl = (studentId?: string) =>
  `${API}/reports/portfolio${query({ format: 'pdf', studentId })}`

export const groupReportUrl = (groupId: string, format: ReportFormat, semesterId?: string) =>
  `${API}/reports/group/${groupId}${query({ format, semesterId })}`
