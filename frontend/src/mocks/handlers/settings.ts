import { http, HttpResponse } from 'msw'
import type { PointsCell, ScaleRow, SettingValue } from '@/api/settings.types'
import { checkScale, toDraft } from '@/features/dean/settings/scale'
import { settingsDb } from '../settings'
import { currentSession } from './auth'

const error = (code: string, status: number, fields?: Record<string, string>) =>
  HttpResponse.json({ error: { code, message: code, fields } }, { status })

function guard() {
  const user = currentSession()
  if (!user) return error('unauthorized', 401)
  if (user.role !== 'DEAN') return error('forbidden', 403)
  return null
}

/** The same rules as the server (service/settings_spec.go), without the fine print. */
function check(key: string, v: Record<string, number>): Record<string, string> {
  const fields: Record<string, string> = {}
  const range = (name: string, min: number, max: number, integer = false) => {
    const x = v[name]
    if (x === undefined) fields[`value.${name}`] = 'required'
    else if (x < min || x > max) fields[`value.${name}`] = 'out_of_range'
    else if (integer && !Number.isInteger(x)) fields[`value.${name}`] = 'invalid'
  }
  if (key === 'score_weights') {
    ;['rk1', 'rk2', 'exam'].forEach((n) => range(n, 0, 1))
    if (Object.keys(fields).length === 0 && Math.abs(v.rk1! + v.rk2! + v.exam! - 1) > 1e-6)
      fields.value = 'invalid'
  } else if (key === 'risk') {
    range('gpa_low', 0, 10)
    range('att_low', 0, 100)
    range('att_warn', 0, 100)
    range('debt_below', 0, 100, true)
    if (Object.keys(fields).length === 0 && v.att_low! > v.att_warn!)
      fields['value.att_low'] = 'out_of_range'
  } else if (key === 'risk_ml') {
    range('medium', 0, 1)
    range('high', 0, 1)
    if (Object.keys(fields).length === 0 && v.medium! >= v.high!) fields.value = 'invalid'
  } else if (key === 'recommend') {
    range('strong_min', 0, 100)
    range('limit', 1, 20, true)
  } else if (key === 'rating') {
    range('bonus_max', 0, 10)
    range('points_cap', 1, 10000, true)
  }
  return fields
}

export const settingsHandlers = [
  http.get('*/api/v1/dean/settings', () => guard() ?? HttpResponse.json(settingsDb.get())),
  http.put('*/api/v1/dean/settings/:key', async ({ params, request }) => {
    const denied = guard()
    if (denied) return denied
    const key = String(params.key)
    const current = settingsDb.get()
    if (!(key in current.settings)) return error('not_found', 404)
    const { value } = (await request.json()) as { value: SettingValue }
    if (key === 'risk_method') {
      if (value !== 'RULES' && value !== 'ML') return error('validation', 422, { value: 'invalid' })
      settingsDb.set({ settings: { ...current.settings, [key]: value } })
      return HttpResponse.json({ key, value })
    }
    if (typeof value === 'string') return error('validation', 422, { value: 'invalid' })
    const fields = check(key, value)
    if (Object.keys(fields).length > 0) return error('validation', 422, fields)
    settingsDb.set({ settings: { ...current.settings, [key]: value } })
    return HttpResponse.json({ key, value })
  }),
  http.put('*/api/v1/dean/grade-scale', async ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const { items } = (await request.json()) as { items: ScaleRow[] }
    if (checkScale(items.map(toDraft))) return error('validation', 422, { items: 'invalid' })
    settingsDb.set({ gradeScale: items })
    return HttpResponse.json({ items })
  }),
  http.put('*/api/v1/dean/achievement-points', async ({ request }) => {
    const denied = guard()
    if (denied) return denied
    const { items } = (await request.json()) as { items: PointsCell[] }
    if (items.length !== 20) return error('validation', 422, { items: 'invalid' })
    settingsDb.set({ achievementPoints: items })
    return HttpResponse.json({ items })
  }),
]
