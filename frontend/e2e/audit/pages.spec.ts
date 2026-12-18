import type { Page } from '@playwright/test'
import { test, expect } from '../fixtures'
import { signIn } from '../helpers'

// Layout and accessibility audit: every page of every role at 390, 768 and 1280 px.
// Run on demand against a running stack: AUDIT=1 npx playwright test e2e/audit --project desktop
// It fails on a horizontal scrollbar and on interactive elements without an accessible name.

const WIDTHS = [390, 768, 1280]

const ROUTES: Record<string, string[]> = {
  Студент: [
    '/student',
    '/student/grades',
    '/student/attendance',
    '/student/rating',
    '/student/achievements',
    '/student/achievements/new',
    '/student/events',
    '/profile',
    '/assistant',
  ],
  Преподаватель: ['/teacher', 'OFFERING'],
  Эдвайзер: [
    '/advisor',
    '/advisor/students',
    '/advisor/reviews',
    '/advisor/rating',
    'STUDENT:/advisor/students',
  ],
  Деканат: ['/dean', '/dean/students', '/dean/events', 'STUDENT:/dean/students'],
}

/** Elements the user can act on that have no accessible name. */
async function unnamed(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const visible = (el: Element) => {
      const r = (el as HTMLElement).getBoundingClientRect()
      return r.width > 0 && r.height > 0 && getComputedStyle(el).visibility !== 'hidden'
    }
    const nameOf = (el: Element): string => {
      const aria = el.getAttribute('aria-label')
      if (aria) return aria
      const by = el.getAttribute('aria-labelledby')
      if (by)
        return by
          .split(' ')
          .map((id) => document.getElementById(id)?.textContent ?? '')
          .join(' ')
          .trim()
      if ((el as HTMLElement).innerText?.trim()) return (el as HTMLElement).innerText.trim()
      const id = el.getAttribute('id')
      if (id && document.querySelector(`label[for="${id}"]`)) return 'label'
      if (el.closest('label')) return 'label'
      return el.getAttribute('title') ?? ''
    }
    const out: string[] = []
    for (const el of document.querySelectorAll(
      'button, a[href], input:not([type=hidden]), select, textarea, [role=button], [role=tab], [role=combobox], [role=checkbox]',
    )) {
      if (visible(el) && !nameOf(el))
        out.push(
          `${el.tagName.toLowerCase()}${el.id ? '#' + el.id : ''}.${String(el.className).split(' ')[0]}`,
        )
    }
    return out
  })
}

for (const [chip, routes] of Object.entries(ROUTES)) {
  test(`audit: ${chip}`, async ({ page }, testInfo) => {
    test.skip(!process.env.AUDIT || testInfo.project.name !== 'desktop', 'run with AUDIT=1')
    await signIn(page, chip)
    const problems: string[] = []
    for (let route of routes) {
      if (route === 'OFFERING') {
        await page.goto('/teacher')
        await page.getByRole('list').getByRole('link').first().click()
        route = new URL(page.url()).pathname
      } else if (route.startsWith('STUDENT:')) {
        await page.goto(route.slice(8))
        await page.getByRole('row').nth(1).click()
        await expect(page.getByRole('tab').first()).toBeVisible()
        route = new URL(page.url()).pathname
      }
      for (const width of WIDTHS) {
        await page.setViewportSize({ width, height: 900 })
        await page.goto(route)
        await expect(page.getByRole('main')).toBeVisible()
        await page.waitForLoadState('networkidle') // data is loaded
        await expect(page.getByRole('main')).not.toHaveAttribute('aria-busy', 'true')
        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
        )
        if (overflow > 1) problems.push(`${route} @${width}: horizontal overflow ${overflow}px`)
        for (const el of await unnamed(page))
          problems.push(`${route} @${width}: no accessible name: ${el}`)
        const small = await page.evaluate(() =>
          [...document.querySelectorAll('button, a[href]')]
            .filter((el) => {
              const r = (el as HTMLElement).getBoundingClientRect()
              return (
                r.width > 0 &&
                window.innerWidth < 640 &&
                r.height < 32 &&
                !el.closest('table, nav, [role=tablist]') &&
                !el.closest('p')
              )
            })
            .map(
              (el) =>
                `${el.tagName.toLowerCase()}:${(el as HTMLElement).innerText.trim().slice(0, 24) || el.getAttribute('aria-label')}`,
            ),
        )
        for (const el of small)
          problems.push(`${route} @${width}: touch target under 32px tall: ${el}`)
      }
    }
    expect(problems.join('\n'), 'layout and accessibility problems').toBe('')
  })
}
