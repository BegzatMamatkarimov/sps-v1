import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { ACHIEVEMENT_LEVELS, ACHIEVEMENT_TYPES } from '@/api/common'
import { usePutPoints } from '@/api/settings'
import type { PointsCell } from '@/api/settings.types'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { errorText } from '@/lib/errors'
import { parseNumber } from './scale'

const cellKey = (c: Pick<PointsCell, 'type' | 'level'>) => `${c.type}/${c.level}`

/** Points per achievement type and level: one input per cell, all sent together. */
export function PointsTab({ cells }: { cells: PointsCell[] }) {
  const { t } = useTranslation(['dean', 'enums'])
  const save = usePutPoints()
  const [draft, setDraft] = useState<Record<string, string>>(() =>
    Object.fromEntries(cells.map((c) => [cellKey(c), String(c.points)])),
  )
  const parsed = ACHIEVEMENT_TYPES.flatMap((type) =>
    ACHIEVEMENT_LEVELS.map((level) => {
      const n = parseNumber(draft[cellKey({ type, level })] ?? '')
      return { type, level, points: n }
    }),
  )
  const invalid = parsed.some(
    (c) => c.points === null || !Number.isInteger(c.points) || c.points < 0,
  )

  function submit() {
    if (invalid) return
    save.mutate(
      parsed.map((c) => ({ ...c, points: c.points! })),
      {
        onSuccess: () => toast.success(t('dean:settings.saved')),
        onError: (e) => toast.error(errorText(t, e)),
      },
    )
  }

  return (
    <div className="flex max-w-3xl flex-col gap-4">
      <p className="text-caption">{t('dean:settings.intro.points')}</p>
      <div className="overflow-x-auto">
        <table className="w-full border-separate border-spacing-2 text-sm">
          <thead>
            <tr>
              <th className="text-caption text-left font-normal">
                {t('dean:settings.points.type')}
              </th>
              {ACHIEVEMENT_LEVELS.map((l) => (
                <th key={l} className="text-caption text-left font-normal">
                  {t(`enums:achievementLevel.${l}`)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {ACHIEVEMENT_TYPES.map((type) => (
              <tr key={type}>
                <th scope="row" className="text-left font-medium">
                  {t(`enums:achievementType.${type}`)}
                </th>
                {ACHIEVEMENT_LEVELS.map((level) => {
                  const k = cellKey({ type, level })
                  return (
                    <td key={level}>
                      <Input
                        inputMode="numeric"
                        aria-label={t('dean:settings.points.cell', {
                          type: t(`enums:achievementType.${type}`),
                          level: t(`enums:achievementLevel.${level}`),
                        })}
                        value={draft[k] ?? ''}
                        aria-invalid={parseNumber(draft[k] ?? '') === null || undefined}
                        onChange={(e) => setDraft((d) => ({ ...d, [k]: e.target.value }))}
                      />
                    </td>
                  )
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {invalid && (
        <p role="alert" className="text-danger text-sm">
          {t('dean:settings.errors.value')}
        </p>
      )}
      <div>
        <Button onClick={submit} loading={save.isPending} disabled={invalid}>
          {t('dean:settings.save')}
        </Button>
      </div>
    </div>
  )
}
