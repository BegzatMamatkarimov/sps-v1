import { readFileSync } from 'node:fs'
import path from 'node:path'
import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot, signIn, signOut } from '../helpers'

// Stage F-F walkthrough: the interface in Kazakh and English. A student and the dean switch the language in
// the top bar (the choice is saved in their profile, so it is put back to Russian at the end), open the main
// pages and check that the real texts of the locale files are on screen, that the report menu is translated
// and that nothing overflows the viewport (390 px and 1280 px). 2 logins per project (limit 10/minute).

type Lang = 'kk' | 'en'
type Dict = Record<string, unknown>

const dir = path.resolve(import.meta.dirname, '../../src/i18n/locales')
function dict(lang: string, ns: string): Dict {
  return JSON.parse(readFileSync(path.join(dir, lang, `${ns}.json`), 'utf8')) as Dict
}
const text = (lang: string, ns: string, key: string): string =>
  key.split('.').reduce<unknown>((o, k) => (o as Dict)[k], dict(lang, ns)) as string

const languageLabel = (lang: string) => text(lang, 'common', 'language.label')
const languageName = (lang: string) => text('ru', 'common', `language.${lang}`)

async function switchTo(page: Page, from: string, to: string) {
  await page.getByRole('button', { name: languageLabel(from), exact: true }).click()
  // wait for the profile update too: a sign-out right after the click must not cancel it
  const saved = page.waitForResponse(
    (r) => r.url().endsWith('/api/v1/me') && r.request().method() === 'PATCH',
  )
  await page.getByRole('menuitemradio', { name: languageName(to), exact: true }).click()
  expect((await saved).ok()).toBe(true)
  await expect(page.locator('html')).toHaveAttribute('lang', to)
}

/**
 * The page must not scroll sideways, and no button, table header or tab may be clipped by its own box:
 * checked once the data has loaded, at 390 px as well as at 1280 px.
 */
async function expectNoOverflow(page: Page, where: string) {
  await page.waitForLoadState('networkidle')
  const { page: over, clipped } = await page.evaluate(() => ({
    page: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    clipped: [...document.querySelectorAll<HTMLElement>('button, th, [role=tab], [role=menuitem]')]
      .filter((e) => e.offsetParent !== null && e.scrollWidth - e.clientWidth > 1)
      .map((e) => (e.textContent ?? '').trim().slice(0, 40)),
  }))
  expect(over, `horizontal overflow on ${where}`).toBeLessThanOrEqual(1)
  expect(clipped, `clipped text on ${where}`).toEqual([])
}

async function visit(page: Page, lang: Lang, url: string, ns: string, heading: string) {
  await page.goto(url)
  await expect(page.getByRole('heading', { level: 1, name: text(lang, ns, heading) })).toBeVisible()
  await expectNoOverflow(page, `${lang} ${url}`)
}

// A check that failed half-way must not leave the demo accounts in Kazakh or English.
test.afterEach(async ({ page }) => {
  const res = await page.request.patch('/api/v1/me', { data: { locale: 'ru' } }).catch(() => null)
  // 401 is fine: the test ended signed out, so the language was already put back through the menu
  if (res && res.status() !== 401) expect(res.ok()).toBe(true)
})

test('student and dean in Kazakh and English', async ({ page }, testInfo) => {
  test.setTimeout(120_000) // 24 pages are loaded to the end and measured
  // ---- student ----
  await signIn(page, 'Студент')
  let current = 'ru'
  for (const lang of ['kk', 'en'] as const) {
    await switchTo(page, current, lang)
    current = lang
    await visit(page, lang, '/student/grades', 'student', 'grades.title')
    // the report menu is translated, not only the page
    await page.getByRole('button', { name: text(lang, 'reports', 'download') }).click()
    await expect(
      page.getByRole('menuitem', { name: text(lang, 'reports', 'transcriptPdf') }),
    ).toBeVisible()
    await expect(
      page.getByRole('menuitem', { name: text(lang, 'reports', 'transcriptXlsx') }),
    ).toBeVisible()
    await page.keyboard.press('Escape')
    await shot(page, testInfo, `grades-${lang}`)
    await visit(page, lang, '/student/attendance', 'student', 'attendance.title')
    await visit(page, lang, '/student/rating', 'student', 'rating.title')
    await visit(page, lang, '/student/achievements', 'achievements', 'title')
    await visit(page, lang, '/student/events', 'events', 'catalog.title')
    await visit(page, lang, '/schedule', 'schedule', 'title')
    await visit(page, lang, '/notifications', 'notifications', 'title')
    await visit(page, lang, '/assistant', 'assistant', 'title')
    await page.goto('/student')
    await expect(
      page
        .getByRole('main')
        .getByText(text(lang, 'student', 'stats.attendance'))
        .first(),
    ).toBeVisible()
    await expectNoOverflow(page, `${lang} /student`)
    await shot(page, testInfo, `dashboard-${lang}`)
  }
  await switchTo(page, current, 'ru')
  await signOut(page)

  // ---- dean ----
  await signIn(page, 'Деканат')
  current = 'ru'
  for (const lang of ['kk', 'en'] as const) {
    await switchTo(page, current, lang)
    current = lang
    await visit(page, lang, '/dean', 'dean', 'analytics.title')
    await expect(
      page
        .getByRole('main')
        .getByText(text(lang, 'dean', 'analytics.groups.title'))
        .first(),
    ).toBeVisible()
    await shot(page, testInfo, `analytics-${lang}`)
    await visit(page, lang, '/dean/users', 'dean', 'users.title')
    await visit(page, lang, '/dean/structure', 'dean', 'structure.title')
    await visit(page, lang, '/dean/schedule', 'schedule', 'dean.title')
    await visit(page, lang, '/dean/import', 'dean', 'import.title')
    await visit(page, lang, '/dean/settings', 'dean', 'settings.title')
    await shot(page, testInfo, `settings-${lang}`)
    await visit(page, lang, '/dean/risk-model', 'dean', 'riskModel.title')
    await shot(page, testInfo, `riskmodel-${lang}`)
  }
  await switchTo(page, current, 'ru')
  await signOut(page)
})
