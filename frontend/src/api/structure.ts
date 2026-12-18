import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { API, request } from './client'
import type { Semester } from './student.types'
import type {
  GroupInput,
  OfferingInput,
  SemesterInput,
  StructOffering,
  Subject,
  SubjectInput,
} from './structure.types'

// The structure changes what every dean screen shows (groups, analytics, rosters), so a change refetches
// the dean area; semesters also drive the pickers of every role.
const refresh = (qc: QueryClient) =>
  Promise.all([
    qc.invalidateQueries({ queryKey: ['dean'] }),
    qc.invalidateQueries({ queryKey: ['admin', 'users'] }), // group names are shown in the users list
  ])
const refreshAll = (qc: QueryClient) => qc.invalidateQueries()

function crud<In, Out>(resource: string, after: (qc: QueryClient) => unknown) {
  return {
    useCreate: () => {
      const qc = useQueryClient()
      return useMutation({
        mutationFn: (input: In) => request<Out>('POST', `${API}/dean/${resource}`, input),
        onSuccess: () => after(qc),
      })
    },
    useUpdate: (id: string) => {
      const qc = useQueryClient()
      return useMutation({
        mutationFn: (input: In) => request<Out>('PATCH', `${API}/dean/${resource}/${id}`, input),
        onSuccess: () => after(qc),
      })
    },
    useDelete: () => {
      const qc = useQueryClient()
      return useMutation({
        mutationFn: (id: string) => request<void>('DELETE', `${API}/dean/${resource}/${id}`),
        onSuccess: () => after(qc),
      })
    },
  }
}

export const groupsApi = crud<GroupInput, unknown>('groups', refresh)
export const subjectsApi = crud<SubjectInput, Subject>('subjects', refresh)
export const semestersApi = crud<SemesterInput, Semester>('semesters', refreshAll)
export const offeringsApi = crud<OfferingInput, StructOffering>('offerings', refresh)

export function useDeanSubjects() {
  return useQuery({
    queryKey: ['dean', 'subjects'],
    queryFn: async () => (await request<{ items: Subject[] }>('GET', `${API}/dean/subjects`)).items,
  })
}

export function useDeanOfferings(
  filters: { semesterId?: string; groupId?: string },
  options: { enabled?: boolean } = {},
) {
  const q = new URLSearchParams()
  if (filters.semesterId) q.set('semesterId', filters.semesterId)
  if (filters.groupId) q.set('groupId', filters.groupId)
  const qs = q.toString()
  return useQuery({
    queryKey: ['dean', 'offerings', filters],
    enabled: options.enabled ?? true,
    queryFn: async () =>
      (
        await request<{ items: StructOffering[] }>(
          'GET',
          `${API}/dean/offerings${qs ? `?${qs}` : ''}`,
        )
      ).items,
  })
}

/** Makes a semester current: the same PATCH with `isCurrent: true`; the server moves the flag in one transaction. */
export function useMakeSemesterCurrent() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (s: Semester) =>
      request<Semester>('PATCH', `${API}/dean/semesters/${s.id}`, {
        name: s.name,
        startDate: s.startDate,
        endDate: s.endDate,
        isCurrent: true,
      } satisfies SemesterInput),
    onSuccess: () => refreshAll(qc),
  })
}
