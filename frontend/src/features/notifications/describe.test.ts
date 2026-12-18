import { describe, expect, it } from 'vitest'
import type { Notice, NoticeKind } from '@/api/notifications.types'
import { i18n } from '@/i18n'
import { describeNotice } from './describe'

const t = i18n.t.bind(i18n)
const notice = (kind: NoticeKind, payload: unknown): Notice => ({
  id: 'n',
  kind,
  payload,
  readAt: null,
  createdAt: '2026-11-18T10:00:00Z',
})

describe('describeNotice', () => {
  it('builds the review text and links the achievement', () => {
    const d = describeNotice(
      t,
      notice('ACHIEVEMENT_REVIEWED', { achievementId: 'a/1', title: 'Hack', status: 'REJECTED' }),
      'STUDENT',
    )
    expect(d.text).toBe(t('notifications:kinds.ACHIEVEMENT_REVIEWED.REJECTED', { title: 'Hack' }))
    expect(d.to).toBe('/student/achievements/a%2F1') // the id is encoded
  })

  it('words a risk change for the student and for the advisor', () => {
    const p = { studentId: 's1', studentName: 'Aigerim', from: 'LOW', to: 'HIGH' }
    const own = describeNotice(t, notice('RISK_CHANGED', p), 'STUDENT')
    expect(own.text).toContain(t('enums:risk.LOW'))
    expect(own.text).toContain(t('enums:risk.HIGH'))
    expect(own.to).toBe('/student')
    const other = describeNotice(t, notice('RISK_CHANGED', p), 'ADVISOR')
    expect(other.text).toContain('Aigerim')
    expect(other.to).toBe('/advisor/students/s1')
  })

  it.each([null, 42, 'text', [], {}])(
    'a malformed payload (%j) still gives a readable line',
    (payload) => {
      for (const kind of [
        'ACHIEVEMENT_REVIEWED',
        'EVENT_CREATED',
        'RISK_CHANGED',
      ] as NoticeKind[]) {
        const d = describeNotice(t, notice(kind, payload), 'STUDENT')
        expect(d.text.length).toBeGreaterThan(0)
        expect(d.text).not.toContain('enums:') // no raw i18n keys
        expect(d.text).not.toContain('{{')
      }
    },
  )

  it('does not invent levels: a missing or unknown one gives the neutral text', () => {
    const neutral = t('notifications:unknown')
    expect(describeNotice(t, notice('RISK_CHANGED', { from: 'LOW' }), 'STUDENT').text).toBe(neutral)
    expect(
      describeNotice(t, notice('RISK_CHANGED', { from: 'LOW', to: 'FOO' }), 'STUDENT').text,
    ).toBe(neutral)
  })

  it('an unknown kind is the neutral text, without a target', () => {
    const d = describeNotice(t, notice('SOMETHING_NEW' as NoticeKind, {}), 'STUDENT')
    expect(d).toEqual({ text: t('notifications:unknown') })
  })
})
