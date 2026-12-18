import { test as base, expect } from '@playwright/test'

/** A page that fails the test on console errors and failed requests (status >= 400 or network failure). */
export const test = base.extend({
  page: async ({ page }, use) => {
    const problems: string[] = []
    // An anonymous visit probes GET /api/v1/me, which answers 401 by design.
    const isSessionProbe = (url: string) => /\/api\/v1\/me$/.test(url)
    page.on('console', (m) => {
      if (m.type() !== 'error') return
      if (isSessionProbe(m.location().url) && m.text().includes('401')) return
      problems.push(`console: ${m.text()}`)
    })
    page.on('pageerror', (e) => problems.push(`pageerror: ${e.message}`))
    // A request that got a response is not a failure (HTTP errors are caught below). Chromium may still
    // report ERR_ABORTED for it afterwards, e.g. a 204 through the preview proxy.
    page.on('requestfailed', (r) => {
      void r.response().then((res) => {
        if (!res) problems.push(`requestfailed: ${r.url()} ${r.failure()?.errorText ?? ''}`)
      })
    })
    page.on('response', (r) => {
      if (r.status() === 401 && isSessionProbe(r.url())) return
      if (r.status() >= 400) problems.push(`http ${r.status()}: ${r.url()}`)
    })
    await use(page)
    expect(problems, 'console errors / failed requests').toEqual([])
  },
})

export { expect }
