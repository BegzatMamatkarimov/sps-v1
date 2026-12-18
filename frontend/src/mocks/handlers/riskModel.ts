import { http, HttpResponse } from 'msw'
import { riskCompareFixture, riskModelFixture } from '../riskModel'
import { currentSession } from './auth'

function guard() {
  const user = currentSession()
  if (!user)
    return HttpResponse.json({ error: { code: 'unauthorized', message: '' } }, { status: 401 })
  if (user.role !== 'DEAN')
    return HttpResponse.json({ error: { code: 'forbidden', message: '' } }, { status: 403 })
  return null
}

export const riskModelHandlers = [
  http.get('*/api/v1/dean/risk-model', () => guard() ?? HttpResponse.json(riskModelFixture)),
  http.get('*/api/v1/dean/risk-compare', () => guard() ?? HttpResponse.json(riskCompareFixture)),
]
