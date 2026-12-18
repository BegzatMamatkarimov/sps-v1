import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, ApiError, request } from './client'
import type { Locale, User } from './common'

export const ME_KEY = ['auth', 'me'] as const

interface UserResponse {
  user: User
}

/** Current user, or null when nobody is signed in (401 is an answer here, not an error). */
export function useMe() {
  return useQuery({
    queryKey: ME_KEY,
    queryFn: async (): Promise<User | null> => {
      try {
        const res = await request<UserResponse>('GET', `${API}/me`, undefined, {
          skipUnauthorizedHandler: true,
        })
        return res.user
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) return null
        throw e
      }
    },
    staleTime: Infinity,
  })
}

export interface LoginInput {
  email: string
  password: string
}

export function useLogin() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: LoginInput) =>
      request<UserResponse>('POST', `${API}/auth/login`, input, { skipUnauthorizedHandler: true }),
    onSuccess: (res) => qc.setQueryData(ME_KEY, res.user),
  })
}

export function useLogout() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => request<void>('POST', `${API}/auth/logout`),
    onSettled: () => {
      qc.clear()
      qc.setQueryData(ME_KEY, null)
    },
  })
}

export function useUpdateLocale() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (locale: Locale) => request<UserResponse>('PATCH', `${API}/me`, { locale }),
    onSuccess: (res) => qc.setQueryData(ME_KEY, res.user),
  })
}

export interface ChangePasswordInput {
  currentPassword: string
  newPassword: string
}

export function useChangePassword() {
  return useMutation({
    mutationFn: (input: ChangePasswordInput) => request<void>('POST', `${API}/me/password`, input),
  })
}
