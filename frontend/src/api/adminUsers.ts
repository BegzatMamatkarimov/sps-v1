import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query'
import type { AdminUser, AdminUserCreate, AdminUserFilters, AdminUserUpdate } from './admin.types'
import { API, request } from './client'

export function useAdminUsers(filters: AdminUserFilters) {
  const params = new URLSearchParams()
  if (filters.role) params.set('role', filters.role)
  if (filters.q) params.set('q', filters.q)
  if (filters.isActive !== undefined) params.set('isActive', String(filters.isActive))
  params.set('page', String(filters.page))
  params.set('limit', String(filters.limit))
  return useQuery({
    queryKey: ['admin', 'users', filters],
    queryFn: () =>
      request<{ items: AdminUser[]; total: number }>('GET', `${API}/dean/users?${params}`),
    placeholderData: keepPreviousData,
  })
}

/** The password comes back once, in the answer of the call that set it. */
export interface WithPassword<T> {
  user: T
  password: string
}

const refreshAdmin = (qc: QueryClient) =>
  Promise.all([
    qc.invalidateQueries({ queryKey: ['admin', 'users'] }),
    qc.invalidateQueries({ queryKey: ['dean'] }),
  ])

export function useCreateAdminUser() {
  const qc = useQueryClient()
  return useMutation({
    gcTime: 0, // the one-time password must not linger in the mutation cache
    mutationFn: (input: AdminUserCreate) =>
      request<WithPassword<AdminUser>>('POST', `${API}/dean/users`, input),
    onSuccess: () => refreshAdmin(qc),
  })
}

export function useUpdateAdminUser(id: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: AdminUserUpdate) =>
      request<AdminUser>('PATCH', `${API}/dean/users/${id}`, input),
    onSuccess: () => refreshAdmin(qc),
  })
}

export function useResetPassword() {
  return useMutation({
    gcTime: 0,
    mutationFn: (id: string) =>
      request<{ password: string }>('POST', `${API}/dean/users/${id}/password`),
  })
}
