import { test, expect } from '../fixtures'
import { shot, signIn, signOut } from '../helpers'

// Stage F-A walkthrough: design direction v2 on the key pages of every role, three widths, both themes.
// The layout and accessibility audit is e2e/audit/pages.spec.ts. 4 logins.

async function setTheme(page: import('@playwright/test').Page, name: 'Светлая' | 'Тёмная') {
  await page.getByRole('button', { name: 'Тема', exact: true }).click()
  await page.getByRole('menuitemradio', { name }).click()
}

test('desktop project: the refreshed design', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  await page.goto('/login')
  await expect(page.getByRole('button', { name: 'Войти' })).toBeVisible()
  await shot(page, testInfo, '01-login')

  await signIn(page, 'Студент')
  await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
  // the sidebar is grouped into sections with labels
  await expect(
    page.getByRole('navigation', { name: 'Основная навигация' }).getByText('Учёба'),
  ).toBeVisible()
  // the hero number counts up and ends on the golden value
  await expect(page.getByText('2.68').first()).toBeVisible()
  for (const width of [1280, 768, 390]) {
    await page.setViewportSize({ width, height: 900 })
    await page.goto('/student')
    await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
    await shot(page, testInfo, `02-student-dashboard-${width}`)
  }
  await page.setViewportSize({ width: 1280, height: 900 })
  await page.goto('/student/achievements')
  await expect(page.getByRole('main')).toBeVisible()
  await shot(page, testInfo, '03-achievements')
  await setTheme(page, 'Тёмная')
  await page.goto('/student')
  await expect(page.getByText('2.68').first()).toBeVisible()
  await shot(page, testInfo, '04-student-dashboard-dark', 'dark')
  await page.goto('/student/achievements')
  await expect(page.getByRole('main')).toBeVisible()
  await shot(page, testInfo, '05-achievements-dark', 'dark')
  await setTheme(page, 'Светлая')
  await signOut(page)

  await signIn(page, 'Преподаватель')
  await page.goto('/teacher')
  await expect(page.getByRole('heading', { name: 'Мои предметы' })).toBeVisible()
  await shot(page, testInfo, '06-teacher')
  await signOut(page)

  await signIn(page, 'Эдвайзер')
  await page.goto('/advisor/reviews')
  await expect(page.getByRole('main')).toBeVisible()
  await shot(page, testInfo, '07-advisor-reviews')
  await signOut(page)

  await signIn(page, 'Деканат')
  await page.goto('/dean')
  await expect(page.getByRole('heading', { name: 'Аналитика' })).toBeVisible()
  await shot(page, testInfo, '08-dean-analytics')
  await page.goto('/dean/students')
  await expect(page.getByRole('row').nth(1)).toBeVisible()
  await shot(page, testInfo, '09-dean-students')
})
