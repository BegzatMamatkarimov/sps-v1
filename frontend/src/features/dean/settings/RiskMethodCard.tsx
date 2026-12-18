import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { usePutSetting } from '@/api/settings'
import type { RiskMethod } from '@/api/student.types'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { errorText } from '@/lib/errors'

const METHODS: RiskMethod[] = ['RULES', 'ML']

/** The risk method: thresholds (rules) or the trained model. It changes the level on every screen, so it has its own Save. */
export function RiskMethodCard({ method }: { method: RiskMethod }) {
  const { t } = useTranslation(['dean', 'common', 'errors'])
  const [value, setValue] = useState<RiskMethod>(method)
  const save = usePutSetting('risk_method')

  return (
    <Card className="mt-6 max-w-xl">
      <CardHeader>
        <h2 className="text-section-title">{t('dean:settings.riskMethod.title')}</h2>
        <p className="text-caption">{t('dean:settings.riskMethod.intro')}</p>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <div className="flex flex-col gap-2">
          <Label htmlFor="risk-method">{t('dean:settings.riskMethod.label')}</Label>
          <Select value={value} onValueChange={(v) => setValue(v as RiskMethod)}>
            <SelectTrigger id="risk-method" className="w-64">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {METHODS.map((m) => (
                <SelectItem key={m} value={m}>
                  {t(`common:riskMethod.${m}`)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <p className="text-caption">{t(`dean:settings.riskMethod.hint.${value}`)}</p>
        </div>
        <div>
          <Button
            type="button"
            disabled={save.isPending || value === method}
            onClick={() =>
              save.mutate(value, {
                onSuccess: () => toast.success(t('dean:settings.saved')),
                onError: (e) => toast.error(errorText(t, e)),
              })
            }
          >
            {t('dean:settings.riskMethod.apply')}
          </Button>
        </div>
      </CardContent>
    </Card>
  )
}
