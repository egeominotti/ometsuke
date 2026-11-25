import { describe, expect, it } from 'vitest'
import { SHADOW_POLICY } from '@/fixtures/policies'
import { yamlSegments } from './yaml'

const muted = (text: string) => ({ text, muted: true })
const plain = (text: string) => ({ text, muted: false })

/** The text of each line as the segments give it back. */
const joined = (text: string) => yamlSegments(text).map((line) => line.map((s) => s.text).join(''))

describe('yamlSegments', () => {
  it('mutes a key after the indent and the dash of a list item', () => {
    expect(yamlSegments('  - name: policy-mode')).toEqual([[plain('  - '), muted('name:'), plain(' policy-mode')]])
  })

  it('mutes a key at the start of a line and one that ends it', () => {
    expect(yamlSegments('apiVersion: cilium.io/v1alpha1\nmetadata:')).toEqual([
      [muted('apiVersion:'), plain(' cilium.io/v1alpha1')],
      [muted('metadata:')],
    ])
  })

  it('mutes the keys inside braces only', () => {
    expect(yamlSegments('    - { index: 0, type: file }')).toEqual([
      [plain('    - { '), muted('index:'), plain(' 0, '), muted('type:'), plain(' file }')],
    ])
  })

  it('mutes every key of a flow mapping, and none inside its lists', () => {
    expect(yamlSegments('      - { index: 0, operator: Equal, values: [/etc/shadow, x: y] }')).toEqual([
      [
        plain('      - { '),
        muted('index:'),
        plain(' 0, '),
        muted('operator:'),
        plain(' Equal, '),
        muted('values:'),
        plain(' [/etc/shadow, x: y] }'),
      ],
    ])
  })

  it('mutes a comment whole, with the spaces before it', () => {
    expect(yamlSegments('  # 4 more hooks: mmap')).toEqual([[muted('  # 4 more hooks: mmap')]])
    expect(yamlSegments('call: x   # why')).toEqual([[muted('call:'), plain(' x'), muted('   # why')]])
  })

  it('keeps a quoted value unmuted', () => {
    expect(yamlSegments('value: "1"')).toEqual([[muted('value:'), plain(' "1"')]])
  })

  it('starts no comment at a # inside quotes or inside a word', () => {
    expect(yamlSegments('value: "a # b"')).toEqual([[muted('value:'), plain(' "a # b"')]])
    expect(yamlSegments("value: 'a # b' # c")).toEqual([[muted('value:'), plain(" 'a # b'"), muted(' # c')]])
    expect(yamlSegments('value: a#b')).toEqual([[muted('value:'), plain(' a#b')]])
  })

  it('mutes no key in a value or a plain list item', () => {
    expect(yamlSegments('values: [/usr/bin/passwd, /usr/sbin/usermod]')).toEqual([
      [muted('values:'), plain(' [/usr/bin/passwd, /usr/sbin/usermod]')],
    ])
    expect(yamlSegments('- url: http://a:80')).toEqual([[plain('- '), muted('url:'), plain(' http://a:80')]])
    expect(yamlSegments('  - plain')).toEqual([[plain('  - plain')]])
  })

  it('gives one array per line, an empty line included', () => {
    expect(yamlSegments('a: 1\n\nb: 2')).toHaveLength(3)
    expect(yamlSegments('')).toEqual([[]])
  })

  it('gives back every line of the fixture text', () => {
    expect(joined(SHADOW_POLICY.text)).toEqual(SHADOW_POLICY.text.split('\n'))
  })

  it('gives back every line exactly, hostile text included', () => {
    const text = [
      'apiVersion: cilium.io/v1alpha1',
      '    - { index: 1, operator: Equal, values: ["2"] }',
      '        argError: -1',
      '  # 4 more hooks: mmap, two truncate paths, rename',
      '<img src=x onerror=alert(1)>: "unterminated',
      "{ { ,: '}' } # \t\u202e",
      'k:v: x',
      '-',
    ].join('\n')
    expect(joined(text)).toEqual(text.split('\n'))
  })
})
