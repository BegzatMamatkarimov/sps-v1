import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useMe, useUpdateLocale } from '@/api/auth'
import { useTheme, type Theme } from '@/app/theme-context'
import { Card, CardContent, CardHeader } from '@/components/ui/card'
import { Field, FieldLabel } from '@/components/ui/field'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { LANGUAGES, isLanguage, storeLanguage } from '@/i18n'
import { errorText } from '@/lib/errors'

const THEMES: Theme[] = ['light', 'dark', 'system']

/** Language and theme, saved immediately (language also via PATCH /me). */
export function PreferencesCard() {
  const { t, i18n } = useTranslation('profile')
  const { data: user } = useMe()
  const updateLocale = useUpdateLocale()
  const { theme, setTheme } = useTheme()

  function changeLanguage(lang: string) {
    if (!isLanguage(lang)) return
    void i18n.changeLanguage(lang)
    storeLanguage(lang)
    if (user) {
      updateLocale.mutate(lang, {
        onSuccess: () => toast.success(t('common:saved')),
        onError: (e) => toast.error(errorText(t, e)),
      })
    } else toast.success(t('common:saved'))
  }

  function changeTheme(value: string) {
    setTheme(value as Theme)
    toast.success(t('common:saved'))
  }

  return (
    <Card>
      <CardHeader>
        <h2 className="text-section-title">{t('preferences.title')}</h2>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <Field>
          <FieldLabel htmlFor="pref-language">{t('preferences.language')}</FieldLabel>
          <Select value={i18n.language} onValueChange={changeLanguage}>
            <SelectTrigger id="pref-language" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {LANGUAGES.map((lang) => (
                <SelectItem key={lang} value={lang}>
                  {t(`common:language.${lang}`)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>
        <Field>
          <FieldLabel htmlFor="pref-theme">{t('preferences.theme')}</FieldLabel>
          <Select value={theme} onValueChange={changeTheme}>
            <SelectTrigger id="pref-theme" className="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {THEMES.map((value) => (
                <SelectItem key={value} value={value}>
                  {t(`common:theme.${value}`)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>
      </CardContent>
    </Card>
  )
}
