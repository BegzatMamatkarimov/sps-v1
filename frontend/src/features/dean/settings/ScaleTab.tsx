import type { TFunction } from 'i18next'
import { PlusIcon, Trash2Icon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { usePutGradeScale } from '@/api/settings'
import type { ScaleRow } from '@/api/settings.types'
import { IconButton } from '@/components/IconButton'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { errorText } from '@/lib/errors'
import { checkScale, toDraft, toScaleRows, type ScaleDraft, type ScaleProblem } from './scale'

const EMPTY: ScaleDraft = { min: '', max: '', letter: '', points: '' }

function problemText(t: TFunction, p: ScaleProblem): string {
  const key = `dean:settings.scale.problems.${p.kind}`
  switch (p.kind) {
    case 'gap':
      return t(key, { from: p.from })
    case 'overlap':
      return t(key, { at: p.at })
    case 'start':
    case 'end':
      return t(key)
    default:
      return t(key, { n: p.row + 1 })
  }
}

/** The grade scale: rows of min, max, letter and GPA points; Save is allowed only for a scale covering 0..100. */
export function ScaleTab({ rows }: { rows: ScaleRow[] }) {
  const { t } = useTranslation('dean')
  const save = usePutGradeScale()
  const [draft, setDraft] = useState<ScaleDraft[]>(() => rows.map(toDraft))
  const problem = checkScale(draft)
  const change = (i: number, field: keyof ScaleDraft, value: string) =>
    setDraft((d) => d.map((r, j) => (j === i ? { ...r, [field]: value } : r)))

  function submit() {
    if (problem) return
    save.mutate(toScaleRows(draft), {
      onSuccess: ({ items }) => {
        setDraft(items.map(toDraft))
        toast.success(t('settings.saved'))
      },
      onError: (e) => toast.error(errorText(t, e)),
    })
  }

  const cols = ['min', 'max', 'letter', 'points'] as const
  return (
    <div className="flex max-w-2xl flex-col gap-4">
      <p className="text-caption">{t('settings.intro.scale')}</p>
      <div role="group" aria-label={t('settings.tabs.scale')} className="flex flex-col gap-2">
        <div className="text-caption grid grid-cols-[repeat(4,1fr)_2.5rem] gap-2 px-1">
          {cols.map((c) => (
            <span key={c}>{t(`settings.scale.columns.${c}`)}</span>
          ))}
          <span className="sr-only">{t('settings.scale.columns.actions')}</span>
        </div>
        {draft.map((r, i) => (
          <div
            key={i}
            role="group"
            aria-label={t('settings.scale.row', { n: i + 1 })}
            className="grid grid-cols-[repeat(4,1fr)_2.5rem] items-center gap-2"
          >
            {cols.map((c) => (
              <Input
                key={c}
                aria-label={`${t('settings.scale.row', { n: i + 1 })}: ${t(`settings.scale.columns.${c}`)}`}
                inputMode={c === 'letter' ? 'text' : 'decimal'}
                value={r[c]}
                onChange={(e) => change(i, c, e.target.value)}
              />
            ))}
            <IconButton
              label={t('settings.scale.remove', { n: i + 1 })}
              onClick={() => setDraft((d) => d.filter((_, j) => j !== i))}
            >
              <Trash2Icon />
            </IconButton>
          </div>
        ))}
      </div>
      {problem && (
        <p role="alert" className="text-danger text-sm">
          {problemText(t, problem)}
        </p>
      )}
      <div className="flex gap-2">
        <Button variant="secondary" onClick={() => setDraft((d) => [...d, EMPTY])}>
          <PlusIcon aria-hidden />
          {t('settings.scale.add')}
        </Button>
        <Button onClick={submit} loading={save.isPending} disabled={problem !== null}>
          {t('settings.save')}
        </Button>
      </div>
    </div>
  )
}
