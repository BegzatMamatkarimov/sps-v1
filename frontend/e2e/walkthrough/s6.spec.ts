import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot } from '../helpers'

// Stage S6 demo: the teacher enters the grades of the golden student, the student's GPA changes, and the
// advisor and the dean see the same number on the student page. 5 logins (limit 10/minute).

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
const GOLDEN = 'Айгерим Талгатовна Касымова'

/** The GPA written on the student's dashboard. */
async function dashboardGpa(page: Page): Promise<string> {
  const card = page.getByRole('link', { name: /^GPA/ })
  await expect(card).toBeVisible()
  return (await card.innerText()).match(/\d\.\d\d/)![0]
}

/** The GPA of the stat grid on the student page of the staff. */
async function staffGpa(page: Page): Promise<string> {
  const stat = page.getByText('GPA', { exact: true }).locator('xpath=following-sibling::*[1]')
  await expect(stat).toBeVisible()
  return (await stat.innerText()).trim()
}

test('desktop: grades entered by the teacher change the numbers everybody sees', async ({
  page,
}, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  // ---- student: the GPA before ----
  await signIn(page, 'Студент')
  const before = await dashboardGpa(page)
  expect(before).toBe('2.68')
  await signOut(page)

  // ---- teacher: dashboard, the gradebook of a subject of the golden group ----
  await signIn(page, 'Преподаватель')
  await expect(page.getByRole('heading', { name: 'Преподаватель' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Мои предметы' })).toBeVisible()
  await shot(page, testInfo, '01-teacher-dashboard')
  await page
    .getByRole('link', { name: /IS-23-1/ })
    .first()
    .click()
  await expect(page.getByRole('tab', { name: 'Журнал' })).toBeVisible()
  const cell = (kind: string) =>
    page.getByRole('textbox', { name: new RegExp(`^${kind}: ${GOLDEN}`) })
  await shot(page, testInfo, '02-gradebook')
  await cell('РК1').fill('80')
  await cell('РК2').fill('90')
  await cell('Экзамен').fill('95')
  await expect(page.getByText('3 несохранённых изменения')).toBeVisible()
  await shot(page, testInfo, '03-gradebook-unsaved')
  await page.getByRole('button', { name: 'Сохранить' }).click()
  await expect(page.getByText('Оценки сохранены')).toBeVisible()
  const row = page.getByRole('row', { name: new RegExp(GOLDEN) })
  await expect(row.getByText('89')).toBeVisible() // 24 + 27 + 38, computed by the server
  await expect(row.getByText('B+')).toBeVisible()
  // ---- teacher: attendance and the students tab ----
  await page.getByRole('tab', { name: 'Посещаемость' }).click()
  await page.getByRole('button', { name: 'Отметить всех присутствующими' }).click()
  await page.getByRole('button', { name: 'Сохранить' }).click()
  await expect(page.getByText('Посещаемость сохранена')).toBeVisible()
  await shot(page, testInfo, '04-attendance')
  await page.getByRole('tab', { name: 'Студенты' }).click()
  await expect(page.getByRole('row', { name: new RegExp(GOLDEN) })).toBeVisible()
  await shot(page, testInfo, '05-offering-students')
  await signOut(page)

  // ---- student: the GPA changed ----
  await signIn(page, 'Студент')
  const after = await dashboardGpa(page)
  expect(after).not.toBe(before)
  await shot(page, testInfo, '06-student-after')
  await signOut(page)

  // ---- advisor: dashboard, the student page shows the same GPA ----
  await signIn(page, 'Эдвайзер')
  await expect(page.getByRole('heading', { name: 'Группа IS-23-1' })).toBeVisible()
  await shot(page, testInfo, '07-advisor-dashboard')
  await nav(page).getByRole('link', { name: 'Студенты' }).click()
  await expect(page.getByRole('heading', { name: 'Студенты' })).toBeVisible()
  await page.getByRole('row', { name: new RegExp(GOLDEN) }).click()
  await expect(page.getByRole('heading', { name: GOLDEN })).toBeVisible()
  expect(await staffGpa(page)).toBe(after)
  await shot(page, testInfo, '08-advisor-student')
  await nav(page).getByRole('link', { name: 'Рейтинг' }).click()
  await expect(page.getByRole('heading', { name: 'Рейтинг группы IS-23-1' })).toBeVisible()
  await shot(page, testInfo, '09-advisor-rating')
  await signOut(page)

  // ---- dean: analytics, the students list, the same student with the same GPA ----
  await signIn(page, 'Деканат')
  await expect(page.getByRole('heading', { name: 'Аналитика' })).toBeVisible()
  await expect(page.getByText('Группы', { exact: true })).toBeVisible()
  await shot(page, testInfo, '10-dean-analytics')
  await nav(page).getByRole('link', { name: 'Студенты' }).click()
  await expect(page.getByRole('heading', { name: 'Студенты' })).toBeVisible()
  await page.getByRole('textbox', { name: 'Поиск студента' }).fill('Касымова')
  await expect(page.getByRole('row')).toHaveCount(2)
  await shot(page, testInfo, '11-dean-students')
  await page.getByRole('row', { name: new RegExp(GOLDEN) }).click()
  await expect(page.getByRole('heading', { name: GOLDEN })).toBeVisible()
  expect(await staffGpa(page)).toBe(after)
  await expect(page).toHaveURL(/\/dean\/students\/.+/)
})

test('mobile: the teacher dashboard and the gradebook on 390px', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'mobile')
  await signIn(page, 'Преподаватель')
  await expect(page.getByRole('heading', { name: 'Мои предметы' })).toBeVisible()
  await shot(page, testInfo, '01-teacher-dashboard')
  await page
    .getByRole('link', { name: /IS-23-1/ })
    .first()
    .click()
  await expect(page.getByRole('tab', { name: 'Журнал' })).toBeVisible()
  await shot(page, testInfo, '02-gradebook')
})
