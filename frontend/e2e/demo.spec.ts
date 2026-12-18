import type { Page } from '@playwright/test'
import { test, expect } from './fixtures'
import { signIn, signOut } from './helpers'

// The demo scenario of docs/demo.md against the seeded app (the stack runs without AI keys, so the mock
// provider answers): the student adds a hackathon → the advisor approves it → the student's place in the
// rating "GPA + achievements" improves → the assistant answers → the dean's analytics loads.
// 4 logins (the API allows 10 a minute per IP).

const nav = (page: Page) => page.getByRole('navigation', { name: 'Основная навигация' })
const label = (page: Page, text: string) => page.getByLabel(new RegExp(`^${text}( \\*)?$`))

/** The place and the score of the student's "My position" card in the mode GPA + achievements. */
async function myPlace(page: Page): Promise<{ place: number; score: number }> {
  await page.goto('/student/rating?mode=gpa_plus')
  const place = page.getByText(/^\d+ из \d+$/)
  await expect(place).toBeVisible()
  const score = page.getByText(/^Балл: \d+\.\d+$/)
  return {
    place: Number((await place.innerText()).split(' ')[0]),
    score: Number((await score.innerText()).replace('Балл: ', '')),
  }
}

test('demo: hackathon, approval, rating, assistant, dean analytics', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  await signIn(page, 'Студент')
  await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
  const before = await myPlace(page)

  // the student adds a hackathon with the project and a proof file
  await page.goto('/student/achievements')
  await page.getByRole('link', { name: 'Добавить достижение' }).first().click()
  await page.getByRole('combobox', { name: /^Тип/ }).click()
  await page.getByRole('option', { name: 'Хакатон' }).click()
  await label(page, 'Название').fill('Demo Hack')
  await label(page, 'Дата').fill('2026-10-01')
  await page.getByRole('combobox', { name: /^Уровень/ }).click()
  await page.getByRole('option', { name: 'Победитель' }).click()
  await label(page, 'Название команды').fill('Demo Team')
  const members = page.getByRole('textbox', { name: 'Участники команды' })
  await members.fill('Анна')
  await members.press('Enter')
  await label(page, 'Название проекта').fill('Demo Project')
  await page.getByTestId('file-input').setInputFiles({
    name: 'proof.pdf',
    mimeType: 'application/pdf',
    buffer: Buffer.from(
      '%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n',
    ),
  })
  await expect(page.getByText('proof.pdf')).toBeVisible()
  await page.getByRole('button', { name: 'Отправить на проверку' }).click()
  await expect(page.getByText('Отправлено эдвайзеру')).toBeVisible()
  await signOut(page)

  // the advisor approves it
  await signIn(page, 'Эдвайзер')
  await nav(page)
    .getByRole('link', { name: /Проверка/ })
    .click()
  await page.getByRole('row').filter({ hasText: 'Demo Hack' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByTestId('points-line')).toHaveText('Баллы к начислению: 30')
  await dialog.getByRole('button', { name: 'Подтвердить' }).click()
  await expect(page.getByText('Достижение подтверждено')).toBeVisible()
  await signOut(page)

  // the student's place improves
  await signIn(page, 'Студент')
  const after = await myPlace(page)
  expect(after.score).toBeGreaterThan(before.score)
  expect(after.place).toBeLessThan(before.place)

  // the assistant answers from the student's data (the mock provider: no keys in the stack)
  await nav(page).getByRole('link', { name: 'Ассистент' }).click()
  await page.getByRole('button', { name: 'Как подняться в рейтинге?' }).click()
  const log = page.getByRole('log')
  await expect(log.getByText(/Режим без ИИ-провайдера/)).toBeVisible()
  await expect(log.getByText('Модель: mock')).toBeVisible()
  await signOut(page)

  // the dean's analytics
  await signIn(page, 'Деканат')
  await expect(page.getByRole('heading', { name: 'Аналитика' })).toBeVisible()
  await expect(page.getByText('Группы', { exact: true })).toBeVisible()
  await expect(page.getByRole('row', { name: /IS-23-1/ }).first()).toBeVisible()
  await expect(page.getByText('Лучшие студенты')).toBeVisible()
})
