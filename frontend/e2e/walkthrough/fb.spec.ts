import { test, expect } from '../fixtures'
import { shot, signIn, signOut } from '../helpers'
import type { Page } from '@playwright/test'

// Stage F-B walkthrough: the dean's administration. Changing the weights changes the teacher's averages,
// reverting it brings the golden numbers back. 6 logins (the limit is 10 per minute).

const weight = (page: Page, name: 'РК1' | 'РК2' | 'экзамена') => page.getByLabel(`Вес ${name}`)

/** The subject cards (with their average totals) of the teacher dashboard for the previous (completed) semester. */
async function teacherAverages(page: Page): Promise<string> {
  await page.goto('/teacher')
  await expect(page.getByRole('heading', { name: 'Мои предметы' })).toBeVisible()
  await page.getByRole('combobox', { name: 'Семестр' }).click()
  await page.getByRole('option').nth(1).click()
  await expect(page).toHaveURL(/semester=/)
  const cards = page.locator('#subjects-title').locator('xpath=..')
  await expect(cards).toContainText(/Средний итог: \d/)
  return (await cards.innerText()).replace(/\s+/g, ' ')
}

async function setWeights(page: Page, rk1: string, rk2: string, exam: string) {
  await page.goto('/dean/settings')
  await expect(page.getByRole('heading', { name: 'Настройки' })).toBeVisible()
  await weight(page, 'РК1').fill(rk1)
  await weight(page, 'РК2').fill(rk2)
  await weight(page, 'экзамена').fill(exam)
  await page.getByRole('button', { name: 'Сохранить' }).click()
  await expect(page.getByText('Настройки сохранены').first()).toBeVisible()
}

test('desktop project: administration of the dean', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  // 1. the teacher's average before the change
  await signIn(page, 'Преподаватель')
  const before = await teacherAverages(page)
  await signOut(page)

  // 2. the dean: users, structure, then new weights
  await signIn(page, 'Деканат')
  await expect(
    page.getByRole('navigation', { name: 'Основная навигация' }).getByText('Администрирование'),
  ).toBeVisible()
  await page.goto('/dean/users')
  await expect(page.getByRole('heading', { name: 'Пользователи' })).toBeVisible()
  await expect(page.getByRole('row').nth(1)).toBeVisible()
  await shot(page, testInfo, '01-users')
  await page.getByRole('button', { name: 'Добавить пользователя' }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await shot(page, testInfo, '02-user-dialog')
  await page.keyboard.press('Escape')

  await page.goto('/dean/structure')
  await expect(page.getByRole('heading', { name: 'Структура' })).toBeVisible()
  await expect(page.getByRole('row').nth(1)).toBeVisible()
  await shot(page, testInfo, '03-structure-groups')
  await page.getByRole('tab', { name: 'Назначения' }).click()
  await expect(page.getByRole('row').nth(1)).toBeVisible()
  await shot(page, testInfo, '04-structure-offerings')

  await page.goto('/dean/settings')
  await expect(weight(page, 'РК1')).toHaveValue('0.3')
  await shot(page, testInfo, '05-settings-weights')
  // weights that do not sum to 1 cannot be saved
  await weight(page, 'экзамена').fill('0.5')
  await expect(page.getByRole('button', { name: 'Сохранить' })).toBeDisabled()
  await expect(
    page.getByRole('status').filter({ hasText: 'Сумма весов должна быть равна 1' }),
  ).toBeVisible()
  await shot(page, testInfo, '06-settings-weights-error')
  await setWeights(page, '0', '0', '1')
  await page.getByRole('tab', { name: 'Шкала оценок' }).click()
  await expect(page.getByLabel('Диапазон 1: От')).toBeVisible()
  await shot(page, testInfo, '07-settings-scale')
  await signOut(page)

  // 3. the teacher sees another average
  await signIn(page, 'Преподаватель')
  const changed = await teacherAverages(page)
  expect(changed).not.toBe(before)
  await signOut(page)

  // 4. the dean reverts the weights
  await signIn(page, 'Деканат')
  await setWeights(page, '0.3', '0.3', '0.4')
  await signOut(page)

  // 5. the teacher is back at the first number, and the golden student has the golden GPA
  await signIn(page, 'Преподаватель')
  expect(await teacherAverages(page)).toBe(before)
  await signOut(page)
  await signIn(page, 'Студент')
  await expect(page.getByText('2.68').first()).toBeVisible()
})
