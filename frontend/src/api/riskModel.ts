import { useQuery } from '@tanstack/react-query'
import { API, request } from './client'
import type { RiskCompare, RiskModel } from './riskModel.types'

export function useRiskModel() {
  return useQuery({
    queryKey: ['dean', 'risk-model'],
    queryFn: () => request<RiskModel>('GET', `${API}/dean/risk-model`),
  })
}

export function useRiskCompare() {
  return useQuery({
    queryKey: ['dean', 'risk-compare'],
    queryFn: () => request<RiskCompare>('GET', `${API}/dean/risk-compare`),
  })
}
