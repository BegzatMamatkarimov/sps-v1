import { test, expect } from '../fixtures'
import { shot, signIn, signOut } from '../helpers'

// Stage S7 walkthrough: the polished product at three widths (1280, 768, 390) and in both themes.
// The delivery scenario itself is e2e/demo.spec.ts. 3 logins.

const WIDTHS = [1280, 768, 390]

test('desktop project: key pages at three widths', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  await signIn(page, 'Студент')
  await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
  expect(await page.title()).toBe('Дашборд · SPS')
  for (const width of WIDTHS) {
    await page.setViewportSize({ width, height: 900 })
    await page.goto('/student')
    await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
    await shot(page, testInfo, `01-student-dashboard-${width}`)
  }
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.getByRole('button', { name: 'Тема', exact: true }).click()
  await page.getByRole('menuitemradio', { name: 'Тёмная' }).click()
  await shot(page, testInfo, '02-student-dashboard-dark', 'dark')
  await page.goto('/student/rating?mode=gpa_plus')
  await expect(page.getByText(/^\d+ из \d+$/)).toBeVisible()
  await shot(page, testInfo, '03-rating-dark', 'dark')
  await page.getByRole('button', { name: 'Тема', exact: true }).click()
  await page.getByRole('menuitemradio', { name: 'Светлая' }).click()
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/assistant')
  await expect(page.getByText('Спросите об учёбе')).toBeVisible()
  await shot(page, testInfo, '04-assistant-390')
  await page.setViewportSize({ width: 1280, height: 800 })
  await signOut(page)

  await signIn(page, 'Преподаватель')
  await page.setViewportSize({ width: 768, height: 900 })
  await page.goto('/teacher')
  await expect(page.getByRole('heading', { name: 'Мои предметы' })).toBeVisible()
  await shot(page, testInfo, '05-teacher-768')
  await signOut(page)

  await signIn(page, 'Деканат')
  await page.setViewportSize({ width: 768, height: 900 })
  await page.goto('/dean/students')
  await expect(page.getByRole('heading', { name: 'Студенты' })).toBeVisible()
  await expect(page.getByRole('row').nth(1)).toBeVisible()
  await shot(page, testInfo, '06-dean-students-768')
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/dean')
  await expect(page.getByRole('heading', { name: 'Аналитика' })).toBeVisible()
  await shot(page, testInfo, '07-dean-analytics-390')
})
