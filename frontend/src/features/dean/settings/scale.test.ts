import { describe, expect, it } from 'vitest'
import { checkScale, parseNumber, toScaleRows, type ScaleDraft } from './scale'

const row = (min: number, max: number, letter = 'A', points = '4'): ScaleDraft => ({
  min: String(min),
  max: String(max),
  letter,
  points,
})

describe('parseNumber', () => {
  it('takes a comma or a dot and rejects garbage', () => {
    expect(parseNumber('0,3')).toBe(0.3)
    expect(parseNumber(' 0.3 ')).toBe(0.3)
    expect(parseNumber('')).toBeNull()
    expect(parseNumber('abc')).toBeNull()
    expect(parseNumber('1e999')).toBeNull()
  })
})

describe('checkScale', () => {
  it('accepts a scale covering 0..100, in any row order', () => {
    expect(checkScale([row(50, 100), row(0, 49, 'F', '0')])).toBeNull()
  })

  it('finds a gap, an overlap, a missing start and a missing end', () => {
    expect(checkScale([row(0, 40), row(50, 100)])).toEqual({ kind: 'gap', from: 41 })
    expect(checkScale([row(0, 60), row(50, 100)])).toEqual({ kind: 'overlap', at: 50 })
    expect(checkScale([row(10, 100)])).toEqual({ kind: 'gap', from: 0 })
    expect(checkScale([row(0, 90)])).toEqual({ kind: 'end' })
    expect(checkScale([])).toEqual({ kind: 'start' })
  })

  it('finds an inverted row and bad cells', () => {
    expect(checkScale([row(0, 100), row(60, 50)])).toEqual({ kind: 'inverted', row: 1 })
    expect(checkScale([{ ...row(0, 100), max: '1.5' }])).toEqual({ kind: 'invalid', row: 0 })
    expect(checkScale([row(0, 101)])).toEqual({ kind: 'invalid', row: 0 })
    expect(checkScale([row(0, 100, ' ')])).toEqual({ kind: 'letter', row: 0 })
    expect(checkScale([row(0, 100, 'A', '-1')])).toEqual({ kind: 'points', row: 0 })
  })

  it('builds the body sorted by score with numbers', () => {
    expect(toScaleRows([row(50, 100, ' A ', '4,0'), row(0, 49, 'F', '0')])).toEqual([
      { min: 0, max: 49, letter: 'F', points: 0 },
      { min: 50, max: 100, letter: 'A', points: 4 },
    ])
  })
})
