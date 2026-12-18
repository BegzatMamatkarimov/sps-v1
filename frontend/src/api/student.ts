import { useQuery } from '@tanstack/react-query'
import { API, request } from './client'
import type {
  AttendanceResponse,
  GpaTrendResponse,
  GradesResponse,
  RatingMode,
  RatingResponse,
  RatingScope,
  Semester,
  StudentSummary,
} from './student.types'

function withParams(path: string, params: Record<string, string | undefined>): string {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) if (v) q.set(k, v)
  const s = q.toString()
  return s ? `${path}?${s}` : path
}

export function useSemesters() {
  return useQuery({
    queryKey: ['semesters', 'list'],
    queryFn: async () => (await request<{ items: Semester[] }>('GET', `${API}/semesters`)).items,
    staleTime: 5 * 60_000,
  })
}

export function useStudentSummary() {
  return useQuery({
    queryKey: ['student', 'summary'],
    queryFn: () => request<StudentSummary>('GET', `${API}/student/summary`),
  })
}

/** `semesterId` undefined means the current semester. */
export function useStudentGrades(semesterId?: string) {
  return useQuery({
    queryKey: ['student', 'grades', { semesterId: semesterId ?? 'current' }],
    queryFn: () =>
      request<GradesResponse>('GET', withParams(`${API}/student/grades`, { semesterId })),
  })
}

export function useGpaTrend() {
  return useQuery({
    queryKey: ['student', 'gpa-trend'],
    queryFn: () => request<GpaTrendResponse>('GET', `${API}/student/gpa-trend`),
  })
}

export function useStudentAttendance(semesterId?: string) {
  return useQuery({
    queryKey: ['student', 'attendance', { semesterId: semesterId ?? 'current' }],
    queryFn: () =>
      request<AttendanceResponse>('GET', withParams(`${API}/student/attendance`, { semesterId })),
  })
}

export function useStudentRating(mode: RatingMode, scope: RatingScope) {
  return useQuery({
    queryKey: ['student', 'rating', { mode, scope }],
    queryFn: () =>
      request<RatingResponse>('GET', withParams(`${API}/student/rating`, { mode, scope })),
  })
}
