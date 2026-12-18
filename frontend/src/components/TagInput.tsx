import { XIcon } from 'lucide-react'
import { useState, type KeyboardEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Input } from '@/components/ui/input'

interface TagInputProps {
  value: string[]
  onChange: (tags: string[]) => void
  /** Accessible name of the text field. */
  label: string
  placeholder?: string
  max?: number
  invalid?: boolean
  /** Id of the text field, so a `<label htmlFor>` points at it. */
  id?: string
  describedBy?: string
}

/** Free-text tags: Enter (or leaving the field) adds one, a chip's button removes it. */
export function TagInput({
  value,
  onChange,
  label,
  placeholder,
  max = 20,
  invalid,
  id,
  describedBy,
}: TagInputProps) {
  const { t } = useTranslation()
  const [text, setText] = useState('')

  function add() {
    const tag = text.trim()
    setText('')
    if (!tag || value.includes(tag) || value.length >= max) return
    onChange([...value, tag])
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter') {
      e.preventDefault() // Enter adds a tag, it must not submit the form
      add()
    } else if (e.key === 'Backspace' && text === '' && value.length > 0) {
      onChange(value.slice(0, -1))
    }
  }

  return (
    <div className="flex flex-col gap-2">
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-1.5">
          {value.map((tag) => (
            <li
              key={tag}
              className="bg-muted inline-flex items-center gap-1 rounded-full py-0.5 pr-1 pl-3 text-sm"
            >
              {tag}
              <button
                type="button"
                aria-label={t('common:removeTag', { tag })}
                className="hover:bg-border rounded-full p-1"
                onClick={() => onChange(value.filter((x) => x !== tag))}
              >
                <XIcon className="size-3" aria-hidden />
              </button>
            </li>
          ))}
        </ul>
      )}
      <Input
        aria-label={label}
        id={id}
        aria-describedby={describedBy}
        aria-invalid={invalid || undefined}
        value={text}
        placeholder={placeholder}
        onChange={(e) => setText(e.target.value)}
        onKeyDown={onKeyDown}
        onBlur={add}
        disabled={value.length >= max}
      />
    </div>
  )
}
