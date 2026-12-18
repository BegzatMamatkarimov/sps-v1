import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot } from '../helpers'

// Stage S1-S2 demo: sign in as each demo role, switch theme and language, look at the shell on
// desktop and on a 390px viewport. The API allows 10 logins a minute per IP: this file makes 5.

const ROLES = [
  { chip: 'Студент', home: '/student', title: 'Главная: Студент', shot: '02-student-home' },
  {
    chip: 'Преподаватель',
    home: '/teacher',
    title: 'Главная: Преподаватель',
    shot: '03-teacher-home',
  },
  { chip: 'Эдвайзер', home: '/advisor', title: 'Главная: Эдвайзер', shot: '04-advisor-home' },
  { chip: 'Деканат', home: '/dean', title: 'Главная: Деканат', shot: '05-dean-home' },
]

async function signIn(page: Page, chip: string) {
  await page.goto('/login')
  await page.getByRole('button', { name: chip, exact: true }).click()
  await page.getByRole('button', { name: 'Войти' }).click()
}

async function signOut(page: Page) {
  await page.getByRole('button', { name: 'Меню пользователя' }).click()
  await page.getByRole('menuitem', { name: 'Выйти' }).click()
  await expect(page).toHaveURL(/\/login$/)
}

async function pickTheme(page: Page, name: string) {
  await page.getByRole('button', { name: 'Тема', exact: true }).click()
  await page.getByRole('menuitemradio', { name }).click()
}

test('desktop: login, every role home, theme, profile, 403 and 404', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  await page.goto('/')
  await expect(page).toHaveURL(/\/login$/) // anonymous visitors are sent to the login page
  await expect(page.getByRole('heading', { name: 'Вход в систему' })).toBeVisible()
  await shot(page, testInfo, '01-login')

  for (const role of ROLES) {
    await signIn(page, role.chip)
    await expect(page).toHaveURL(new RegExp(`${role.home}$`))
    await expect(page.getByRole('heading', { name: role.title })).toBeVisible()
    await shot(page, testInfo, role.shot)

    if (role.home === '/student') {
      // dark theme
      await pickTheme(page, 'Тёмная')
      await expect(page.locator('html')).toHaveClass(/dark/)
      await shot(page, testInfo, '06-student-home', 'dark')
      await pickTheme(page, 'Светлая')

      // profile: account card of the golden student, preferences, password
      await page.getByRole('button', { name: 'Меню пользователя' }).click()
      await page.getByRole('menuitem', { name: 'Профиль' }).click()
      await expect(page.getByRole('heading', { name: 'Профиль' })).toBeVisible()
      await expect(page.getByText('IS-23-1')).toBeVisible()
      await expect(page.getByText('2023-101')).toBeVisible()
      await shot(page, testInfo, '07-profile')

      // language is saved in the profile (and restored afterwards)
      await page.getByRole('combobox', { name: 'Язык' }).click()
      await page.getByRole('option', { name: 'Қазақша' }).click()
      await expect
        .poll(async () => (await (await page.request.get('/api/v1/me')).json()).user.locale)
        .toBe('kk')
      await page.getByRole('combobox', { name: 'Язык' }).click()
      await page.getByRole('option', { name: 'Русский' }).click()
      await expect
        .poll(async () => (await (await page.request.get('/api/v1/me')).json()).user.locale)
        .toBe('ru')

      // wrong role → 403, unknown route → 404, both inside the shell
      await page.goto('/teacher')
      await expect(page.getByRole('heading', { name: 'Нет доступа' })).toBeVisible()
      await shot(page, testInfo, '08-forbidden')
      await page.goto('/nowhere')
      await expect(page.getByRole('heading', { name: 'Страница не найдена' })).toBeVisible()
      await shot(page, testInfo, '09-not-found')
      await page.goto('/')
      await expect(page).toHaveURL(/\/student$/)
    }
    await signOut(page)
  }
})

test('mobile: login and the drawer menu on 390px', async ({ page }, testInfo) => {
  test.skip(testInfo.project.name !== 'mobile')

  await page.goto('/login')
  await expect(page.getByRole('heading', { name: 'Вход в систему' })).toBeVisible()
  await shot(page, testInfo, '01-login')

  await signIn(page, 'Студент')
  await expect(page.getByRole('heading', { name: 'Главная: Студент' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Меню', exact: true })).toBeVisible() // sidebar is a drawer here
  await shot(page, testInfo, '02-student-home')

  await page.getByRole('button', { name: 'Меню', exact: true }).click()
  await expect(page.getByRole('dialog').getByRole('link', { name: 'Оценки' })).toBeVisible()
  await shot(page, testInfo, '03-drawer')
})
