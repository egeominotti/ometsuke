import { describe, expect, it } from 'vitest'
import { watchPolicy } from './watchPolicy'

const fixed = { name: 'guided-test', activity: 'files', scope: 'exact' } as const

describe('guided watch policy settings', () => {
  it('keeps punctuation in one quoted scalar and displays invisible path characters as YAML escapes', () => {
    const path = '/srv/日本/alpha" #,[]\\' + String.fromCodePoint(0x85, 0x2028, 0x2029, 0x202e, 0xe0001) + 'beta'
    const text = watchPolicy({ ...fixed, path })
    expect(text).toContain('values: ["/srv/日本/alpha\\" #,[]\\\\\\u0085\\u2028\\u2029\\u202e\\U000e0001beta"]')
    expect(text.match(/action: Post/gu)).toHaveLength(1)
  })

  it.each(['relative', '/one' + String.fromCodePoint(0) + 'two', '/invalid' + String.fromCharCode(0xd800)])('refuses an unrepresentable path', (path) => {
    expect(() => watchPolicy({ ...fixed, path })).toThrow()
  })

  it('applies the UTF-8 byte limits to the value Tetragon loads', () => {
    const inside = '/' + 'é'.repeat(127)
    expect(() => watchPolicy({ ...fixed, activity: 'connections', path: inside })).not.toThrow()
    expect(() => watchPolicy({ ...fixed, activity: 'connections', path: inside + 'a' })).toThrow(/255/)
    expect(() => watchPolicy({ ...fixed, scope: 'directory', path: inside + '///' })).not.toThrow()
    expect(() => watchPolicy({ ...fixed, scope: 'directory', path: inside + 'a' })).toThrow(/256/)
    expect(() => watchPolicy({ ...fixed, path: '/' + 'a'.repeat(4096) })).toThrow(/4096/)
  })

  it.each(['files', 'connections'] as const)('normalizes the directory boundary for %s, including root', (activity) => {
    expect(watchPolicy({ ...fixed, activity, scope: 'directory', path: '/srv/app///' })).toContain('operator: Prefix, values: ["/srv/app/"]')
    expect(watchPolicy({ ...fixed, activity, scope: 'directory', path: '/' })).toContain('operator: Prefix, values: ["/"]')
  })
})
