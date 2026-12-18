import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, request } from './client'
import type { Achievement, AchievementInput, AchievementList } from './achievements.types'

/** The student's own achievements, newest first. Filtering and counting happen in the page. */
export function useAchievements() {
  return useQuery({
    queryKey: ['achievements', 'list'],
    queryFn: async () => (await request<AchievementList>('GET', `${API}/achievements`)).items,
  })
}

export function useAchievement(id: string | undefined) {
  return useQuery({
    queryKey: ['achievements', 'detail', id],
    queryFn: () => request<Achievement>('GET', `${API}/achievements/${id}`),
    enabled: !!id,
  })
}

/** Anything that changes an achievement also changes the dashboard numbers and the reviews inbox. */
function useInvalidate() {
  const qc = useQueryClient()
  return () =>
    Promise.all([
      qc.invalidateQueries({ queryKey: ['achievements'] }),
      qc.invalidateQueries({ queryKey: ['student'] }),
      qc.invalidateQueries({ queryKey: ['advisor'] }),
    ])
}

export function useCreateAchievement() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (input: AchievementInput) =>
      request<Achievement>('POST', `${API}/achievements`, input),
    onSuccess: invalidate,
  })
}

export function useUpdateAchievement(id: string) {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (input: AchievementInput) =>
      request<Achievement>('PATCH', `${API}/achievements/${id}`, input),
    onSuccess: invalidate,
  })
}

export function useDeleteAchievement() {
  const invalidate = useInvalidate()
  return useMutation({
    mutationFn: (id: string) => request<void>('DELETE', `${API}/achievements/${id}`),
    onSuccess: invalidate,
  })
}
