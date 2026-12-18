import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

/** WCAG AA for the design tokens (docs/design-system.md#tokens): the CSS file itself is parsed, so a changed token that
 *  breaks contrast fails here before it reaches a page. Text pairs need 4.5:1, UI and large-text pairs 3:1. */
// vitest runs from the frontend folder; `css: false` in the config makes a `?raw` import of a CSS file empty
const css = readFileSync(join(process.cwd(), 'src/styles/tokens.css'), 'utf-8')

type Rgb = [number, number, number]
type Theme = Record<string, string>

function block(selector: string): string {
  const start = css.indexOf(`${selector} {`)
  expect(start, `block ${selector}`).toBeGreaterThan(-1)
  return css.slice(start, css.indexOf('\n}', start))
}

function parse(body: string): Theme {
  const out: Theme = {}
  for (const [, name = '', value = ''] of body.matchAll(/--([\w-]+):\s*([^;]+);/g))
    out[name] = value.trim()
  return out
}

const light = parse(block(':root'))
const dark: Theme = { ...light, ...parse(block('.dark')) }

function resolve(theme: Theme, name: string): string {
  const v = theme[name]
  if (v === undefined) throw new Error(`token --${name} is not defined`)
  const alias = /^var\(--([\w-]+)\)$/.exec(v)?.[1]
  return alias ? resolve(theme, alias) : v
}

function hslToRgb(triplet: string): Rgb {
  const m = /^(\d+(?:\.\d+)?)\s+(\d+(?:\.\d+)?)%\s+(\d+(?:\.\d+)?)%$/.exec(triplet)
  if (!m) throw new Error(`not an HSL triplet: "${triplet}"`)
  const h = Number(m[1])
  const s = Number(m[2]) / 100
  const l = Number(m[3]) / 100
  const a = s * Math.min(l, 1 - l)
  const f = (n: number) => {
    const k = (n + h / 30) % 12
    return l - a * Math.max(-1, Math.min(k - 3, 9 - k, 1))
  }
  return [f(0) * 255, f(8) * 255, f(4) * 255]
}

const color = (theme: Theme, name: string): Rgb => hslToRgb(resolve(theme, name))
/** `fg` at `alpha` over `bg`, like a 12% tinted badge background. */
const over = (fg: Rgb, bg: Rgb, alpha: number): Rgb =>
  [0, 1, 2].map((i) => (fg[i] ?? 0) * alpha + (bg[i] ?? 0) * (1 - alpha)) as Rgb

function luminance([r, g, b]: Rgb): number {
  const lin = (c: number) => {
    const v = c / 255
    return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4
  }
  return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b)
}

function contrast(a: Rgb, b: Rgb): number {
  const la = luminance(a)
  const lb = luminance(b)
  return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05)
}

const themes: [string, Theme][] = [
  ['light', light],
  ['dark', dark],
]
const surfaces = ['background', 'surface', 'surface-2', 'muted']

describe.each(themes)('%s theme', (_name, theme) => {
  const c = (name: string) => color(theme, name)

  it.each(surfaces)('foreground text on %s is AA', (surface) => {
    expect(contrast(c('foreground'), c(surface))).toBeGreaterThanOrEqual(4.5)
  })

  it.each(surfaces)('muted-foreground text on %s is AA', (surface) => {
    expect(contrast(c('muted-foreground'), c(surface))).toBeGreaterThanOrEqual(4.5)
  })

  it.each(surfaces)('brand links on %s are AA', (surface) => {
    expect(contrast(c('brand'), c(surface))).toBeGreaterThanOrEqual(4.5)
  })

  it('control borders (--input) reach 3:1 on every surface (WCAG 1.4.11)', () => {
    for (const surface of surfaces) {
      expect(contrast(c('input'), c(surface)), `input on ${surface}`).toBeGreaterThanOrEqual(3)
    }
  })

  it('the focus ring is the brand colour', () => {
    expect(resolve(theme, 'ring')).toBe(resolve(theme, 'brand'))
  })

  it('text on the destructive button (primary-foreground on danger) is AA', () => {
    expect(contrast(c('primary-foreground'), c('danger'))).toBeGreaterThanOrEqual(4.5)
  })

  it.each(['gradient-from', 'gradient-to'])('the letter of the brand mark on %s is AA', (stop) => {
    expect(contrast(c('primary-foreground'), c(stop))).toBeGreaterThanOrEqual(4.5)
  })

  it.each(surfaces)(
    'secondary text on the active nav tint (brand 12%%) over %s is AA',
    (surface) => {
      const tint = over(c('brand'), c(surface), 0.12)
      expect(contrast(c('muted-foreground'), tint)).toBeGreaterThanOrEqual(4.5)
      expect(contrast(c('foreground'), tint)).toBeGreaterThanOrEqual(4.5)
    },
  )

  it('text on the primary button is AA', () => {
    expect(contrast(c('primary-foreground'), c('primary'))).toBeGreaterThanOrEqual(4.5)
  })

  it.each(['success', 'warning', 'danger', 'brand'])(
    '%s text on its own 12%% tint is AA on every surface',
    (status) => {
      for (const surface of surfaces) {
        const tint = over(c(status), c(surface), 0.12)
        expect(
          contrast(c(status), tint),
          `${status} on tint over ${surface}`,
        ).toBeGreaterThanOrEqual(4.5)
      }
    },
  )

  it.each(['success', 'warning', 'danger'])('%s text on plain surfaces is AA', (status) => {
    for (const surface of surfaces) {
      expect(contrast(c(status), c(surface)), `${status} on ${surface}`).toBeGreaterThanOrEqual(4.5)
    }
  })

  it('the focus ring is visible (3:1) on every surface', () => {
    for (const surface of surfaces)
      expect(contrast(c('ring'), c(surface))).toBeGreaterThanOrEqual(3)
  })

  it.each(['chart-1', 'chart-2', 'chart-3', 'chart-4', 'chart-5'])(
    '%s is visible (3:1) on cards',
    (series) => {
      expect(contrast(c(series), c('surface'))).toBeGreaterThanOrEqual(3)
    },
  )

  it('both stops of the accent gradient are readable as large text (3:1) on page and card', () => {
    for (const stop of ['gradient-from', 'gradient-to']) {
      for (const surface of ['background', 'surface']) {
        expect(contrast(c(stop), c(surface)), `${stop} on ${surface}`).toBeGreaterThanOrEqual(3)
      }
    }
  })
})

describe('token file', () => {
  it('defines the new v2 tokens', () => {
    for (const name of [
      'surface-2',
      'elevation-1',
      'elevation-2',
      'accent-gradient',
      'duration-fast',
      'duration-base',
      'duration-slow',
      'ease-out',
    ]) {
      expect(light[name], `--${name}`).toBeDefined()
    }
  })
})
