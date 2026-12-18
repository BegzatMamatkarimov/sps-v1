import { describe, expect, it } from 'vitest'
import { credentialsCsv } from './csv'

const BOM = String.fromCharCode(0xfeff)

describe('credentialsCsv', () => {
  const headers: [string, string, string] = ['Email', 'Name', 'Password']

  it('writes a header and one line per account, with a BOM', () => {
    const csv = credentialsCsv(
      [{ email: 'a@demo.kz', fullName: 'Айбек', password: 'p-1' }],
      headers,
    )
    expect(csv).toBe(`${BOM}Email,Name,Password\r\na@demo.kz,Айбек,p-1\r\n`)
  })

  it('quotes commas and quotes', () => {
    const csv = credentialsCsv(
      [{ email: 'a@demo.kz', fullName: 'Ким, "Ли"', password: 'x' }],
      headers,
    )
    expect(csv).toContain('"Ким, ""Ли"""')
  })

  it('neutralises spreadsheet formulas in names but keeps the password intact', () => {
    const csv = credentialsCsv(
      [{ email: 'a@demo.kz', fullName: '=HYPERLINK("x")', password: '-pw' }],
      headers,
    )
    expect(csv).toContain(`"'=HYPERLINK(""x"")"`)
    expect(csv.trimEnd().endsWith(',-pw')).toBe(true)
  })
})
