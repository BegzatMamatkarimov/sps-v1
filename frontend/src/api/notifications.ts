import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, request } from './client'
import type { NoticePage } from './notifications.types'

/** The bell asks for the unread count this often. */
export const NOTICE_POLL_MS = 60_000

export function useNotices(params: { page: number; limit: number }) {
  return useQuery({
    queryKey: ['notifications', 'list', params],
    placeholderData: keepPreviousData, // paging does not flash the skeleton
    queryFn: () =>
      request<NoticePage>('GET', `${API}/notifications?page=${params.page}&limit=${params.limit}`),
  })
}

export function useUnreadCount() {
  return useQuery({
    queryKey: ['notifications', 'count'],
    refetchInterval: NOTICE_POLL_MS,
    queryFn: async () =>
      (await request<{ count: number }>('GET', `${API}/notifications/unread-count`)).count,
  })
}

export function useMarkRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => request<void>('POST', `${API}/notifications/${id}/read`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notifications'] }),
  })
}

export function useMarkAllRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => request<void>('POST', `${API}/notifications/read-all`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notifications'] }),
  })
}
