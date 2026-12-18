import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot } from '../helpers'

// Stage S3 demo with student@demo.kz: GPA 2.68, attendance 79%, risk MEDIUM (docs/testing.md#golden).
// The API allows 10 logins a minute per IP: this file makes 2.

async function signInAsStudent(page: Page) {
  await page.goto('/login')
  await page.getByRole('button', { name: 'Студент', exact: true }).click()
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page).toHaveURL(/\/student$/)
}

const main = (page: Page) => page.getByRole('main')

test('desktop: dashboard, grades, attendance and rating of the golden student', async ({
  page,
}, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')
  await signInAsStudent(page)

  // dashboard
  await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
  const banner = page.getByRole('region', { name: /Риск академических проблем: средний/ })
  await expect(banner).toBeVisible()
  await expect(banner.getByText('Задолженность по предмету «Discrete Mathematics»')).toBeVisible()
  await expect(main(page).getByText('2.68').first()).toBeVisible()
  await expect(main(page).getByText('79%')).toBeVisible()
  await expect(main(page).getByText('30', { exact: true })).toBeVisible()
  await expect(page.getByText('Динамика GPA')).toBeVisible()
  await shot(page, testInfo, '01-dashboard')

  await page.getByRole('button', { name: 'Тема', exact: true }).click()
  await page.getByRole('menuitemradio', { name: 'Тёмная' }).click()
  await shot(page, testInfo, '02-dashboard', 'dark')
  await page.getByRole('button', { name: 'Тема', exact: true }).click()
  await page.getByRole('menuitemradio', { name: 'Светлая' }).click()

  // grades: the previous semester has all totals; 48 is a debt
  await page
    .getByRole('navigation', { name: 'Основная навигация' })
    .getByRole('link', { name: 'Оценки' })
    .click()
  await expect(page.getByRole('heading', { name: 'Оценки' })).toBeVisible()
  await page.getByRole('combobox', { name: 'Семестр' }).click()
  await page.getByRole('option').nth(1).click()
  await expect(page).toHaveURL(/semester=/)
  const dm = page.getByRole('row', { name: /Discrete Mathematics/ })
  await expect(dm.getByText('48')).toBeVisible()
  await expect(dm.getByText('48')).toHaveClass(/text-danger/)
  await expect(
    page.getByRole('row', { name: /Algorithms and Data Structures/ }).getByText('B+'),
  ).toBeVisible()
  await shot(page, testInfo, '03-grades')

  // attendance of the current semester: 79%, warning colour
  await page
    .getByRole('navigation', { name: 'Основная навигация' })
    .getByRole('link', { name: 'Посещаемость' })
    .click()
  await expect(page.getByRole('heading', { name: 'Посещаемость' })).toBeVisible()
  await expect(main(page).getByText('79%').first()).toBeVisible()
  await expect(
    page.getByRole('progressbar', { name: 'Общая посещаемость' }).locator('> div'),
  ).toHaveClass(/bg-warning/)
  await shot(page, testInfo, '04-attendance')

  // rating: 20 students of the group, own row highlighted; the mode is kept in the URL
  await page
    .getByRole('navigation', { name: 'Основная навигация' })
    .getByRole('link', { name: 'Рейтинг' })
    .click()
  await expect(page.getByRole('heading', { name: 'Рейтинг' })).toBeVisible()
  await expect(page.getByRole('row')).toHaveCount(21) // header + 20
  const mine = page.getByRole('row', { name: /Касымова/ })
  await expect(mine.getByText('Вы')).toBeVisible()
  await page.getByRole('button', { name: 'GPA + достижения' }).click()
  await expect(page).toHaveURL(/mode=gpa_plus/)
  await expect(page.getByRole('row')).toHaveCount(21)
  await shot(page, testInfo, '05-rating')
})

test('mobile: dashboard and grades on 390px', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'mobile')
  await signInAsStudent(page)
  await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
  await expect(page.getByRole('region', { name: /Риск академических проблем/ })).toBeVisible()
  await shot(page, testInfo, '01-dashboard')

  await page.goto('/student/grades')
  await expect(page.getByRole('heading', { name: 'Оценки' })).toBeVisible()
  await expect(page.getByRole('table')).toBeVisible()
  await shot(page, testInfo, '03-grades')
})
