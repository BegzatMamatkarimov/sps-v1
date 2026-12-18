import { cn } from '@/lib/utils'

interface Option<T extends string> {
  value: T
  label: string
}

interface SegmentedControlProps<T extends string> {
  /** An empty string presses nothing (e.g. an unmarked row). */
  value: T | ''
  options: Option<T>[]
  onChange: (value: T) => void
  /** Accessible name of the group. */
  label: string
}

/** A group of toggle buttons looking like a segmented control (exactly one option is pressed). */
export function SegmentedControl<T extends string>({
  value,
  options,
  onChange,
  label,
}: SegmentedControlProps<T>) {
  return (
    <div role="group" aria-label={label} className="bg-muted inline-flex rounded-md p-0.5">
      {options.map((o) => {
        const selected = o.value === value
        return (
          <button
            key={o.value}
            type="button"
            aria-pressed={selected}
            onClick={() => onChange(o.value)}
            className={cn(
              'h-8 rounded-sm px-3 text-sm font-medium transition-colors outline-none',
              'focus-visible:ring-ring focus-visible:ring-2',
              selected
                ? 'bg-surface text-foreground'
                : 'text-muted-foreground hover:text-foreground',
            )}
          >
            {o.label}
          </button>
        )
      })}
    </div>
  )
}
