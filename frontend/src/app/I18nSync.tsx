import { useEffect } from 'react'
import { useMe } from '@/api/auth'
import { i18n, isLanguage, storeLanguage } from '@/i18n'

/** When a user is signed in, the interface language follows `user.locale`. */
export function I18nSync() {
  const { data: user } = useMe()
  const locale = user?.locale
  useEffect(() => {
    if (locale && isLanguage(locale) && i18n.language !== locale) {
      void i18n.changeLanguage(locale)
      storeLanguage(locale)
    }
  }, [locale])
  return null
}
