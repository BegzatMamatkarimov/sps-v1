import { useQuery } from '@tanstack/react-query'
import { API, request } from './client'
import type { RiskLevel } from './common'
import type { RatingMode, RatingRow } from './student.types'
import type { AdvisorOverview, StaffStudentRow, StudentProfile } from './staff.types'

export function useAdvisorOverview() {
  return useQuery({
    queryKey: ['staff', 'advisor-overview'],
    queryFn: () => request<AdvisorOverview>('GET', `${API}/advisor/overview`),
  })
}

export interface StudentFilters {
  q?: string
  risk?: RiskLevel
}

/** The advisor's group; the server filters by risk and search text, sorting happens in the table. */
export function useAdvisorStudents(filters: StudentFilters = {}) {
  const params = new URLSearchParams()
  if (filters.q) params.set('q', filters.q)
  if (filters.risk) params.set('risk', filters.risk)
  const qs = params.toString()
  return useQuery({
    queryKey: ['staff', 'advisor-students', filters],
    queryFn: async () =>
      (
        await request<{ items: StaffStudentRow[]; total: number }>(
          'GET',
          `${API}/advisor/students${qs ? `?${qs}` : ''}`,
        )
      ).items,
  })
}

/** The student page of an advisor (own group) or the dean. */
export function useStudentProfile(id: string | undefined) {
  return useQuery({
    queryKey: ['staff', 'student', id],
    queryFn: () => request<StudentProfile>('GET', `${API}/students/${id}`),
    enabled: !!id,
  })
}

/** The advisor's group ranked on the server in one of the two modes. */
export function useAdvisorRating(mode: RatingMode) {
  return useQuery({
    queryKey: ['staff', 'advisor-rating', { mode }],
    queryFn: async () =>
      (await request<{ items: RatingRow[] }>('GET', `${API}/advisor/rating?mode=${mode}`)).items,
  })
}
