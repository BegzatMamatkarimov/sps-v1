import i18next from 'i18next'
import { initReactI18next } from 'react-i18next'

export const LANGUAGES = ['ru', 'kk', 'en'] as const
export type Language = (typeof LANGUAGES)[number]
export const DEFAULT_LANGUAGE: Language = 'ru'
export const LANGUAGE_STORAGE_KEY = 'sps-lang'

/** Namespaces loaded at start; feature namespaces load on first use. */
export const CORE_NAMESPACES = ['common', 'nav', 'auth', 'errors', 'enums'] as const

const loaders = import.meta.glob<{ default: Record<string, unknown> }>('./locales/*/*.json')

export function isLanguage(v: unknown): v is Language {
  return typeof v === 'string' && (LANGUAGES as readonly string[]).includes(v)
}

export function storedLanguage(): Language {
  try {
    const v = localStorage.getItem(LANGUAGE_STORAGE_KEY)
    if (isLanguage(v)) return v
  } catch {
    // storage unavailable
  }
  return DEFAULT_LANGUAGE
}

export function storeLanguage(lang: Language): void {
  try {
    localStorage.setItem(LANGUAGE_STORAGE_KEY, lang)
  } catch {
    // not persisted
  }
}

/** Namespaces are separate JSON files loaded on demand through the dynamic import map. */
const lazyBackend = {
  type: 'backend' as const,
  init() {},
  read(
    language: string,
    namespace: string,
    callback: (err: Error | null, data?: Record<string, unknown>) => void,
  ) {
    const load = loaders[`./locales/${language}/${namespace}.json`]
    if (!load) return callback(new Error(`missing locale file ${language}/${namespace}`))
    load().then(
      (m) => callback(null, m.default),
      (e: unknown) => callback(e instanceof Error ? e : new Error(String(e))),
    )
  },
}

/** Initialises i18next once; resolves when the core namespaces of the language are loaded. */
export async function initI18n(lang: Language = storedLanguage()): Promise<void> {
  if (i18next.isInitialized) {
    await i18next.changeLanguage(lang)
    return
  }
  i18next.on('languageChanged', (lng) => {
    document.documentElement.lang = lng
  })
  await i18next
    .use(lazyBackend)
    .use(initReactI18next)
    .init({
      lng: lang,
      fallbackLng: DEFAULT_LANGUAGE,
      supportedLngs: [...LANGUAGES],
      ns: [...CORE_NAMESPACES],
      defaultNS: 'common',
      interpolation: { escapeValue: false },
      react: { useSuspense: false },
    })
  document.documentElement.lang = i18next.language
}

export { i18next as i18n }
