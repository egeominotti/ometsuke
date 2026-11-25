import { JSDOM } from 'jsdom'
import { describe, expect, it } from 'vitest'
import { loadComponent } from './render.ts'
import { expand } from './template.ts'

function body(markup: string): HTMLElement {
  return new JSDOM(`<!doctype html><body>${markup}</body>`).window.document.body
}

describe('template', () => {
  it('puts a dotted path into text and into an attribute', () => {
    const root = body('<p title="a {{ x.y }} c">one {{ x.y }} two {{ n }}</p>')
    expand(root, { x: { y: 'v' }, n: 3 }, { source: 'test' })
    expect(root.innerHTML).toBe('<p title="a v c">one v two 3</p>')
  })

  it('repeats nested sc-for: the buckets of Main give 30 columns and 134 cells', () => {
    const main = loadComponent('Main')
    const strip = main.document.querySelector('div[aria-hidden="true"][style*="height: 84px"]')
    if (strip === null) throw new Error('Main has no density strip')
    expand(strip, main.values, { source: 'Main' })
    expect(strip.querySelectorAll(':scope > div')).toHaveLength(30)
    expect(strip.querySelectorAll('span')).toHaveLength(134)
    expect(strip.querySelector('sc-for')).toBeNull()
  })

  it('keeps sc-if children only for a truthy value', () => {
    const falsy = body('<div><sc-if value="{{ v }}" hint-placeholder-val="{{ false }}"><b>x</b></sc-if></div>')
    expand(falsy, { v: '' }, { source: 'test' })
    expect(falsy.innerHTML).toBe('<div></div>')
    const missing = body('<div><sc-if value="{{ o.v }}"><b>x</b></sc-if></div>')
    expand(missing, { o: {} }, { source: 'test' })
    expect(missing.innerHTML).toBe('<div></div>')
    const truthy = body('<div><sc-if value="{{ v }}"><b>x</b></sc-if></div>')
    expand(truthy, { v: '2' }, { source: 'test' })
    expect(truthy.innerHTML).toBe('<div><b>x</b></div>')
  })

  it('inserts a value as text, never as markup', () => {
    const root = body('<p title="{{ v }}">{{ v }}</p>')
    expand(root, { v: '<b>x</b>' }, { source: 'test' })
    const p = root.querySelector('p')
    expect(p?.children).toHaveLength(0)
    expect(p?.textContent).toBe('<b>x</b>')
    expect(p?.getAttribute('title')).toBe('<b>x</b>')
    expect(p?.innerHTML).toBe('&lt;b&gt;x&lt;/b&gt;')
  })

  it('drops hint attributes', () => {
    const root = body('<div hint-size="1px,2px"><sc-for list="{{ xs }}" as="x" hint-placeholder-count="3"><i>{{ x }}</i></sc-for></div>')
    expand(root, { xs: ['a', 'b'] }, { source: 'test' })
    expect(root.innerHTML).toBe('<div><i>a</i><i>b</i></div>')
  })

  it('replaces dc-import with what the importer returns, given the attributes', () => {
    const root = body('<div><dc-import name="Part" active="{{ a }}" hint-size="100%,48px"></dc-import></div>')
    const calls: unknown[] = []
    expand(root, { a: 'events' }, {
      source: 'test',
      importer: (name, attributes, into) => {
        calls.push({ name, attributes })
        return [into.createElement('nav'), into.createTextNode('t')]
      },
    })
    expect(calls).toEqual([{ name: 'Part', attributes: { active: 'events' } }])
    expect(root.innerHTML).toBe('<div><nav></nav>t</div>')
  })

  it('rejects what the mockups do not use', () => {
    const cases: [string, Record<string, unknown>][] = [
      ['<p>{{ missing }}</p>', {}],
      ['<p>{{ o }}</p>', { o: { a: 1 } }],
      ['<p>{{ a + b }}</p>', { a: 1, b: 2 }],
      ['<sc-for list="{{ xs }}" as="x"></sc-for>', { xs: 'abc' }],
      ['<sc-for list="{{ xs }}" as="x" index="i"></sc-for>', { xs: [] }],
      ['<sc-if value="{{ v }}" else="x"></sc-if>', { v: true }],
      ['<sc-switch></sc-switch>', {}],
      ['<dc-import name="Topbar"></dc-import>', {}],
    ]
    for (const [markup, values] of cases) {
      expect(() => {
        expand(body(markup), values, { source: 'test' })
      }, markup).toThrow()
    }
  })
})
