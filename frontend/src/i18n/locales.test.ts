import { describe, expect, it } from 'vitest'
import { LANGUAGES } from '@/i18n'

const files = import.meta.glob<Record<string, unknown>>('./locales/*/*.json', {
  eager: true,
  import: 'default',
})

function keys(obj: Record<string, unknown>, prefix = ''): string[] {
  return Object.entries(obj).flatMap(([k, v]) =>
    v && typeof v === 'object'
      ? keys(v as Record<string, unknown>, `${prefix}${k}.`)
      : [`${prefix}${k}`],
  )
}

const byLanguage = new Map<string, Map<string, string[]>>()
for (const [path, content] of Object.entries(files)) {
  const [, lang, file] = path.match(/locales\/([^/]+)\/([^/]+)\.json$/) ?? []
  if (!lang || !file) continue
  if (!byLanguage.has(lang)) byLanguage.set(lang, new Map())
  byLanguage.get(lang)!.set(file, keys(content).sort())
}

describe('locale files', () => {
  it('every language has the same namespaces', () => {
    const reference = [...byLanguage.get('ru')!.keys()].sort()
    for (const lang of LANGUAGES) {
      expect([...(byLanguage.get(lang)?.keys() ?? [])].sort(), lang).toEqual(reference)
    }
  })

  it('every namespace has identical keys in ru, kk and en', () => {
    const ru = byLanguage.get('ru')!
    for (const [ns, ruKeys] of ru) {
      for (const lang of LANGUAGES) {
        expect(byLanguage.get(lang)?.get(ns), `${lang}/${ns}`).toEqual(ruKeys)
      }
    }
  })

  it('no value is empty', () => {
    for (const [path, content] of Object.entries(files)) {
      const empty = keys(content).filter((k) => {
        const v = k.split('.').reduce<unknown>((o, p) => (o as Record<string, unknown>)[p], content)
        return typeof v === 'string' && v.trim() === ''
      })
      expect(empty, path).toEqual([])
    }
  })
})

type Flat = Map<string, string>

function flatten(obj: unknown, prefix = '', out: Flat = new Map()): Flat {
  if (typeof obj === 'string') out.set(prefix, obj)
  else if (Array.isArray(obj)) obj.forEach((v, i) => flatten(v, `${prefix}.${i}`, out))
  else if (obj && typeof obj === 'object')
    for (const [k, v] of Object.entries(obj)) flatten(v, prefix ? `${prefix}.${k}` : k, out)
  return out
}

function load(lang: string): Flat {
  const all: Flat = new Map()
  for (const [path, content] of Object.entries(files)) {
    const [, l, file] = path.match(/locales\/([^/]+)\/([^/]+)\.json$/) ?? []
    if (l !== lang) continue
    for (const [k, v] of flatten(content)) all.set(`${file}:${k}`, v)
  }
  return all
}

const placeholders = (s: string) => [...s.matchAll(/\{\{\s*\w+\s*\}\}/g)].map((m) => m[0]).sort()

describe('translations', () => {
  const ru = load('ru')

  it('loads every namespace (the glob did not come back empty)', () => {
    expect(ru.size).toBeGreaterThan(900)
  })

  it.each(['kk', 'en'])('%s keeps the placeholders of ru', (lang) => {
    const tr = load(lang)
    const broken = [...ru].filter(([k, v]) => {
      return placeholders(tr.get(k) ?? '').join() !== placeholders(v).join()
    })
    expect(broken.map(([k]) => k)).toEqual([])
  })

  // Terms that are written the same in Russian and Kazakh (loanwords) or in every language (codes, names).
  const SAME_BY_DESIGN = new Set([
    'GPA', 'GitHub', 'Email', 'F1', 'PR-AUC', 'Brier', '№', 'Русский', 'Қазақша', 'English',
    'Студент', 'Финалист', 'Хакатон', 'Команда', 'Демо', 'Авто', 'Эдвайзер', 'Деканат', 'Семестр',
    'Курс', 'Рейтинг', 'Профиль', 'Импорт', 'Олимпиада', 'Сертификат', 'Спорт', 'Конференция',
    'Онлайн', 'Журнал', 'Модель', 'Провайдер', 'Файл', 'Аудитория', 'Аккаунт',
  ]) // prettier-ignore
  // Strings that only arrange placeholders ("{{group}} · {{semester}}") carry no words to translate.
  const onlyPlaceholders = (v: string) =>
    v.replace(/\{\{\s*\w+\s*\}\}/g, '').replace(/[\s·/:,№\d]/g, '') === ''

  it.each(['kk', 'en'])('%s is translated: at least 99%% of the values differ from ru', (lang) => {
    const tr = load(lang)
    const same = [...ru]
      .filter(([k, v]) => {
        if (tr.get(k) !== v || onlyPlaceholders(v)) return false
        // Russian loanwords are fine in Kazakh; in English only Latin terms and the language names may repeat.
        const russianWord =
          /[\u0400-\u04FF]/.test(v) && lang === 'en' && !k.startsWith('common:language.')
        return russianWord || !SAME_BY_DESIGN.has(v)
      })
      .map(([k]) => k)
    const share = 1 - same.length / ru.size
    expect(share, `identical to ru: ${same.join(', ')}`).toBeGreaterThanOrEqual(0.99)
  })

  it.each(['kk', 'en'])('%s has no sentence copied from ru', (lang) => {
    const tr = load(lang)
    // a copied sentence has several Russian words; one shared word is a loanword
    const copied = [...ru]
      .filter(
        ([k, v]) =>
          tr.get(k) === v && v.split(/\s+/).filter((w) => /[а-яё]{3,}/i.test(w)).length >= 3,
      )
      .map(([k]) => k)
    expect(copied).toEqual([])
  })

  it('en has no Cyrillic text except the language names', () => {
    const cyrillic = [...load('en')]
      .filter(([k, v]) => /[\u0400-\u04FF]/.test(v) && !k.startsWith('common:language.'))
      .map(([k]) => k)
    expect(cyrillic).toEqual([])
  })
})
