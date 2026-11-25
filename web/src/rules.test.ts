import { readdirSync, readFileSync } from 'node:fs'
import { extname, join, relative, sep } from 'node:path'
import { describe, expect, it } from 'vitest'

// The CSS named colours, minus `transparent` and `currentcolor`, which carry no hue.
const NAMED = (
  'aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond blue blueviolet ' +
  'brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson cyan ' +
  'darkblue darkcyan darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta ' +
  'darkolivegreen darkorange darkorchid darkred darksalmon darkseagreen darkslateblue ' +
  'darkslategray darkslategrey darkturquoise darkviolet deeppink deepskyblue dimgray dimgrey ' +
  'dodgerblue firebrick floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray ' +
  'green greenyellow grey honeydew hotpink indianred indigo ivory khaki lavender lavenderblush ' +
  'lawngreen lemonchiffon lightblue lightcoral lightcyan lightgoldenrodyellow lightgray ' +
  'lightgreen lightgrey lightpink lightsalmon lightseagreen lightskyblue lightslategray ' +
  'lightslategrey lightsteelblue lightyellow lime limegreen linen magenta maroon ' +
  'mediumaquamarine mediumblue mediumorchid mediumpurple mediumseagreen mediumslateblue ' +
  'mediumspringgreen mediumturquoise mediumvioletred midnightblue mintcream mistyrose moccasin ' +
  'navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen ' +
  'paleturquoise palevioletred papayawhip peachpuff peru pink plum powderblue purple ' +
  'rebeccapurple red rosybrown royalblue saddlebrown salmon sandybrown seagreen seashell sienna ' +
  'silver skyblue slateblue slategray slategrey snow springgreen steelblue tan teal thistle ' +
  'tomato turquoise violet wheat white whitesmoke yellow yellowgreen'
).split(' ')

const NAME = NAMED.join('|')
const HEX = /#[0-9a-fA-F]{3,8}\b/g
const FUNCTION = /\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch)\(/gi
const QUOTED_NAME = new RegExp(`(['"\`])(?:${NAME})\\1`, 'gi')
const UTILITY_PREFIX = 'bg|text|border|ring|fill|stroke|outline|from|to|via|divide|shadow|decoration|accent|caret'
// Tailwind's default palette arrives with its theme file: `bg-red-500`, `text-white`.
const PALETTE = new RegExp(`\\b(?:${UTILITY_PREFIX})-(?:(?:${NAME})-\\d{2,3}|black|white)\\b`, 'g')
const COLOUR_PROPERTY = /color|background|border|outline|fill|stroke|shadow|filter/
const DECLARATION = /([a-z-]+)\s*:\s*([^;{}]+)/gi
const NAMED_WORD = new RegExp(`(?<![\\w-])(?:${NAME})(?![\\w-])`, 'i')

export interface Finding {
  line: number
  text: string
}

function lineOf(text: string, index: number): number {
  return text.slice(0, index).split('\n').length
}

/** Every colour literal of one file, with its line. */
export function findColourLiterals(text: string, extension: string): Finding[] {
  const found: Finding[] = []
  const add = (pattern: RegExp): void => {
    for (const match of text.matchAll(pattern)) {
      found.push({ line: lineOf(text, match.index), text: match[0] })
    }
  }
  add(HEX)
  add(FUNCTION)
  add(PALETTE)
  if (extension === '.css') {
    for (const match of text.matchAll(DECLARATION)) {
      const [whole, property = '', raw = ''] = match
      // Variable names and urls are not colours: `var(--red)`, `url(red.png)`.
      const value = raw.replace(/var\([^)]*\)|url\([^)]*\)|"[^"]*"|'[^']*'/g, '')
      if (COLOUR_PROPERTY.test(property) && NAMED_WORD.test(value)) {
        found.push({ line: lineOf(text, match.index + whole.indexOf(raw)), text: whole.trim() })
      }
    }
  } else {
    add(QUOTED_NAME)
  }
  return found
}

const SRC = import.meta.dirname

/** The folders and files that may hold colour literals, and this file, which defines the rule. */
function isExempt(path: string): boolean {
  const rel = relative(SRC, path).split(sep).join('/')
  return rel.startsWith('theme/generated/') || rel === 'theme/figure.css' || rel === 'rules.test.ts'
}

function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) return sources(path)
    return ['.ts', '.tsx', '.css'].includes(extname(path)) ? [path] : []
  })
}

describe('colour rule', () => {
  it('no colour literal outside the theme', () => {
    const offenders = sources(SRC)
      .filter((path) => !isExempt(path))
      .flatMap((path) =>
        findColourLiterals(readFileSync(path, 'utf8'), extname(path)).map(
          (f) => `${relative(SRC, path)}:${String(f.line)}: ${f.text}`,
        ),
      )
    expect(offenders).toEqual([])
  })

  it('finds hex, functional, named and palette colours, with their line', () => {
    const hex = '#' + 'ff0000'
    const rgb = 'rgb' + '(0, 0, 0)'
    expect(findColourLiterals(`a\nconst c = '${hex}'\n`, '.ts')).toEqual([{ line: 2, text: hex }])
    expect(findColourLiterals(`x: ${rgb}`, '.css')).toEqual([{ line: 1, text: 'rgb(' }])
    expect(findColourLiterals(`const c = 'red'`, '.tsx')).toHaveLength(1)
    expect(findColourLiterals('a {\n  border: 1px solid white;\n}', '.css')).toEqual([
      { line: 2, text: 'border: 1px solid white' },
    ])
    expect(findColourLiterals('<i className="bg-red-500 text-white" />', '.tsx')).toHaveLength(2)
  })

  it('leaves tokens, variables and ordinary words alone', () => {
    expect(findColourLiterals('a { color: var(--red); background: transparent }', '.css')).toEqual([])
    expect(findColourLiterals(`const tone = 'danger'; const id = '#root'`, '.ts')).toEqual([])
    expect(findColourLiterals('<i className="bg-accent text-ink" />', '.tsx')).toEqual([])
  })
})
