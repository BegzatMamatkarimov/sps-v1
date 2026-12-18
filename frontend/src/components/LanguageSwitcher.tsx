import { LanguagesIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useMe, useUpdateLocale } from '@/api/auth'
import { IconButton } from '@/components/IconButton'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { LANGUAGES, isLanguage, storeLanguage } from '@/i18n'
import { errorText } from '@/lib/errors'

/** Changes the interface language; remembers it locally and in the profile when signed in. */
export function LanguageSwitcher() {
  const { t, i18n } = useTranslation()
  const { data: user } = useMe()
  const updateLocale = useUpdateLocale()

  function change(lang: string) {
    if (!isLanguage(lang)) return
    void i18n.changeLanguage(lang)
    storeLanguage(lang)
    if (user && user.locale !== lang) {
      updateLocale.mutate(lang, { onError: (e) => toast.error(errorText(i18n.t.bind(i18n), e)) })
    }
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <IconButton label={t('language.label')}>
          <LanguagesIcon />
        </IconButton>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuRadioGroup value={i18n.language} onValueChange={change}>
          {LANGUAGES.map((lang) => (
            <DropdownMenuRadioItem key={lang} value={lang}>
              {t(`language.${lang}`)}
            </DropdownMenuRadioItem>
          ))}
        </DropdownMenuRadioGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
