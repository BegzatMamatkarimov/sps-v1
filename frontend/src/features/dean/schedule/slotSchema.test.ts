import { describe, expect, it } from 'vitest'
import { emptySlot, slotSchema, toSlotInput } from './slotSchema'

const valid = { ...emptySlot(2), offeringId: 'off-1', startsAt: '09:00', endsAt: '10:30' }

describe('slot form', () => {
  it('builds the API payload: numeric weekday, trimmed room, no empty room', () => {
    expect(toSlotInput({ ...valid, room: ' A-101 ' })).toEqual({
      offeringId: 'off-1',
      weekday: 2,
      startsAt: '09:00',
      endsAt: '10:30',
      room: 'A-101',
    })
    expect(toSlotInput(valid)).not.toHaveProperty('room')
  })

  it('needs an offering and both times', () => {
    const r = slotSchema.safeParse(emptySlot(1))
    expect(r.success).toBe(false)
    const fields = r.success ? [] : r.error.issues.map((i) => i.path[0])
    expect(fields).toEqual(expect.arrayContaining(['offeringId', 'startsAt', 'endsAt']))
  })

  it('refuses an end that is not after the start, but allows touching lessons', () => {
    const bad = slotSchema.safeParse({ ...valid, startsAt: '10:00', endsAt: '10:00' })
    expect(bad.success ? '' : bad.error.issues[0]?.message).toBe('out_of_range')
    expect(slotSchema.safeParse({ ...valid, startsAt: '08:00', endsAt: '09:00' }).success).toBe(
      true,
    )
  })

  it('refuses a malformed time and an over-long room', () => {
    expect(slotSchema.safeParse({ ...valid, startsAt: '9:00' }).success).toBe(false)
    expect(slotSchema.safeParse({ ...valid, endsAt: '25:00' }).success).toBe(false)
    expect(slotSchema.safeParse({ ...valid, room: 'x'.repeat(41) }).success).toBe(false)
  })
})
