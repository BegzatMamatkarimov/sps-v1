import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { shot, signIn, signOut } from '../helpers'

// Stage F-D walkthrough: data in and out. The dean imports a student file that has one error, sees it
// highlighted, fixes the file and commits; the student downloads a transcript. 2 logins.
// The import renames an existing student and the name is restored at the end: a new account would stay
// in its group and change the numbers other checks rely on.

const HEADERS = 'email,full_name,group,student_number'

interface Student {
  email: string
  fullName: string
  studentNumber: string
  group: { name: string }
}

/** Writes a small workbook with the stdlib-only helper that the smoke test uses too. */
function workbook(dir: string, name: string, ...rows: string[]): string {
  const file = join(dir, name)
  execFileSync('python3', [
    resolve(import.meta.dirname, '../../../scripts/mkxlsx.py'),
    file,
    HEADERS,
    ...rows,
  ])
  return file
}

const row = (s: Student, name = s.fullName, email = s.email) =>
  `${email},${name},${s.group.name},${s.studentNumber}`

async function restoreName(page: Page, file: string): Promise<void> {
  const res = await page.request.post('/api/v1/dean/import/students?dryRun=false', {
    multipart: {
      file: {
        name: 'restore.xlsx',
        mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        buffer: readFileSync(file),
      },
    },
  })
  // a failed restore would leave the renamed student for every later spec
  expect(res.ok()).toBeTruthy()
}

test('desktop project: import with a fixed error, then a transcript download', async ({
  page,
}, testInfo) => {
  test.skip(testInfo.project.name !== 'desktop')

  await signIn(page, 'Деканат')
  const list = await page.request.get('/api/v1/dean/users?role=STUDENT&isActive=true&limit=100')
  const students = ((await list.json()) as { items: (Student & { id: string })[] }).items
  const target = students.find((s) => s.email !== 'student@demo.kz')!
  const dir = mkdtempSync(join(tmpdir(), 'sps-fd-'))
  const bad = workbook(dir, 'bad.xlsx', row(target, 'Walk Renamed', 'broken-email'))
  const good = workbook(dir, 'good.xlsx', row(target, 'Walk Renamed'))
  const original = workbook(dir, 'original.xlsx', row(target))

  try {
    // 1. choose what to import and take the template
    await page.goto('/dean/import')
    await expect(page.getByRole('heading', { name: 'Импорт из Excel' })).toBeVisible()
    await expect(page.getByRole('link', { name: 'Скачать шаблон' })).toBeVisible()
    await shot(page, testInfo, '01-import-kind')
    await page.getByRole('button', { name: 'Далее' }).click()

    // 2. a file with one broken email: the error is shown by its Excel row, Commit stays disabled
    await page.locator('input[type=file]').setInputFiles(bad)
    await expect(page.getByRole('heading', { name: /Проверка: bad.xlsx/ })).toBeVisible()
    await expect(page.getByRole('main').getByRole('alert')).toContainText('Ошибок в файле: 1')
    await expect(page.getByRole('row').nth(1)).toContainText('2')
    await expect(page.getByRole('button', { name: 'Записать' })).toBeDisabled()
    await shot(page, testInfo, '02-import-errors')

    // 3. the fixed file passes the check and is written
    await page.getByRole('button', { name: 'Выбрать другой файл' }).click()
    await page.locator('input[type=file]').setInputFiles(good)
    await expect(page.getByRole('heading', { name: /Проверка: good.xlsx/ })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Записать' })).toBeEnabled()
    await shot(page, testInfo, '03-import-preview')
    await page.getByRole('button', { name: 'Записать' }).click()
    await expect(page.getByRole('heading', { name: 'Готово' })).toBeVisible()
    await expect(page.getByRole('status')).toContainText('обновлено: 1')
    await shot(page, testInfo, '04-import-result')
  } finally {
    // 4. the original name comes back, whatever happened above
    await restoreName(page, original)
  }
  await signOut(page)

  // 5. the student downloads the transcript as PDF
  await signIn(page, 'Студент')
  await expect(page.getByText('2.68').first()).toBeVisible()
  await page.goto('/student/grades')
  await page.getByRole('button', { name: 'Скачать' }).click()
  await shot(page, testInfo, '05-download-menu')
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.getByRole('menuitem', { name: 'Транскрипт (PDF)' }).click(),
  ])
  expect(download.suggestedFilename()).toMatch(/\.pdf$/)
})
