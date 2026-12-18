import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, request } from './client'
import type {
  ScheduleFilter,
  ScheduleSlot,
  ScheduleSlotInput,
  ScheduleWeek,
} from './schedule.types'

export function useDeanSchedule(filter: ScheduleFilter) {
  const q = new URLSearchParams()
  if (filter.groupId) q.set('groupId', filter.groupId)
  if (filter.teacherId) q.set('teacherId', filter.teacherId)
  const qs = q.toString()
  return useQuery({
    queryKey: ['schedule', 'dean', filter],
    enabled: Boolean(filter.groupId || filter.teacherId),
    queryFn: async () =>
      (await request<{ items: ScheduleSlot[] }>('GET', `${API}/dean/schedule${qs ? `?${qs}` : ''}`))
        .items,
  })
}

/** Create, update and delete of slots; every change refetches both the editor and the personal weeks. */
export function useScheduleMutations() {
  const qc = useQueryClient()
  const refresh = () => qc.invalidateQueries({ queryKey: ['schedule'] })
  return {
    create: useMutation({
      mutationFn: (input: ScheduleSlotInput) =>
        request<ScheduleSlot>('POST', `${API}/dean/schedule`, input),
      onSuccess: refresh,
    }),
    update: useMutation({
      mutationFn: ({ id, input }: { id: string; input: ScheduleSlotInput }) =>
        request<ScheduleSlot>('PATCH', `${API}/dean/schedule/${id}`, input),
      onSuccess: refresh,
    }),
    remove: useMutation({
      mutationFn: (id: string) => request<void>('DELETE', `${API}/dean/schedule/${id}`),
      onSuccess: refresh,
    }),
  }
}

/** The own week of a student or a teacher; `weekStart` (any day) defaults to the current week. */
export function useMySchedule(weekStart?: string) {
  return useQuery({
    queryKey: ['schedule', 'me', weekStart ?? 'current'],
    queryFn: () =>
      request<ScheduleWeek>(
        'GET',
        `${API}/schedule/me${weekStart ? `?weekStart=${weekStart}` : ''}`,
      ),
  })
}
