import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it } from 'vitest'
import { demoUsers } from '@/mocks/data'
import { setSession } from '@/mocks/handlers/auth'
import { useScheduleMutations } from './schedule'

describe('schedule mutations', () => {
  it('refresh every cached schedule: the editor and the personal weeks', async () => {
    setSession(demoUsers.DEAN)
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    qc.setQueryData(['schedule', 'me', 'current'], { weekStart: '2026-11-16', items: [] })
    qc.setQueryData(['schedule', 'dean', { groupId: 'g' }], [])
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={qc}>{children}</QueryClientProvider>
    )
    const { result } = renderHook(() => useScheduleMutations(), { wrapper })
    await act(async () => {
      await result.current.create.mutateAsync({
        offeringId: 'off-alg',
        weekday: 5,
        startsAt: '14:00',
        endsAt: '15:00',
      })
    })
    await waitFor(() => {
      expect(qc.getQueryState(['schedule', 'me', 'current'])?.isInvalidated).toBe(true)
      expect(qc.getQueryState(['schedule', 'dean', { groupId: 'g' }])?.isInvalidated).toBe(true)
    })
  })
})
