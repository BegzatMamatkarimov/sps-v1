import type { ImportCredential } from '@/api/import.types'

const BOM = String.fromCharCode(0xfeff)

/** A cell that starts with = + - @ would be run as a formula by Excel: the file comes from user input. */
function cell(value: string, guard: boolean): string {
  const safe = guard && /^[=+\-@\t\r]/.test(value) ? `'${value}` : value
  return /[",\n\r]/.test(safe) ? `"${safe.replace(/"/g, '""')}"` : safe
}

/** The one-time credentials as CSV (UTF-8 with BOM so Excel reads Cyrillic). */
export function credentialsCsv(
  rows: ImportCredential[],
  headers: [string, string, string],
): string {
  const lines = [
    headers.join(','),
    ...rows.map((r) =>
      [cell(r.email, true), cell(r.fullName, true), cell(r.password, false)].join(','),
    ),
  ]
  return `${BOM}${lines.join('\r\n')}\r\n`
}

export function downloadText(name: string, text: string): void {
  const url = URL.createObjectURL(new Blob([text], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = name
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 0) // some browsers start the download after the click returns
}
