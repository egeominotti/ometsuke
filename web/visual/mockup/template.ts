/* The template part of the canvas component format, as far as the mockups use it (their README,
   "How to read a file"): `{{ a.b }}` in text and attributes, `<sc-for>`, `<sc-if>`, `<dc-import>`
   and `hint-…` attributes. Anything else of the format is refused, so a mockup that starts using
   it fails here instead of rendering a reference that differs from the canvas. */

export type Values = Readonly<Record<string, unknown>>

/** Renders `<dc-import name=…>` into nodes of `into`, given the import's other attributes. */
export type Importer = (name: string, attributes: Readonly<Record<string, string>>, into: Document) => Node[]

export interface ExpandOptions {
  /** Named in errors. */
  source: string
  importer?: Importer
}

const EXPRESSION = /\{\{([^}]*)\}\}/g
const PATH = /^[A-Za-z_$][\w$]*(?:\.[A-Za-z_$][\w$]*)*$/
const NAME = /^[A-Za-z_$][\w$]*$/
const DIRECTIVES: Readonly<Record<string, readonly string[]>> = {
  'sc-for': ['list', 'as'],
  'sc-if': ['value'],
}

interface Context {
  scope: Values
  options: ExpandOptions
}

function fail(context: Context, message: string): never {
  throw new Error(`${context.options.source}: ${message}`)
}

/** The value at a dotted path, or undefined when a step is missing. Own properties only. */
function lookup(context: Context, expression: string): unknown {
  const path = expression.trim()
  if (!PATH.test(path)) fail(context, `{{${expression}}} is not a dotted path`)
  let value: unknown = context.scope
  for (const step of path.split('.')) {
    if (typeof value !== 'object' || value === null || !Object.hasOwn(value, step)) return undefined
    value = (value as Record<string, unknown>)[step]
  }
  return value
}

/** The whole of an attribute that must be one expression, as a value of any type. */
function single(context: Context, element: Element, attribute: string): unknown {
  const raw = element.getAttribute(attribute) ?? ''
  const match = /^\{\{([^}]*)\}\}$/.exec(raw.trim())
  if (match === null) fail(context, `<${element.localName} ${attribute}="${raw}"> must be one {{ path }}`)
  return lookup(context, match[1] ?? '')
}

/** A text or an attribute with its expressions replaced by their values, as text. */
function interpolate(context: Context, text: string): string {
  return text.replace(EXPRESSION, (whole, expression: string) => {
    const value = lookup(context, expression)
    if (typeof value === 'string') return value
    if (typeof value === 'number' || typeof value === 'boolean') return String(value)
    return fail(context, `${whole} is ${value === undefined ? 'missing' : 'not text'}`)
  })
}

function checkAttributes(context: Context, element: Element, allowed: readonly string[]): void {
  for (const { name } of element.attributes) {
    if (!allowed.includes(name) && !name.startsWith('hint-')) {
      fail(context, `<${element.localName}> does not take the attribute ${name}`)
    }
  }
}

function replace(element: Element, nodes: Node[]): void {
  for (const node of nodes) element.before(node)
  element.remove()
}

function expandChildren(parent: ParentNode, context: Context): void {
  for (const child of [...parent.childNodes]) expandNode(child, context)
}

/** The expanded copies of a directive's children for one scope. */
function instantiate(element: Element, context: Context): Node[] {
  const holder = element.ownerDocument.createDocumentFragment()
  for (const child of element.childNodes) holder.append(child.cloneNode(true))
  expandChildren(holder, context)
  return [...holder.childNodes]
}

function expandFor(element: Element, context: Context): void {
  checkAttributes(context, element, DIRECTIVES['sc-for'] ?? [])
  const list = single(context, element, 'list')
  const as = element.getAttribute('as') ?? ''
  if (!Array.isArray(list)) fail(context, `sc-for list="${element.getAttribute('list') ?? ''}" is not a list`)
  if (!NAME.test(as)) fail(context, `sc-for as="${as}" is not a name`)
  const nodes = (list as unknown[]).flatMap((item) =>
    instantiate(element, { ...context, scope: { ...context.scope, [as]: item } }),
  )
  replace(element, nodes)
}

function expandIf(element: Element, context: Context): void {
  checkAttributes(context, element, DIRECTIVES['sc-if'] ?? [])
  replace(element, single(context, element, 'value') ? instantiate(element, context) : [])
}

function expandImport(element: Element, context: Context): void {
  const { importer } = context.options
  if (importer === undefined) fail(context, '<dc-import> needs an importer')
  const name = element.getAttribute('name') ?? ''
  if (!NAME.test(name)) fail(context, `<dc-import name="${name}"> is not a component name`)
  if (element.childNodes.length > 0) fail(context, `<dc-import name="${name}"> has children`)
  const attributes: Record<string, string> = {}
  for (const { name: key, value } of element.attributes) {
    if (key !== 'name' && !key.startsWith('hint-')) attributes[key] = interpolate(context, value)
  }
  replace(element, importer(name, attributes, element.ownerDocument))
}

function expandElement(element: Element, context: Context): void {
  const tag = element.localName
  if (tag === 'sc-for') return expandFor(element, context)
  if (tag === 'sc-if') return expandIf(element, context)
  if (tag === 'dc-import') return expandImport(element, context)
  if (/^(?:sc|dc|x)-/.test(tag)) fail(context, `<${tag}> is not supported`)
  for (const { name, value } of [...element.attributes]) {
    if (name.startsWith('hint-')) element.removeAttribute(name)
    else if (value.includes('{{')) element.setAttribute(name, interpolate(context, value))
  }
  expandChildren(element, context)
}

function expandNode(node: Node, context: Context): void {
  if (node.nodeType === node.ELEMENT_NODE) expandElement(node as Element, context)
  else if (node.nodeType === node.TEXT_NODE) {
    const text = node as Text
    if (text.data.includes('{{')) text.data = interpolate(context, text.data)
  }
}

/** Expands the component markup under `root` in place, with `values` as the scope. */
export function expand(root: ParentNode, values: Values, options: ExpandOptions): void {
  expandChildren(root, { scope: values, options })
}
