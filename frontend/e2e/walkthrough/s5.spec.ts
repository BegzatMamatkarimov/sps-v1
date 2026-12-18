import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot } from '../helpers'

// Stage S5 demo: the student asks the assistant from the risk banner and from the empty chat; the teacher
// asks about their groups. The stack runs without provider keys, so the mock provider answers (it calls a
// tool and quotes the result). 3 logins (limit 10/minute).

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

const composer = (page: Page) => page.getByRole('textbox', { name: 'Сообщение' })
const log = (page: Page) => page.getByRole('log')

test('desktop: the student and the teacher talk to the assistant', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  // ---- student: the deep link from the risk banner prefills the question and does not send it ----
  await signIn(page, 'Студент')
  await page.getByRole('link', { name: 'Спросить ассистента' }).click()
  await expect(page).toHaveURL(/\/assistant$/)
  await expect(composer(page)).toHaveValue(
    'Почему у меня риск академических проблем и что мне сделать?',
  )
  await expect(page.getByText('Спросите об учёбе')).toBeVisible()
  await shot(page, testInfo, '01-assistant-prefilled')

  // ---- student: a suggestion from the empty state; the answer is built from the real data ----
  await composer(page).fill('')
  await page.getByRole('button', { name: 'Как мне повысить GPA?' }).click()
  await expect(log(page).getByText('Как мне повысить GPA?')).toBeVisible()
  await expect(log(page).getByText(/Режим без ИИ-провайдера/)).toBeVisible()
  await expect(log(page)).toContainText('"gpa":2.68') // the golden student's GPA, quoted from the tool result
  await expect(log(page).getByText('Модель: mock')).toBeVisible()
  await shot(page, testInfo, '02-assistant-answer')

  // ---- student: a second message in the same chat, then a new chat; the list shows both ----
  await composer(page).fill('Есть ли у меня риск?')
  await composer(page).press('Enter')
  await expect(log(page).getByText('Есть ли у меня риск?')).toBeVisible()
  await expect(log(page).getByText('Модель: mock')).toHaveCount(2)
  await page.getByRole('button', { name: 'Новый чат' }).click()
  await expect(page.getByText('Спросите об учёбе')).toBeVisible()
  const chats = page.getByRole('list', { name: 'Чаты' })
  await expect(chats.getByRole('listitem')).toHaveCount(1)
  await chats.getByRole('button', { name: /^Как мне повысить GPA\?/ }).click()
  await expect(log(page).getByText('Есть ли у меня риск?')).toBeVisible()
  await shot(page, testInfo, '03-assistant-chats')

  // ---- student: delete the chat ----
  await chats.getByRole('button', { name: /Действия с чатом/ }).click()
  await page.getByRole('menuitem', { name: 'Удалить' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Удалить' }).click()
  await expect(page.getByText('Чат удалён')).toBeVisible()
  await expect(page.getByText('Чатов пока нет')).toBeVisible()
  await signOut(page)

  // ---- teacher: own suggestions and a question about the groups ----
  await signIn(page, 'Преподаватель')
  await page
    .getByRole('navigation', { name: 'Основная навигация' })
    .getByRole('link', { name: 'Ассистент' })
    .click()
  await expect(page.getByRole('button', { name: 'Кто в моих группах в зоне риска?' })).toBeVisible()
  await shot(page, testInfo, '04-assistant-teacher')
  await page
    .getByRole('button', { name: 'Какие ближайшие мероприятия можно порекомендовать?' })
    .click()
  await expect(log(page).getByText(/Режим без ИИ-провайдера/)).toBeVisible()
  await expect(log(page).getByText('Модель: mock')).toBeVisible()
  await shot(page, testInfo, '05-assistant-teacher-answer')
})

test('mobile: the chat and the chats drawer on 390px', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'mobile')
  await signIn(page, 'Студент')
  await page.goto('/assistant')
  await expect(page.getByText('Спросите об учёбе')).toBeVisible()
  await shot(page, testInfo, '01-assistant')
  await page.getByRole('button', { name: 'История чатов' }).click()
  await expect(page.getByRole('dialog').getByRole('button', { name: 'Новый чат' })).toBeVisible()
  await shot(page, testInfo, '02-assistant-drawer')
})
