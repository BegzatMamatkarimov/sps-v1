import { mkdirSync } from 'node:fs'
import path from 'node:path'
import { expect, type Page, type TestInfo } from '@playwright/test'

/** Saves a screenshot to docs/reports/screenshots/<STAGE>/<name>-<desktop|mobile>-<light|dark>.png. */
export async function shot(
  page: Page,
  testInfo: TestInfo,
  name: string,
  theme: 'light' | 'dark' = 'light',
): Promise<void> {
  // no hover tooltips or running animations in the picture
  await page.mouse.move(0, 0)
  await page.waitForTimeout(600) // the count-up of a hero number ends after 360 ms
  const stage = process.env.STAGE || 'S0'
  const dir = path.resolve(import.meta.dirname, '../../docs/reports/screenshots', stage)
  mkdirSync(dir, { recursive: true })
  await page.screenshot({ path: path.join(dir, `${name}-${testInfo.project.name}-${theme}.png`) })
}

/** Signs in with the demo account chip of the login page (`Студент`, `Преподаватель`, `Эдвайзер`, `Деканат`). */
export async function signIn(page: Page, chip: string): Promise<void> {
  await page.goto('/login')
  await page.getByRole('button', { name: chip, exact: true }).click()
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('main')).toBeVisible()
}

/** Signs out through the user menu. */
export async function signOut(page: Page): Promise<void> {
  await page.getByRole('button', { name: 'Меню пользователя' }).click()
  await page.getByRole('menuitem', { name: 'Выйти' }).click()
  await expect(page).toHaveURL(/\/login$/)
}
