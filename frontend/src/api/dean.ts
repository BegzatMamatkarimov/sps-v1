import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { API, request } from './client'
import type { RiskLevel } from './common'
import type { DeanAnalytics, DeanGroupInfo, StaffStudentRow } from './staff.types'

/** `semesterId` undefined means the current semester. */
export function useDeanAnalytics(semesterId?: string) {
  return useQuery({
    queryKey: ['dean', 'analytics', { semesterId: semesterId ?? 'current' }],
    queryFn: () =>
      request<DeanAnalytics>(
        'GET',
        `${API}/dean/analytics${semesterId ? `?semesterId=${semesterId}` : ''}`,
      ),
  })
}

export function useDeanGroups() {
  return useQuery({
    queryKey: ['dean', 'groups'],
    queryFn: async () =>
      (await request<{ items: DeanGroupInfo[] }>('GET', `${API}/dean/groups`)).items,
    staleTime: 5 * 60_000,
  })
}

export interface DeanStudentFilters {
  q?: string
  groupId?: string
  risk?: RiskLevel
  page: number
  limit: number
}

/** The students of the faculty, one page; the previous page stays on screen while the next one loads. */
export function useDeanStudents(filters: DeanStudentFilters) {
  const params = new URLSearchParams()
  if (filters.q) params.set('q', filters.q)
  if (filters.groupId) params.set('groupId', filters.groupId)
  if (filters.risk) params.set('risk', filters.risk)
  params.set('page', String(filters.page))
  params.set('limit', String(filters.limit))
  return useQuery({
    queryKey: ['dean', 'students', filters],
    queryFn: () =>
      request<{ items: StaffStudentRow[]; total: number }>('GET', `${API}/dean/students?${params}`),
    placeholderData: keepPreviousData,
  })
}
