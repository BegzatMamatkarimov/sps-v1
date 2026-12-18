import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot, signIn, signOut } from '../helpers'

// Stage F-E walkthrough: engagement. A grade change moves a risk level, an advisor rejects an achievement,
// the bell of the student shows the result and the bell of the advisor the risk change; the dean edits the
// schedule in a second browser context while the student keeps their session. Everything is put back: the
// grades restored, the achievement and the lessons deleted. 5 logins on desktop and 2 on mobile (limit 10/minute).
// The dean's pages live in their own context, so the overlap (409) the dean provokes is not a failure of `page`.

const TITLE = 'E2E notice check'
const nav = (page: Page) => page.getByRole('navigation', { name: 'Основная навигация' })

interface Roster {
  students: {
    studentId: string
    fullName: string
    rk1: number | null
    rk2: number | null
    exam: number | null
    risk: { level: string }
  }[]
}

async function deanPage(
  page: Page,
  testInfo: { project: { use: { viewport?: { width: number; height: number } | null } } },
) {
  const browser = page.context().browser()!
  const context = await browser.newContext({
    baseURL: 'http://localhost:4173',
    viewport: testInfo.project.use.viewport ?? undefined,
  })
  const dean = await context.newPage()
  await signIn(dean, 'Деканат')
  return { dean, context }
}

test('desktop: bell, risk notices and the schedule', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  // ---- teacher: their own week, then a grade change that moves a risk level, and back ----
  await signIn(page, 'Преподаватель')
  await nav(page).getByRole('link', { name: 'Расписание' }).click()
  await expect(page.getByRole('heading', { name: 'Расписание', level: 1 })).toBeVisible()
  const offerings = (await (await page.request.get('/api/v1/teacher/offerings')).json()) as {
    items: { id: string }[]
  }
  const off = offerings.items[0]!.id
  const roster = (await (
    await page.request.get(`/api/v1/teacher/offerings/${off}`)
  ).json()) as Roster
  const stu = roster.students.find(
    (s) => s.fullName !== 'Айгерим Талгатовна Касымова' && s.risk.level !== 'HIGH',
  )!
  const put = (items: object[]) =>
    page.request.put(`/api/v1/teacher/offerings/${off}/grades`, { data: { items } })
  const zeros = ['RK1', 'RK2', 'EXAM'].map((kind) => ({ studentId: stu.studentId, kind, score: 0 }))
  expect((await put(zeros)).status()).toBe(200)
  const original = [
    { studentId: stu.studentId, kind: 'RK1', score: stu.rk1 },
    { studentId: stu.studentId, kind: 'RK2', score: stu.rk2 },
    { studentId: stu.studentId, kind: 'EXAM', score: stu.exam },
  ]
  expect((await put(original)).status()).toBe(200)
  await signOut(page)

  // ---- student: an achievement to review ----
  await signIn(page, 'Студент')
  const created = await page.request.post('/api/v1/achievements', {
    data: { type: 'SPORT', title: TITLE, date: '2026-01-10', level: 'WINNER' },
  })
  expect(created.status()).toBe(201)
  const achievementId = ((await created.json()) as { id: string }).id
  await signOut(page)

  // ---- advisor: reject it with a comment; the bell already holds the risk notices ----
  await signIn(page, 'Эдвайзер')
  await nav(page)
    .getByRole('link', { name: /Проверка/ })
    .click()
  await page.getByRole('row').filter({ hasText: TITLE }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel(/^Комментарий/).fill('Нужен документ-подтверждение')
  await dialog.getByRole('button', { name: 'Отклонить' }).click()
  await expect(page.getByText('Достижение отклонено')).toBeVisible()
  await page.getByRole('button', { name: /^Уведомления/ }).click()
  await expect(
    page
      .getByRole('dialog')
      .getByText(new RegExp(`${stu.fullName}: уровень риска изменился`))
      .first(),
  ).toBeVisible()
  await shot(page, testInfo, '01-risk-notice')
  await page.keyboard.press('Escape')
  expect((await page.request.post('/api/v1/notifications/read-all')).status()).toBe(204)
  await signOut(page)

  // ---- student: the bell shows the result, the notice opens the achievement ----
  await signIn(page, 'Студент')
  const bell = page.getByRole('button', { name: /^Уведомления/ })
  await expect(bell).toHaveAccessibleName(/непрочитанных: \d+/)
  await bell.click()
  const popover = page.getByRole('dialog')
  await expect(popover.getByText(`Достижение «${TITLE}» отклонено`)).toBeVisible()
  await shot(page, testInfo, '02-bell')
  await popover.getByRole('button', { name: new RegExp(TITLE) }).click()
  await expect(page).toHaveURL(new RegExp(`/student/achievements/${achievementId}$`))
  await page.goto('/notifications')
  await expect(page.getByRole('heading', { name: 'Уведомления', level: 1 })).toBeVisible()
  await expect(page.getByText(`Достижение «${TITLE}» отклонено`)).toBeVisible()
  await shot(page, testInfo, '03-notifications')
  expect((await page.request.delete(`/api/v1/achievements/${achievementId}`)).status()).toBe(204)
  expect((await page.request.post('/api/v1/notifications/read-all')).status()).toBe(204)

  // ---- dean (own context): add a lesson, see an overlap inside the dialog ----
  const { dean, context } = await deanPage(page, testInfo)
  await nav(dean).getByRole('link', { name: 'Расписание' }).click()
  await expect(dean.getByRole('heading', { name: 'Расписание', level: 1 })).toBeVisible()
  await dean.getByRole('combobox', { name: 'Выберите группу' }).click()
  await dean.getByRole('option', { name: 'IS-23-1' }).click()
  const addTo = (day: string) => dean.getByRole('button', { name: `Добавить занятие: ${day}` })
  await addTo('Суббота').click()
  let form = dean.getByRole('dialog')
  await form.getByRole('combobox', { name: 'Дисциплина и группа' }).click()
  await dean.getByRole('option').first().click()
  await form.getByLabel(/^Начало/).fill('20:00')
  await form.getByLabel(/^Конец/).fill('21:00')
  await form.getByLabel('Аудитория').fill('E2E-1')
  await form.getByRole('button', { name: 'Сохранить' }).click()
  await expect(dean.getByText('Занятие добавлено')).toBeVisible()
  await expect(dean.getByText('20:00–21:00')).toBeVisible()
  await shot(dean, testInfo, '04-dean-schedule')

  await addTo('Суббота').click()
  form = dean.getByRole('dialog')
  await form.getByRole('combobox', { name: 'Дисциплина и группа' }).click()
  await dean.getByRole('option').first().click()
  await form.getByLabel(/^Начало/).fill('20:30')
  await form.getByLabel(/^Конец/).fill('21:30')
  await form.getByRole('button', { name: 'Сохранить' }).click()
  await expect(form.getByRole('alert')).toContainText('Время занято')
  await shot(dean, testInfo, '05-overlap')
  await form.getByRole('button', { name: 'Отмена' }).click()

  // ---- student (still signed in): the week with the new lesson, today highlighted ----
  await nav(page).getByRole('link', { name: 'Расписание' }).click()
  await expect(page.getByRole('heading', { name: 'Расписание', level: 1 })).toBeVisible()
  await expect(page.getByText('20:00–21:00')).toBeVisible()
  await shot(page, testInfo, '06-student-schedule')

  // ---- dean: remove the lesson again ----
  const all = (await (await dean.request.get('/api/v1/dean/schedule')).json()) as {
    items: { id: string; room: string | null }[]
  }
  for (const s of all.items.filter((i) => i.room === 'E2E-1')) {
    expect((await dean.request.delete(`/api/v1/dean/schedule/${s.id}`)).status()).toBe(204)
  }
  await context.close()
})

test('mobile: the schedule is a list of days and the bell fits the topbar', async ({
  page,
}, testInfo) => {
  test.skip(testInfo.project.name !== 'mobile')
  // a lesson on a day of its own (Friday), so that it never collides with the desktop run
  const { dean, context } = await deanPage(page, testInfo)
  const offs = (await (await dean.request.get('/api/v1/dean/offerings')).json()) as {
    items: { id: string; group: { name: string } }[]
  }
  const off = offs.items.find((o) => o.group.name === 'IS-23-1')!.id
  const slot = await dean.request.post('/api/v1/dean/schedule', {
    data: { offeringId: off, weekday: 5, startsAt: '19:00', endsAt: '19:45', room: 'E2E-2' },
  })
  expect(slot.status()).toBe(201)
  const slotId = ((await slot.json()) as { id: string }).id

  await signIn(page, 'Студент')
  await page.goto('/schedule')
  await expect(page.getByRole('heading', { name: 'Расписание', level: 1 })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Пятница' })).toBeVisible()
  await expect(page.getByText('19:00–19:45')).toBeVisible()
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
  expect(overflow).toBeLessThanOrEqual(0)
  await shot(page, testInfo, '07-schedule-list')
  await page.getByRole('button', { name: /^Уведомления/ }).click()
  await expect(page.getByRole('dialog')).toBeVisible()
  await shot(page, testInfo, '08-bell')

  expect((await dean.request.delete(`/api/v1/dean/schedule/${slotId}`)).status()).toBe(204)
  await context.close()
})
