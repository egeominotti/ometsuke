import { Linter } from 'eslint'
import tseslint from 'typescript-eslint'
import { describe, expect, it } from 'vitest'
import { BANS } from '../eslint-bans.ts'

const linter = new Linter({ configType: 'flat' })
const config: Linter.Config[] = [
  {
    files: ['**/*.tsx'],
    languageOptions: { parser: tseslint.parser, parserOptions: { ecmaFeatures: { jsx: true } } },
    rules: { 'no-restricted-syntax': ['error', ...BANS] as Linter.RuleEntry },
  },
]

const problems = (code: string): number => linter.verify(code, config, 'x.tsx').filter((m) => m.ruleId === 'no-restricted-syntax').length

describe('the markup bans', () => {
  it.each([
    ['the JSX attribute', 'const a = <div dangerouslySetInnerHTML={{ __html: x }} />'],
    ['the prop in a spread object', 'const a = <div {...{ dangerouslySetInnerHTML: { __html: x } }} />'],
    ['the prop by a quoted key', "const p = { 'dangerouslySetInnerHTML': { __html: x } }"],
    ['the prop by shorthand', 'const p = { dangerouslySetInnerHTML }'],
    ['an innerHTML assignment', 'el.innerHTML = x'],
    ['an innerHTML append', 'el.innerHTML += x'],
    ['an outerHTML assignment', 'el.outerHTML = x'],
    ['insertAdjacentHTML', "el.insertAdjacentHTML('beforeend', x)"],
  ])('refuse %s', (_, code) => {
    expect(problems(code)).toBe(1)
  })

  it('leave reading markup and writing text alone', () => {
    expect(problems('const html = el.innerHTML; el.textContent = x; el.insertAdjacentText("beforeend", x)')).toBe(0)
  })
})
