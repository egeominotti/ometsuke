import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

const FIGURE = readFileSync(join(import.meta.dirname, 'figure.css'), 'utf8')

/** The declarations of the first rule whose selector is `selector`, as `name: value` lines in order. */
function block(selector: string): string[] {
  const at = FIGURE.indexOf(`${selector} {`)
  if (at < 0) throw new Error(`figure.css has no ${selector} block`)
  const body = FIGURE.slice(FIGURE.indexOf('{', at) + 1, FIGURE.indexOf('}', at))
  return body
    .replace(/\/\*.*?\*\//gs, '')
    .split(';')
    .map((d) => d.trim())
    .filter((d) => d !== '')
}

describe('figure.css', () => {
  it('says the light theme once: the chosen light block and the system light block hold the same values', () => {
    const chosen = block(":root[data-theme='light']")
    expect(chosen.length).toBeGreaterThanOrEqual(7)
    expect(block(':root:not([data-theme])')).toEqual(chosen)
  })

  it('gives the dark block every variable the light one sets', () => {
    const names = (lines: string[]) => lines.map((l) => l.slice(0, l.indexOf(':'))).sort()
    expect(names(block(":root[data-theme='dark']"))).toEqual(names(block(":root[data-theme='light']")))
  })
})
