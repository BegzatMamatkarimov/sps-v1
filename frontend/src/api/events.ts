import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, request } from './client'
import type { EventFilters, EventInput, EventItem, RecommendedEvent } from './events.types'

function path(filters: EventFilters): string {
  const q = new URLSearchParams()
  if (filters.when) q.set('when', filters.when)
  if (filters.type) q.set('type', filters.type)
  if (filters.q) q.set('q', filters.q)
  const s = q.toString()
  return s ? `${API}/events?${s}` : `${API}/events`
}

export function useEvents(filters: EventFilters = {}) {
  return useQuery({
    queryKey: ['events', 'list', filters],
    queryFn: async () => (await request<{ items: EventItem[] }>('GET', path(filters))).items,
  })
}

export function useEvent(id: string | undefined) {
  return useQuery({
    queryKey: ['events', 'detail', id],
    queryFn: () => request<EventItem>('GET', `${API}/events/${id}`),
    enabled: !!id,
  })
}

export function useCreateEvent() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: EventInput) => request<EventItem>('POST', `${API}/events`, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['events'] }),
  })
}

export function useUpdateEvent(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: EventInput) => request<EventItem>('PATCH', `${API}/events/${id}`, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['events'] }),
  })
}

export function useDeleteEvent() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => request<void>('DELETE', `${API}/events/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['events'] }),
  })
}

export function useRecommendedEvents() {
  return useQuery({
    queryKey: ['events', 'recommended'],
    queryFn: async () =>
      (await request<{ items: RecommendedEvent[] }>('GET', `${API}/student/events/recommended`))
        .items,
  })
}
