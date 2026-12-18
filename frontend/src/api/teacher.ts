import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, request } from './client'
import type {
  AtRiskStudent,
  AttendanceDay,
  AttendanceMark,
  GradeChange,
  OfferingDetail,
  OfferingSummary,
} from './teacher.types'

/** `semesterId` undefined means the current semester. */
export function useTeacherOfferings(semesterId?: string) {
  return useQuery({
    queryKey: ['teacher', 'offerings', { semesterId: semesterId ?? 'current' }],
    queryFn: async () =>
      (
        await request<{ items: OfferingSummary[] }>(
          'GET',
          `${API}/teacher/offerings${semesterId ? `?semesterId=${semesterId}` : ''}`,
        )
      ).items,
  })
}

export function useTeacherAtRisk() {
  return useQuery({
    queryKey: ['teacher', 'at-risk'],
    queryFn: async () =>
      (await request<{ items: AtRiskStudent[] }>('GET', `${API}/teacher/at-risk`)).items,
  })
}

export function useOffering(id: string | undefined) {
  return useQuery({
    queryKey: ['teacher', 'offering', id],
    queryFn: () => request<OfferingDetail>('GET', `${API}/teacher/offerings/${id}`),
    enabled: !!id,
  })
}

/** Anything a teacher changes moves the offering, the dashboard cards and the risk table. */
function useRefresh() {
  const qc = useQueryClient()
  return () => qc.invalidateQueries({ queryKey: ['teacher'] })
}

/** Saves changed cells; the answer is the refreshed offering (totals and letters computed by the server). */
export function useSaveGrades(offeringId: string) {
  const qc = useQueryClient()
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (items: GradeChange[]) =>
      request<OfferingDetail>('PUT', `${API}/teacher/offerings/${offeringId}/grades`, { items }),
    onSuccess: (detail) => {
      qc.setQueryData(['teacher', 'offering', offeringId], detail)
      return refresh()
    },
  })
}

/** `date` undefined lets the server choose today (clamped into the semester). */
export function useOfferingAttendance(offeringId: string | undefined, date?: string) {
  return useQuery({
    queryKey: ['teacher', 'attendance', offeringId, { date: date ?? 'today' }],
    queryFn: () =>
      request<AttendanceDay>(
        'GET',
        `${API}/teacher/offerings/${offeringId}/attendance${date ? `?date=${date}` : ''}`,
      ),
    enabled: !!offeringId,
  })
}

export function useSaveAttendance(offeringId: string) {
  const qc = useQueryClient()
  const refresh = useRefresh()
  return useMutation({
    mutationFn: (input: { date: string; items: AttendanceMark[] }) =>
      request<AttendanceDay>('PUT', `${API}/teacher/offerings/${offeringId}/attendance`, input),
    onSuccess: (day, input) => {
      // the answer is the saved day: show it at once instead of the old statuses until the refetch lands
      qc.setQueryData(['teacher', 'attendance', offeringId, { date: input.date }], day)
      return refresh()
    },
  })
}
