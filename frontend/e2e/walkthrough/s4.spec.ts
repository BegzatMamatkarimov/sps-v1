import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot } from '../helpers'

// Stage S4 demo: a student adds a hackathon with a project and a GitHub link, the advisor approves it,
// the rating in mode "GPA + achievements" changes; the dean manages events. 5 logins (limit 10/minute).

async function signIn(page: Page, chip: string) {
  await page.goto('/login')
  await page.getByRole('button', { name: chip, exact: true }).click()
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('main')).toBeVisible()
}

async function signOut(page: Page) {
  await page.getByRole('button', { name: 'Меню пользователя' }).click()
  await page.getByRole('menuitem', { name: 'Выйти' }).click()
  await expect(page).toHaveURL(/\/login$/)
}

const nav = (page: Page) => page.getByRole('navigation', { name: 'Основная навигация' })
const label = (page: Page, text: string) => page.getByLabel(new RegExp(`^${text}( \\*)?$`))

/** Reads the number after "Баллы за достижения" on the dashboard. */
async function dashboardPoints(page: Page): Promise<number> {
  const card = page.getByRole('link', { name: /Баллы за достижения/ })
  await expect(card).toBeVisible()
  return Number((await card.getByText(/^\d+$/).first().innerText()).trim())
}

/** The "Балл: 2.98" line of the rating page's "My position" card. */
async function ratingScore(page: Page): Promise<number> {
  const line = page.getByText(/^Балл: \d+\.\d+$/)
  await expect(line).toBeVisible()
  return Number((await line.innerText()).replace('Балл: ', ''))
}

test('desktop: submit, review, rating and events', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  // ---- student: points and rating before ----
  await signIn(page, 'Студент')
  await expect(page.getByRole('heading', { name: 'Привет, Айгерим' })).toBeVisible()
  const pointsBefore = await dashboardPoints(page)
  await page.goto('/student/rating?mode=gpa_plus')
  const scoreBefore = await ratingScore(page)

  // ---- student: add a hackathon with a project, a GitHub link and a proof file ----
  await page.goto('/student/achievements')
  await expect(page.getByRole('heading', { name: 'Достижения' })).toBeVisible()
  await shot(page, testInfo, '01-achievements')
  await page.getByRole('link', { name: 'Добавить достижение' }).first().click()
  await expect(page.getByRole('heading', { name: 'Новое достижение' })).toBeVisible()
  await page.getByRole('combobox', { name: /^Тип/ }).click()
  await page.getByRole('option', { name: 'Хакатон' }).click()
  await label(page, 'Название').fill('E2E Steppe Hack')
  await label(page, 'Дата').fill('2026-10-01')
  await page.getByRole('combobox', { name: /^Уровень/ }).click()
  await page.getByRole('option', { name: 'Победитель' }).click()
  await label(page, 'Название команды').fill('Byte Steppe')
  await page.getByRole('textbox', { name: 'Участники команды' }).fill('Анна')
  await page.getByRole('textbox', { name: 'Участники команды' }).press('Enter')
  await page.getByRole('textbox', { name: 'Участники команды' }).fill('Борис')
  await page.getByRole('textbox', { name: 'Участники команды' }).press('Enter')
  await label(page, 'Название проекта').fill('SmartCampus')
  await page.getByLabel('Ссылка на GitHub').fill('https://github.com/byte-steppe/smartcampus')
  await page.getByTestId('file-input').setInputFiles({
    name: 'diploma.pdf',
    mimeType: 'application/pdf',
    buffer: Buffer.from(
      '%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n',
    ),
  })
  await expect(page.getByText('diploma.pdf')).toBeVisible()
  await shot(page, testInfo, '02-achievement-form')
  await page.getByRole('button', { name: 'Отправить на проверку' }).click()
  await expect(page).toHaveURL(/\/student\/achievements$/)
  await expect(page.getByText('Отправлено эдвайзеру')).toBeVisible()
  const card = page.getByRole('listitem').filter({ hasText: 'E2E Steppe Hack' })
  await expect(card.getByText('На проверке')).toBeVisible()
  await expect(card.getByText('SmartCampus')).toBeVisible()
  await shot(page, testInfo, '03-achievements-pending')
  await card.getByRole('link', { name: /E2E Steppe Hack/ }).click()
  await expect(page.getByRole('heading', { name: 'E2E Steppe Hack' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'GitHub' })).toBeVisible()
  await shot(page, testInfo, '04-achievement-detail')

  // ---- student: the events catalog ----
  await nav(page).getByRole('link', { name: 'Мероприятия' }).click()
  await expect(page.getByRole('heading', { name: 'Мероприятия' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Я участвовал' }).first()).toBeVisible()
  await shot(page, testInfo, '05-events-catalog')
  await signOut(page)

  // ---- advisor: the inbox, the dialog with the points line, approve ----
  await signIn(page, 'Эдвайзер')
  await nav(page)
    .getByRole('link', { name: /Проверка/ })
    .click()
  await expect(page.getByRole('heading', { name: 'Проверка достижений' })).toBeVisible()
  const row = page.getByRole('row').filter({ hasText: 'E2E Steppe Hack' })
  await expect(row).toBeVisible()
  await shot(page, testInfo, '06-reviews')
  await row.click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByTestId('points-line')).toHaveText('Баллы к начислению: 30')
  await expect(dialog.getByText('SmartCampus')).toBeVisible()
  await shot(page, testInfo, '07-review-dialog')
  await dialog.getByRole('button', { name: 'Подтвердить' }).click()
  await expect(page.getByText('Достижение подтверждено')).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'E2E Steppe Hack' })).toHaveCount(0)
  await signOut(page)

  // ---- student: points +30, the rating score +0.30 in mode gpa_plus ----
  await signIn(page, 'Студент')
  expect(await dashboardPoints(page)).toBe(pointsBefore + 30)
  await page.goto('/student/rating?mode=gpa_plus')
  const scoreAfter = await ratingScore(page)
  expect(Math.round((scoreAfter - scoreBefore) * 100)).toBe(30)
  await shot(page, testInfo, '08-rating-after')
  await signOut(page)

  // ---- dean: add and remove an event ----
  await signIn(page, 'Деканат')
  await nav(page).getByRole('link', { name: 'Мероприятия' }).click()
  await expect(page.getByRole('heading', { name: 'Мероприятия' })).toBeVisible()
  await page.getByRole('button', { name: 'Добавить мероприятие' }).click()
  const eventDialog = page.getByRole('dialog')
  await eventDialog.getByRole('combobox', { name: /^Тип/ }).click()
  await page.getByRole('option', { name: 'Хакатон' }).click()
  await eventDialog.getByLabel(/^Название( \*)?$/).fill('E2E Event')
  await eventDialog.getByLabel(/^Организатор( \*)?$/).fill('E2E Org')
  await eventDialog.getByLabel(/^Дата начала( \*)?$/).fill('2027-05-10')
  await eventDialog.getByLabel(/^Дата окончания( \*)?$/).fill('2027-05-11')
  await shot(page, testInfo, '09-event-dialog')
  await eventDialog.getByRole('button', { name: 'Сохранить' }).click()
  await expect(page.getByText('Мероприятие добавлено')).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'E2E Event' })).toBeVisible()
  await shot(page, testInfo, '10-events-dean')
  await page.getByRole('button', { name: /E2E Event/ }).click()
  await page.getByRole('menuitem', { name: 'Удалить' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Удалить' }).click()
  await expect(page.getByText('Мероприятие удалено')).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'E2E Event' })).toHaveCount(0)
})

test('mobile: the achievements list and the form on 390px', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'mobile')
  await signIn(page, 'Студент')
  await page.goto('/student/achievements')
  await expect(page.getByRole('heading', { name: 'Достижения' })).toBeVisible()
  await shot(page, testInfo, '01-achievements')
  await page.goto('/student/achievements/new')
  await expect(page.getByRole('heading', { name: 'Новое достижение' })).toBeVisible()
  await shot(page, testInfo, '02-achievement-form')
})
