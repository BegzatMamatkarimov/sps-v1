/** `VITE_MOCK=1` runs the SPA on MSW handlers without a backend (Vercel preview). Read at call time. */
export function isMockMode(): boolean {
  return import.meta.env.VITE_MOCK === '1'
}
