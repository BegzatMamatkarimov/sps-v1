import { test, expect } from '../fixtures'
import { shot, signIn, signOut } from '../helpers'
import type { Page } from '@playwright/test'

// Stage F-C walkthrough: the intelligence layer. The dean reads the model page, switches the risk method to ML
// (the badges get a model tooltip), switches back, and a student sees recommendations. 2 logins.

async function setMethod(page: Page, label: 'Правила' | 'Модель ML') {
  await page.goto('/dean/settings?tab=risk')
  await page.getByRole('combobox', { name: 'Метод' }).click()
  await page.getByRole('option', { name: label }).click()
  await page.getByRole('button', { name: 'Применить метод' }).click()
  await expect(page.getByText('Настройки сохранены').first()).toBeVisible()
}

test('desktop project: risk model, method switch and recommendations', async ({
  page,
}, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  await signIn(page, 'Деканат')
  try {
    // 1. the model page: ML against the rules
    await page.goto('/dean/risk-model')
    await expect(page.getByRole('heading', { name: 'Модель риска' })).toBeVisible()
    await expect(page.getByTestId('metrics-ml')).toContainText('AUC')
    await expect(page.getByTestId('metrics-rules')).toBeVisible()
    await expect(page.getByRole('img', { name: /ROC-кривые/ })).toBeVisible()
    await expect(page.getByRole('table', { name: /Строки: уровень по правилам/ })).toBeVisible()
    await shot(page, testInfo, '01-risk-model')

    // 2. under the rules no badge says "ML"
    await page.goto('/dean/students')
    await expect(page.getByRole('row').nth(1)).toBeVisible()
    await expect(page.locator('[data-method="ML"]')).toHaveCount(0)

    // 3. switch to ML: the badges now carry the model's tooltip
    await setMethod(page, 'Модель ML')
    await shot(page, testInfo, '02-settings-risk-method')
    await page.goto('/dean/students')
    await expect(page.getByRole('row').nth(1)).toBeVisible()
    await expect(page.locator('[data-method="ML"]').first()).toBeVisible()
    await shot(page, testInfo, '03-students-under-ml')

    // 4. the status of the assistant's providers
    await page.goto('/dean/settings?tab=assistant')
    await expect(page.getByRole('columnheader', { name: 'Провайдер' })).toBeVisible()
    await shot(page, testInfo, '04-settings-assistant')
  } finally {
    // 5. back to the rules, whatever happened: the golden numbers depend on it
    await setMethod(page, 'Правила')
  }
  await page.goto('/dean/students')
  await expect(page.getByRole('row').nth(1)).toBeVisible()
  await expect(page.locator('[data-method="ML"]')).toHaveCount(0)
  await signOut(page)

  // 6. the student: golden numbers are back, and the catalog recommends events
  await signIn(page, 'Студент')
  await expect(page.getByText('2.68').first()).toBeVisible()
  await page.goto('/student/events')
  const strip = page.getByRole('region', { name: 'Рекомендуем вам' })
  await expect(strip).toBeVisible()
  await expect(strip.getByText(/Совпало:/).first()).toBeVisible()
  await shot(page, testInfo, '05-recommended-events')
})
