/* The files the identity check reads, and the rules about them that more than one module needs:
   the themes, the Light twin of a mockup, the canvas boards and the colours of the theme. */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

export type Theme = 'dark' | 'light'
export const THEMES: readonly Theme[] = ['dark', 'light']

export const ROOT = join(import.meta.dirname, '../..')
export const MOCKUPS = join(ROOT, 'docs/design/mockups')
export const BRAND = join(ROOT, 'brand')
const TOKENS = join(ROOT, 'docs/design/tokens.json')
const FIGURE = join(ROOT, 'web/src/theme/figure.css')

const LIGHT = 'Light'
const EXTENSION = '.dc.html'

/** The component name of a mockup in a theme: `Main`, or its twin `MainLight`. */
export function themedName(name: string, theme: Theme): string {
  if (name.endsWith(LIGHT)) throw new Error(`${name}: name the dark file; the theme picks its ${LIGHT} twin`)
  return theme === 'light' ? name + LIGHT : name
}

/** The file of a mockup in a theme: `Main.dc.html` or `MainLight.dc.html`. */
export function boardFile(name: string, theme: Theme): string {
  return themedName(name, theme) + EXTENSION
}

/** `Main` for `Main.dc.html`. */
export function nameOf(file: string): string {
  if (!file.endsWith(EXTENSION)) throw new Error(`${file} is not a mockup file`)
  return file.slice(0, -EXTENSION.length)
}

export function isLightTwin(file: string): boolean {
  return nameOf(file).endsWith(LIGHT)
}

interface Canvas {
  order: string[]
  boards: Record<string, { w: number; h: number }>
}

function canvas(): Canvas {
  return JSON.parse(readFileSync(join(MOCKUPS, 'canvas.json'), 'utf8')) as Canvas
}

/** The board size of a mockup file in canvas.json, the viewport of its reference. */
export function canvasSize(file: string): { width: number; height: number } {
  const board = canvas().boards[file]
  if (board === undefined) throw new Error(`canvas.json has no board ${file}`)
  return { width: board.w, height: board.h }
}

/** The mockups in canvas order, without the theme suffix: each has a file and a Light twin. */
export function mockupNames(): string[] {
  return canvas()
    .order.filter((file) => !isLightTwin(file))
    .map(nameOf)
}

type TokenValue = string | Record<Theme, string>
interface Tokens {
  color: { tokens: { name: string; value: TokenValue }[] }
  shadow: { tokens: { name: string; value: TokenValue }[] }
}

function tokens(): Tokens {
  return JSON.parse(readFileSync(TOKENS, 'utf8')) as Tokens
}

const inTheme = (value: TokenValue, theme: Theme): string => (typeof value === 'string' ? value : value[theme])

/** A colour token's value in a theme; a token without themes has one value for both. */
export function tokenValue(name: string, theme: Theme): string {
  const token = tokens().color.tokens.find((t) => t.name === name)
  if (token === undefined) throw new Error(`tokens.json has no colour ${name}`)
  return inTheme(token.value, theme)
}

/** The values of every colour and shadow token in a theme, as written in tokens.json. */
export function tokenValues(theme: Theme): string[] {
  const all = tokens()
  return [...all.color.tokens, ...all.shadow.tokens].map((t) => inTheme(t.value, theme))
}

/** The declarations of figure.css for a theme: the first block that names it. */
export function figureBlock(theme: Theme): string {
  const css = readFileSync(FIGURE, 'utf8')
  const block = new RegExp(`:root\\[data-theme='${theme}'\\]\\s*\\{([^}]*)\\}`).exec(css)?.[1]
  if (block === undefined) throw new Error(`figure.css has no ${theme} block`)
  return block
}

const HEX6 = /#[0-9a-fA-F]{6}\b/g

/** The distinct flat colours a theme can paint: its colour tokens and the literals of figure.css. */
export function palette(theme: Theme): string[] {
  const values = [...tokens().color.tokens.map((t) => inTheme(t.value, theme)), figureBlock(theme)]
  return [...new Set(values.flatMap((v) => v.match(HEX6) ?? []).map((h) => h.toLowerCase()))]
}
