import { ArrowUpIcon, SquareIcon } from 'lucide-react'
import { useEffect, useRef, type KeyboardEvent } from 'react'
import { useTranslation } from 'react-i18next'
import type { AiModel } from '@/api/ai.types'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'

/** The select value that sends no provider. */
export const AUTO = 'auto'

export const MAX_MESSAGE = 2000
const COUNTER_FROM = 1800
const MAX_LINES = 6

interface Props {
  value: string
  onChange: (v: string) => void
  streaming: boolean
  onSend: () => void
  onStop: () => void
  /** Configured providers; the picker is hidden while there are none. */
  models?: AiModel[]
  provider?: string
  onProviderChange?: (provider: string) => void
}

/** Auto-growing textarea (up to 6 lines): Enter sends, Shift+Enter adds a line; Send becomes Stop while streaming. */
export function Composer({
  value,
  onChange,
  streaming,
  onSend,
  onStop,
  models = [],
  provider = AUTO,
  onProviderChange,
}: Props) {
  const { t } = useTranslation('assistant')
  const ref = useRef<HTMLTextAreaElement>(null)

  useEffect(() => {
    const el = ref.current
    if (!el) return
    el.style.height = 'auto'
    const line = parseFloat(getComputedStyle(el).lineHeight) || 20
    el.style.height = `${Math.min(el.scrollHeight, line * MAX_LINES)}px`
  }, [value])

  function onKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key !== 'Enter' || e.shiftKey || e.nativeEvent.isComposing) return
    e.preventDefault()
    if (!streaming && value.trim()) onSend()
  }

  return (
    <div className="flex flex-col gap-1">
      <div className="bg-surface shadow-elevation-1 focus-within:ring-ring/50 flex items-end gap-2 rounded-xl border p-2 focus-within:ring-3">
        <Textarea
          ref={ref}
          rows={1}
          value={value}
          maxLength={MAX_MESSAGE}
          aria-label={t('composer.label')}
          placeholder={t('composer.placeholder')}
          className="max-h-none min-h-0 resize-none border-0 shadow-none focus-visible:ring-0"
          onChange={(e) => onChange(e.target.value)}
          onKeyDown={onKeyDown}
        />
        {streaming ? (
          <Button
            type="button"
            size="icon"
            variant="secondary"
            aria-label={t('composer.stop')}
            onClick={onStop}
          >
            <SquareIcon aria-hidden />
          </Button>
        ) : (
          <Button
            type="button"
            size="icon"
            aria-label={t('composer.send')}
            disabled={!value.trim()}
            onClick={onSend}
          >
            <ArrowUpIcon aria-hidden />
          </Button>
        )}
      </div>
      <div className="text-caption flex justify-between gap-2 px-1">
        <span>{t('composer.caption')}</span>
        {models.length > 0 && onProviderChange && (
          <Select value={provider} onValueChange={onProviderChange} disabled={streaming}>
            <SelectTrigger size="sm" aria-label={t('composer.model')} className="h-7 w-auto gap-1">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={AUTO}>{t('composer.auto')}</SelectItem>
              {models.map((m) => (
                <SelectItem key={m.provider} value={m.provider}>
                  {m.provider} · {m.model}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
        {value.length >= COUNTER_FROM && (
          <span aria-live="polite">
            {t('composer.counter', { length: value.length, max: MAX_MESSAGE })}
          </span>
        )}
      </div>
    </div>
  )
}
