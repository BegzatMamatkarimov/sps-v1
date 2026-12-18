import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API, request } from './client'
import type { DeanSettings, PointsCell, ScaleRow, SettingValue } from './settings.types'

const KEY = ['dean', 'settings'] as const

export function useDeanSettings() {
  return useQuery({
    queryKey: KEY,
    queryFn: () => request<DeanSettings>('GET', `${API}/dean/settings`),
  })
}

/** Every number on every screen comes from these values, so a saved change refetches everything. */
function useSave<In, Out>(send: (input: In) => Promise<Out>) {
  const qc = useQueryClient()
  return useMutation({ mutationFn: send, onSuccess: () => qc.invalidateQueries() })
}

export function usePutSetting(key: string) {
  return useSave((value: SettingValue) =>
    request<{ key: string; value: SettingValue }>('PUT', `${API}/dean/settings/${key}`, {
      value,
    }),
  )
}

export function usePutGradeScale() {
  return useSave((items: ScaleRow[]) =>
    request<{ items: ScaleRow[] }>('PUT', `${API}/dean/grade-scale`, { items }),
  )
}

export function usePutPoints() {
  return useSave((items: PointsCell[]) =>
    request<{ items: PointsCell[] }>('PUT', `${API}/dean/achievement-points`, { items }),
  )
}
