import type { KeyboardEvent } from 'react'

interface Props {
  value: string
  label: string
  invalid: boolean
  dirty: boolean
  row: number
  col: number
  onChange: (v: string) => void
}

const DELTAS: Record<string, [number, number]> = {
  ArrowUp: [-1, 0],
  ArrowDown: [1, 0],
  Enter: [1, 0],
  ArrowLeft: [0, -1],
  ArrowRight: [0, 1],
}

/** Focuses the input of another cell of the same gradebook table. */
function moveTo(from: HTMLInputElement, row: number, col: number): boolean {
  const next = from
    .closest('table')
    ?.querySelector<HTMLInputElement>(`input[data-row="${row}"][data-col="${col}"]`)
  next?.focus()
  next?.select()
  return !!next
}

/** An inline score input: arrows and Enter move between cells (left/right only at the edge of the text). */
export function GradeCell({ value, label, invalid, dirty, row, col, onChange }: Props) {
  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    const delta = DELTAS[e.key]
    if (!delta) return
    const el = e.currentTarget
    const atStart = el.selectionStart === 0 && el.selectionEnd === 0
    const atEnd = el.selectionStart === el.value.length && el.selectionEnd === el.value.length
    if (delta[1] < 0 && !atStart && el.selectionStart === el.selectionEnd) return
    if (delta[1] > 0 && !atEnd && el.selectionStart === el.selectionEnd) return
    if (moveTo(el, row + delta[0], col + delta[1])) e.preventDefault()
  }
  return (
    <input
      value={value}
      inputMode="numeric"
      autoComplete="off"
      aria-label={label}
      aria-invalid={invalid || undefined}
      aria-describedby={invalid ? 'grade-invalid' : undefined}
      data-row={row}
      data-col={col}
      data-dirty={dirty || undefined}
      maxLength={3}
      className="aria-invalid:border-danger aria-invalid:ring-danger/20 data-[dirty]:bg-brand/8 focus-visible:ring-ring/50 h-8 w-16 rounded-md border bg-transparent px-2 text-right text-sm outline-none focus-visible:ring-3 aria-invalid:ring-3"
      onChange={(e) => onChange(e.target.value)}
      onKeyDown={onKeyDown}
      onFocus={(e) => e.currentTarget.select()}
    />
  )
}
