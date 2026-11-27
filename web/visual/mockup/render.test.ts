import { existsSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import { JSDOM } from 'jsdom'
import { describe, expect, it } from 'vitest'
import { BRAND, MOCKUPS, THEMES, boardFile, mockupNames } from '../sources.ts'
import { logoPath, parseComponent, renderMockup } from './render.ts'

function parse(html: string): Document {
  return new JSDOM(html).window.document
}

function sidebarItem(doc: Document, label: string): HTMLElement {
  const item = [...doc.querySelectorAll<HTMLElement>('nav[aria-label="Main"] a')].find(
    (a) => a.textContent.trim() === label,
  )
  if (item === undefined) throw new Error(`no sidebar item ${label}`)
  return item
}

describe('renderMockup', () => {
  it('renders Main with its top bar and its sidebar, Overview marked', () => {
    const doc = parse(renderMockup('Main', { theme: 'dark' }))
    expect(doc.querySelector('h1')?.textContent).toBe('Overview')
    expect(doc.querySelector('header')?.textContent).toContain('lab-vm-01')
    expect(sidebarItem(doc, 'Overview').style.fontWeight).toBe('600')
    expect(sidebarItem(doc, 'Events').style.fontWeight).toBe('400')
    expect(doc.title).toBe('Overview')
  })

  it('places one AI help button in the shared and first-run headers in both themes', () => {
    for (const theme of THEMES) {
      for (const name of ['Topbar', 'FirstRun']) {
        const header = parse(renderMockup(name, { theme })).querySelector('header')
        expect([...(header?.querySelectorAll('button') ?? [])].map((button) => button.textContent)).toEqual(
          name === 'Topbar' ? ['AI help', 'Operator'] : ['AI help'],
        )
      }
    }
  })

  it('keeps Model usage in the System group and marks it on its own screen', () => {
    for (const theme of THEMES) {
      const doc = parse(renderMockup('ModelUsage', { theme }))
      expect(sidebarItem(doc, 'Model usage').style.fontWeight).toBe('600')
      expect(doc.querySelector('table[aria-label="Recent calls"]')).toBeTruthy()
    }
  })

  it('marks Events on the Events screen instead', () => {
    const doc = parse(renderMockup('Events', { theme: 'dark' }))
    expect(sidebarItem(doc, 'Events').style.fontWeight).toBe('600')
    expect(sidebarItem(doc, 'Overview').style.fontWeight).toBe('400')
  })

  it('renders every file on disk with nothing of the component format left', () => {
    const files = readdirSync(MOCKUPS).filter((f) => f.endsWith('.dc.html'))
    const names = mockupNames()
    expect(names).toHaveLength(25)
    expect(names.flatMap((n) => THEMES.map((t) => boardFile(n, t))).sort()).toEqual(files.sort())
    for (const name of names) {
      for (const theme of THEMES) {
        const html = renderMockup(name, { theme })
        for (const left of ['<sc-for', '<sc-if', '<dc-import', '<helmet', '<x-dc', '{{', 'fonts.googleapis.com', '/_blob/', 'support.js', 'text/x-dc']) {
          expect(html, `${name} ${theme}: ${left}`).not.toContain(left)
        }
      }
    }
  })

  it('points the top bar at the mark and the first run at the icon', () => {
    const top = parse(renderMockup('Topbar', { theme: 'dark' })).querySelector('img')
    expect(top?.getAttribute('src')).toBe('/__mockup/logo/ometsuke-mark.svg')
    const first = parse(renderMockup('FirstRun', { theme: 'light' })).querySelector('img')
    expect(first?.getAttribute('src')).toBe('/__mockup/logo/ometsuke-icon.svg')
    expect(existsSync(join(BRAND, 'ometsuke-mark.svg'))).toBe(true)
    expect(existsSync(join(BRAND, 'ometsuke-icon.svg'))).toBe(true)
  })

  it('maps only the two known blobs', () => {
    expect(logoPath('/_blob/ed9324c8e8656dcf4f78001b7873542d')).toBe('/__mockup/logo/ometsuke-mark.svg')
    expect(logoPath('/_blob/a56677c34d16946b19552f18bbb598a5')).toBe('/__mockup/logo/ometsuke-icon.svg')
    expect(() => logoPath('/_blob/00000000000000000000000000000000')).toThrow(/_blob/)
  })

  it('adds the font faces, the colour scheme and the ground of the theme', () => {
    const faces = "@font-face{font-family:'Jost';src:url(/assets/jost.woff2)}"
    const dark = parse(renderMockup('Main', { theme: 'dark', fontFaces: faces }))
    expect(dark.head.innerHTML).toContain(faces)
    expect(dark.documentElement.getAttribute('style')).toBe('color-scheme: dark; background: #151619')
    expect(dark.head.querySelector('link')).toBeNull()
    expect(dark.head.querySelector('script')).toBeNull()
    expect(dark.head.textContent).toContain('a{color:#8db9f7}')
    const light = parse(renderMockup('Main', { theme: 'light' }))
    expect(light.documentElement.getAttribute('style')).toBe('color-scheme: light; background: #f4f4f2')
    expect(light.title).toBe('Overview, light')
  })

  it('refuses a source head that would style the page', () => {
    const file = (head: string): string =>
      `<!doctype html><html><head><meta charset="utf-8"><title>T</title>${head}</head><body><x-dc><p>x</p></x-dc>` +
      '<script type="text/x-dc" data-props="{}">class Component extends DCLogic { renderVals() { return {} } }</script></body></html>'
    expect(parseComponent(file('<script src="./support.js"></script>'), 'T.dc.html').title).toBe('T')
    expect(() => parseComponent(file('<style>p{color:red}</style>'), 'T.dc.html')).toThrow(/<head> holds <style>/)
    expect(() => parseComponent(file('<link rel="stylesheet" href="x.css">'), 'T.dc.html')).toThrow(/<head> holds <link>/)
    expect(() => parseComponent(file('<meta name="viewport" content="width=1">'), 'T.dc.html')).toThrow(/<head> holds <meta>/)
  })

  it('refuses anything beside <x-dc> and the script in the body, and attributes that would be lost', () => {
    const script = '<script type="text/x-dc" data-props="{}">class Component extends DCLogic { renderVals() { return {} } }</script>'
    const page = (html: string, body: string, before = '', after = ''): string =>
      `<!doctype html><html${html}><head><meta charset="utf-8"><title>T</title></head><body${body}>${before}\n<x-dc><p>x</p></x-dc>\n${after}${script}\n</body></html>`
    expect(parseComponent(page(' lang="en"', ''), 'T.dc.html').title).toBe('T')
    const refused: [string, RegExp][] = [
      [page('', '', '<style>p{color:red}</style>'), /<body> holds style/],
      [page('', '', '', '<link rel="stylesheet" href="x.css">'), /<body> holds link/],
      [page('', '', '', '<div style="height:40px">extra</div>'), /<body> holds div/],
      [page('', '', 'stray text'), /<body> holds #text/],
      [page('', ' style="margin:8px"'), /<body> has attributes/],
      [page(' style="font-size:20px"', ''), /<html> has the attribute style/],
    ]
    for (const [text, error] of refused) expect(() => parseComponent(text, 'T.dc.html')).toThrow(error)
  })

  it('passes props to the root component and rejects unknown ones', () => {
    const quiet = parse(renderMockup('Topbar', { theme: 'dark' }))
    expect(quiet.body.textContent).not.toContain('in the last minute')
    const lost = parse(renderMockup('Topbar', { theme: 'dark', props: { lost: 3 } }))
    expect(lost.body.textContent).toContain('3 in the last minute')
    expect(() => renderMockup('Topbar', { theme: 'dark', props: { lots: 3 } })).toThrow(/lots/)
    expect(() => renderMockup('MainLight', { theme: 'light' })).toThrow()
  })
})
