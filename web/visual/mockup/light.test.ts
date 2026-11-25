import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { JSDOM } from 'jsdom'
import { describe, expect, it } from 'vitest'
import { mockupNames, renderMockup } from './render.ts'

const ROOT = join(import.meta.dirname, '../../..')

function light(name: string): Document {
  return new JSDOM(renderMockup(name, { theme: 'light' })).window.document
}

/** `rgb(185, 119, 14)` as `#b9770e`. */
function hex(rgb: string): string {
  const parts = /^rgb\((\d+), (\d+), (\d+)\)$/.exec(rgb)
  if (parts === null) throw new Error(`not an rgb() colour: ${rgb}`)
  return '#' + parts.slice(1).map((p) => Number(p).toString(16).padStart(2, '0')).join('')
}

function byText<T extends HTMLElement>(doc: Document, selector: string, text: string, has: (el: T) => boolean): T {
  const found = [...doc.querySelectorAll<T>(selector)].find((el) => el.textContent.trim() === text && has(el))
  if (found === undefined) throw new Error(`no ${selector} "${text}"`)
  return found
}

/** The light values of tokens.json, the colours of its light shadows, and the light block of figure.css. */
function allowedLightColours(): Set<string> {
  const tokens = JSON.parse(readFileSync(join(ROOT, 'docs/design/tokens.json'), 'utf8')) as {
    color: { tokens: { value: string | { light: string } }[] }
    shadow: { tokens: { value: string | { light: string } }[] }
  }
  const lightOf = (v: string | { light: string }): string => (typeof v === 'string' ? v : v.light)
  const allowed = new Set<string>()
  for (const t of [...tokens.color.tokens, ...tokens.shadow.tokens]) {
    for (const c of colourLiterals(lightOf(t.value))) allowed.add(c)
  }
  const figure = readFileSync(join(ROOT, 'web/src/theme/figure.css'), 'utf8')
  const block = /:root\[data-theme='light'\]\s*\{([^}]*)\}/.exec(figure)?.[1]
  if (block === undefined) throw new Error('figure.css has no light block')
  for (const c of colourLiterals(block)) allowed.add(c)
  return allowed
}

const HEX = /#[0-9a-fA-F]{3,8}\b/g
const FUNCTION = /\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch)\([^)]*\)/gi

/** Hex and functional colours of a CSS value, normalised: lower case, six digits, single spaces. */
function colourLiterals(value: string): string[] {
  const hexes = [...value.matchAll(HEX)].map(([h]) => {
    const lower = h.toLowerCase()
    return lower.length === 4 ? '#' + [...lower.slice(1)].map((d) => d + d).join('') : lower
  })
  const functions = [...value.matchAll(FUNCTION)].map(([f]) => f.toLowerCase().replace(/\s+/g, ' ').replace(/\( /, '('))
  return [...hexes, ...functions]
}

const COLOUR_PROPERTY = /color|background|border|outline|fill|stroke|shadow|caret|decoration|column-rule/
const PAINT_ATTRIBUTES = ['fill', 'stroke', 'color', 'stop-color', 'flood-color', 'lighting-color']
const KEYWORDS = new Set(['transparent', 'currentcolor', 'inherit', 'initial', 'unset'])

/** Every colour of a rendered page: in style attributes, style elements and SVG paint attributes. */
function coloursOf(doc: Document): string[] {
  const values: string[] = []
  const declarations = (css: string): void => {
    for (const [, property = '', value = ''] of css.matchAll(/([a-z-]+)\s*:\s*([^;{}]+)/gi)) {
      if (COLOUR_PROPERTY.test(property)) values.push(value)
    }
  }
  for (const el of doc.querySelectorAll('*')) {
    declarations(el.getAttribute('style') ?? '')
    for (const name of PAINT_ATTRIBUTES) {
      const v = el.getAttribute(name)
      if (v !== null && el.namespaceURI === 'http://www.w3.org/2000/svg') values.push(v)
    }
  }
  for (const style of doc.querySelectorAll('style')) declarations(style.textContent)
  // A word is a named colour when a colour property accepts it.
  const probe = doc.createElement('i')
  const named = values.flatMap((v) =>
    (v.replace(FUNCTION, ' ').replace(HEX, ' ').match(/[a-z][a-z-]*/gi) ?? []).filter((word) => {
      if (KEYWORDS.has(word.toLowerCase())) return false
      probe.style.color = ''
      probe.style.color = word
      return probe.style.color !== ''
    }),
  )
  return [...values.flatMap(colourLiterals), ...named]
}

describe('light mockups', () => {
  const main = light('Main')

  it('fills the primary action of Main with the light accent', () => {
    const primary = byText<HTMLElement>(main, 'a', 'Read the case', (a) => a.style.backgroundColor !== '')
    expect(hex(primary.style.backgroundColor)).toBe('#b9770e')
    expect(hex(primary.style.color)).toBe('#151619')
  })

  it('draws the Medium tag in the light warning', () => {
    const tag = byText<HTMLElement>(main, 'span', 'Medium', () => true)
    expect(hex(tag.style.borderColor)).toBe('#7a5200')
    expect(hex(tag.style.color)).toBe('#7a5200')
  })

  it('fills the Critical tag with the light danger', () => {
    const tag = byText<HTMLElement>(main, 'span', 'Critical', () => true)
    expect(hex(tag.style.backgroundColor)).toBe('#b3391f')
  })

  it('lays the page on the light ground', () => {
    const page = main.body.querySelector<HTMLElement>(':scope > div')
    expect(hex(page?.style.backgroundColor ?? '')).toBe('#f4f4f2')
    expect(main.documentElement.getAttribute('style')).toContain('background: #f4f4f2')
  })

  it('uses only light tokens and light figure colours in every light file', () => {
    const allowed = allowedLightColours()
    const names = mockupNames()
    expect(names).toHaveLength(15)
    const others = names.flatMap((name) =>
      [...new Set(coloursOf(light(name)))].filter((c) => !allowed.has(c)).map((c) => `${name}Light: ${c}`),
    )
    expect(others).toEqual([])
  })

  it('names a colour that is not a light token', () => {
    const doc = new JSDOM(
      '<p style="color: #123456; background: linear-gradient(red, #f4f4f2) center / 1px no-repeat">x</p>',
    ).window.document
    expect(coloursOf(doc).filter((c) => !allowedLightColours().has(c))).toEqual(['#123456', 'red'])
  })
})
