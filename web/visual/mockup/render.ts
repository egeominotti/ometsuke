/* A test-only renderer of the mockups' component format (plan Decision 6): the canvas runtime is
   not in the repository, so the reference images are rendered from the `.dc.html` files here. */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { runInNewContext } from 'node:vm'
import { JSDOM, type DOMWindow } from 'jsdom'
import { MOCKUPS, themedName, tokenValue, type Theme } from '../sources.ts'
import { expand, type Values } from './template.ts'

export interface RenderOptions {
  theme: Theme
  /** `@font-face` rules for the page's head; the files they name must be reachable from it. */
  fontFaces?: string
  /** Overrides the `data-props` defaults of the rendered component. */
  props?: Record<string, unknown>
}

export const LOGO_ROUTE = '/__mockup/logo/'

/** The two canvas assets, which are the logos of brand/ (the mockups' README). */
const BLOBS: Readonly<Record<string, string>> = {
  '/_blob/ed9324c8e8656dcf4f78001b7873542d': 'ometsuke-mark.svg',
  '/_blob/a56677c34d16946b19552f18bbb598a5': 'ometsuke-icon.svg',
}
export const LOGOS: readonly string[] = Object.values(BLOBS)

const NAME = /^[A-Za-z][A-Za-z0-9]*$/
const FONTS_LINK = 'https://fonts.googleapis.com/'

/** The page path of a canvas asset; any asset other than the two logos throws. */
export function logoPath(blob: string): string {
  const file = BLOBS[blob]
  if (file === undefined) throw new Error(`unknown canvas asset ${blob}: only the two logos of brand/ are mapped`)
  return LOGO_ROUTE + file
}

/** The base class of a component script: it only stores the props. */
class DCLogic {
  readonly props: Values
  constructor(props: Values) {
    this.props = props
  }
}

export interface Component {
  document: Document
  /** The children of `<x-dc>`, without `<helmet>`. */
  markup: Node[]
  /** The text of each `<style>` of `<helmet>`; its font link is dropped. */
  styles: string[]
  title: string
  values: Values
}

function propsOf(script: Element, overrides: Record<string, unknown>, file: string): Values {
  const declared = JSON.parse(script.getAttribute('data-props') ?? '{}') as Record<string, unknown>
  const props: Record<string, unknown> = {}
  for (const [key, spec] of Object.entries(declared)) {
    if (!key.startsWith('$')) props[key] = (spec as { default?: unknown }).default
  }
  for (const [key, value] of Object.entries(overrides)) {
    if (!Object.hasOwn(props, key)) throw new Error(`${file} has no prop ${key}`)
    props[key] = value
  }
  return Object.freeze(props)
}

function valuesOf(code: string, props: Values, file: string): Values {
  const made = runInNewContext(`${code}\n;Component`, { DCLogic }, { filename: file, timeout: 1000 }) as unknown
  if (typeof made !== 'function') throw new Error(`${file}: the script declares no class Component`)
  const component = new (made as new (props: Values) => { renderVals?: unknown })(props)
  if (!(component instanceof DCLogic) || typeof component.renderVals !== 'function') {
    throw new Error(`${file}: Component must extend DCLogic and have renderVals()`)
  }
  const values = (component.renderVals as () => unknown).call(component)
  if (typeof values !== 'object' || values === null) throw new Error(`${file}: renderVals() returned no object`)
  return values as Values
}

function one(doc: Document, selector: string, file: string): Element {
  const found = doc.querySelectorAll(selector)
  const first = found[0]
  if (found.length !== 1 || first === undefined) throw new Error(`${file} must hold one ${selector}`)
  return first
}

/** A source head holds its charset, its title and the runtime script, nothing that would style the page. */
function checkHead(doc: Document, file: string): void {
  for (const el of doc.head.children) {
    const allowed =
      (el.localName === 'meta' && el.hasAttribute('charset') && el.attributes.length === 1) ||
      el.localName === 'title' ||
      (el.localName === 'script' && el.getAttribute('src') === './support.js')
    if (!allowed) throw new Error(`${file}: <head> holds <${el.localName}>, which the renderer would drop`)
  }
}

/**
 * The rest of the page is `<x-dc>` and the component script: anything else in the body, a style on
 * the body, or an attribute on `<html>` other than `lang` would be lost or overwritten.
 */
function checkFrame(doc: Document, root: Element, script: Element, file: string): void {
  for (const { name } of doc.documentElement.attributes) {
    if (name !== 'lang') throw new Error(`${file}: <html> has the attribute ${name}, which the renderer would overwrite`)
  }
  if (doc.body.attributes.length > 0) throw new Error(`${file}: <body> has attributes, which the renderer would drop`)
  for (const node of doc.body.childNodes) {
    const kept = node === root || node === script || (node.nodeType === node.TEXT_NODE && (node.textContent ?? '').trim() === '')
    if (!kept) throw new Error(`${file}: <body> holds ${node.nodeName.toLowerCase()} beside <x-dc>, which the renderer would drop`)
  }
}

/** Reads a component from the text of its file: its markup, its head styles and the values of its script. */
export function parseComponent(text: string, file: string, overrides: Record<string, unknown> = {}, window?: DOMWindow): Component {
  const doc = new (window ?? new JSDOM('').window).DOMParser().parseFromString(text, 'text/html')
  checkHead(doc, file)
  const root = one(doc, 'x-dc', file)
  const script = one(doc, 'script[type="text/x-dc"]', file)
  checkFrame(doc, root, script, file)
  for (const s of doc.querySelectorAll('script')) {
    if (s !== script && s.getAttribute('src') !== './support.js') throw new Error(`${file} has another script`)
  }
  const styles: string[] = []
  const helmets = [...root.children].filter((el) => el.localName === 'helmet')
  if (helmets.length !== doc.querySelectorAll('helmet').length || helmets.length > 1) {
    throw new Error(`${file}: <helmet> must be a single child of <x-dc>`)
  }
  for (const el of helmets[0]?.children ?? []) {
    if (el.localName === 'style') styles.push(el.textContent)
    else if (el.localName !== 'link' || !(el.getAttribute('href') ?? '').startsWith(FONTS_LINK)) {
      throw new Error(`${file}: <helmet> holds <${el.localName}>`)
    }
  }
  return {
    document: doc,
    markup: [...root.childNodes].filter((n) => n !== helmets[0]),
    styles,
    title: doc.title,
    values: valuesOf(script.textContent, propsOf(script, overrides, file), file),
  }
}

/** Reads a mockup file by its component name. */
export function loadComponent(name: string, overrides: Record<string, unknown> = {}, window?: DOMWindow): Component {
  if (!NAME.test(name)) throw new Error(`"${name}" is not a component name`)
  const file = `${name}.dc.html`
  return parseComponent(readFileSync(join(MOCKUPS, file), 'utf8'), file, overrides, window)
}

interface Rendered {
  component: Component
  nodes: Node[]
}

/** A component with its template expanded and its imports replaced, resolving import names as written. */
function renderComponent(name: string, overrides: Record<string, unknown>, styles: string[], window: DOMWindow, stack: string[]): Rendered {
  if (stack.includes(name)) throw new Error(`import cycle: ${[...stack, name].join(' → ')}`)
  const component = loadComponent(name, overrides, window)
  styles.push(...component.styles)
  const holder = component.document.createDocumentFragment()
  holder.append(...component.markup)
  expand(holder, component.values, {
    source: `${name}.dc.html`,
    importer: (imported, attributes, into) =>
      renderComponent(imported, attributes, styles, window, [...stack, name]).nodes.map((n) => into.importNode(n, true)),
  })
  return { component, nodes: [...holder.childNodes] }
}

const BLOB = /\/_blob\/[^\s"'()]*/g

function mapBlobs(root: ParentNode): void {
  for (const el of root.querySelectorAll('*')) {
    for (const { name, value } of [...el.attributes]) {
      if (value.includes('/_blob/')) el.setAttribute(name, value.replace(BLOB, logoPath))
    }
  }
}

/** A complete HTML document for `<name>.dc.html`, or for `<name>Light.dc.html` when the theme is light. */
export function renderMockup(name: string, opts: RenderOptions): string {
  const file = themedName(name, opts.theme)
  const { window } = new JSDOM('')
  const styles: string[] = []
  const { component, nodes } = renderComponent(file, opts.props ?? {}, styles, window, [])
  const out = new window.DOMParser().parseFromString('<!doctype html><html><head></head><body></body></html>', 'text/html')
  for (const { name: key, value } of component.document.documentElement.attributes) {
    out.documentElement.setAttribute(key, value)
  }
  // As the interface's base.css does: native controls and the ground around a board match the theme.
  out.documentElement.setAttribute('style', `color-scheme: ${opts.theme}; background: ${tokenValue('bg', opts.theme)}`)
  const head = (tag: string, text?: string): Element => {
    const el = out.createElement(tag)
    if (text !== undefined) el.textContent = text
    out.head.append(el)
    return el
  }
  head('meta').setAttribute('charset', 'utf-8')
  head('title', component.title)
  if (opts.fontFaces) head('style', opts.fontFaces)
  head('style', [...new Set(styles)].join('\n').replace(BLOB, logoPath))
  out.body.append(...nodes.map((n) => out.importNode(n, true)))
  mapBlobs(out.body)
  const html = `<!doctype html>\n${out.documentElement.outerHTML}\n`
  if (html.includes('{{')) throw new Error(`${file}.dc.html: an expression is left where the renderer does not expand it`)
  return html
}
