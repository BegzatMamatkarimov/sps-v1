import { SparklesIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { Role } from '@/api/common'
import { Button } from '@/components/ui/button'

interface Props {
  role: Role
  onPick: (question: string) => void
}

/** The start of a chat: what the assistant is and four (three for a teacher) questions to start from. */
export function EmptyChat({ role, onPick }: Props) {
  const { t } = useTranslation('assistant')
  const list = t(`suggestions.${role === 'TEACHER' ? 'teacher' : 'student'}`, {
    returnObjects: true,
  })
  const suggestions = Array.isArray(list) ? (list as string[]) : []
  return (
    <div className="flex h-full flex-col items-center justify-center gap-4 px-4 text-center">
      <span className="bg-brand/10 text-brand flex size-12 items-center justify-center rounded-full">
        <SparklesIcon className="size-6" aria-hidden />
      </span>
      <div>
        <h2 className="text-section-title">{t('empty.title')}</h2>
        <p className="text-caption mt-1">{t('empty.hint')}</p>
      </div>
      <ul
        aria-label={t('empty.suggestionsLabel')}
        className="flex max-w-xl flex-wrap justify-center gap-2"
      >
        {suggestions.map((s) => (
          <li key={s}>
            <Button type="button" variant="secondary" size="sm" onClick={() => onPick(s)}>
              {s}
            </Button>
          </li>
        ))}
      </ul>
    </div>
  )
}
