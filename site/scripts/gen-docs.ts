import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, posix } from 'node:path'
import { Marked, type Tokens } from 'marked'
import { createHighlighter, type Highlighter } from 'shiki'
import { buildNavSections, DOCS_MANIFEST, type SectionIconKey } from './manifest.ts'

const root = join(import.meta.dirname, '../..')
const genDir = join(import.meta.dirname, '../src/generated')

export interface TocHeading {
  id: string
  text: string
  depth: 2 | 3
}

export interface RenderedDoc {
  slug: string
  title: string
  summary: string
  source: string
  section: string
  icon: SectionIconKey
  badge?: string
  readMinutes: number
  headings: TocHeading[]
  screenshots?: { base: string; caption: string }[]
  html: string
}

export interface SearchRecord {
  id: string
  kind: 'doc' | 'heading' | 'policy' | 'graph' | 'api' | 'mcp'
  title: string
  subtitle: string
  route: string
  keywords: string
}

const SUPPORTED_LANGS = [
  'bash',
  'sh',
  'yaml',
  'json',
  'go',
  'ts',
  'tsx',
  'js',
  'sql',
  'ini',
  'toml',
  'http',
  'dockerfile',
  'markdown',
  'text',
] as const

const LANG_ALIAS: Record<string, string> = {
  shell: 'bash',
  zsh: 'bash',
  console: 'bash',
  yml: 'yaml',
  golang: 'go',
  typescript: 'ts',
  javascript: 'js',
  systemd: 'ini',
  conf: 'ini',
  txt: 'text',
  '': 'text',
}

function slugify(raw: string): string {
  // Match GitHub heading anchor slugification (strip punctuation, keep spaces -> single hyphens).
  return raw
    .toLowerCase()
    .replace(/<[^>]+>/g, '')
    .replace(/&[a-z#0-9]+;/g, '')
    .replace(/[^a-z0-9\s-]/g, '')
    .trim()
    .replace(/[\s-]+/g, '-')
}

function escapeAttr(s: string): string {
  return s
    .replaceAll('&', '&amp;')
    .replaceAll('"', '&quot;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
}

function buildSourceLookup(): Map<string, string> {
  const m = new Map<string, string>()
  for (const d of DOCS_MANIFEST) m.set(d.source, `/docs/${d.slug}`)
  m.set('docs/README.md', '/docs/installation')
  m.set('README.md', '/')
  return m
}

function resolveDocHref(
  href: string,
  currentSource: string,
  lookup: Map<string, string>,
): { url: string; external: boolean; staticRef?: boolean } {
  if (!href || href.startsWith('#')) return { url: href, external: false }
  if (/^https?:\/\//i.test(href) || href.startsWith('mailto:')) return { url: href, external: true }

  const [pathPart, hashPart] = href.split('#')
  const hash = hashPart ? `#${hashPart}` : ''
  const baseDir = posix.dirname(currentSource)
  const resolved = posix.normalize(baseDir === '.' ? pathPart : posix.join(baseDir, pathPart))

  const mapped = lookup.get(resolved)
  if (mapped) return { url: `${mapped}${hash}`, external: false }

  if (resolved.startsWith('policies/') && resolved.endsWith('.yaml')) {
    const pid = posix.basename(resolved, '.yaml')
    return { url: `/reference/policies?id=${encodeURIComponent(pid)}`, external: false }
  }
  if (resolved.startsWith('graphs/catalog/') && resolved.endsWith('.yaml')) {
    const gid = posix.basename(resolved, '.yaml')
    return { url: `/reference/graphs?id=${encodeURIComponent(gid)}`, external: false }
  }
  return { url: resolved, external: false, staticRef: true }
}

function decodeEntities(s: string): string {
  return s
    .replaceAll('&amp;', '&')
    .replaceAll('&lt;', '<')
    .replaceAll('&gt;', '>')
    .replaceAll('&quot;', '"')
    .replaceAll('&#39;', "'")
}

function renderDocMarkdown(
  rawMd: string,
  sourcePath: string,
  hl: Highlighter,
  lookup: Map<string, string>,
): { html: string; headings: TocHeading[]; plainText: string } {
  // Strip top-level H1 because DocPage renders the structured Ometsuke PageHeader.
  const bodyMd = rawMd.replace(/^\s*#\s+[^\n]+\n+/, '')
  const headings: TocHeading[] = []
  const usedIds = new Map<string, number>()
  let codeBlockIdx = 0
  let tableIdx = 0

  const marked = new Marked({ gfm: true, breaks: false })
  marked.use({
    renderer: {
      heading({ tokens, depth }: Tokens.Heading): string {
        const inner = this.parser.parseInline(tokens)
        const text = decodeEntities(inner.replace(/<[^>]+>/g, '').trim())
        const base = slugify(text) || 'section'
        const seen = usedIds.get(base) ?? 0
        usedIds.set(base, seen + 1)
        const id = seen === 0 ? base : `${base}-${seen}`
        if (depth === 2 || depth === 3) {
          headings.push({ id, text, depth })
        }
        return `<h${depth} id="${id}" class="om-h${depth}"><a class="om-anchor" href="#${id}" aria-label="Link to ${escapeAttr(text)}">#</a>${inner}</h${depth}>\n`
      },
      code({ text, lang }: Tokens.Code): string {
        const rawLang = (lang ?? '').trim().toLowerCase().split(/\s+/)[0] ?? ''
        if (rawLang === 'mermaid') {
          const encoded = Buffer.from(text, 'utf8').toString('base64')
          return `<div class="om-mermaid" data-graph="${encoded}"><pre class="om-mermaid-fallback">${escapeAttr(text)}</pre></div>\n`
        }
        const normLang = LANG_ALIAS[rawLang] ?? (SUPPORTED_LANGS.includes(rawLang as (typeof SUPPORTED_LANGS)[number]) ? rawLang : 'text')
        const label = rawLang || 'text'
        const highlighted = hl.codeToHtml(text, {
          lang: normLang,
          themes: { dark: 'github-dark-default', light: 'github-light-default' },
          defaultColor: false,
        })
        const encodedCopy = Buffer.from(text, 'utf8').toString('base64')
        codeBlockIdx += 1
        return [
          `<div class="om-codewell">`,
          `<div class="om-codewell-bar"><span class="om-codewell-lang">${escapeAttr(label)}</span>`,
          `<button type="button" class="om-copy-btn" data-copy-b64="${encodedCopy}">Copy</button></div>`,
          `<div class="om-codewell-body" tabindex="0" role="region" aria-label="${escapeAttr(label)} code block ${codeBlockIdx}">${highlighted}</div>`,
          `</div>\n`,
        ].join('')
      },
      blockquote({ tokens }: Tokens.Blockquote): string {
        const body = this.parser.parse(tokens)
        const alertRe = /^<p>\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*(?:<br\s*\/?>|\n)?/i
        const m = alertRe.exec(body.trim())
        if (m) {
          const kind = m[1].toUpperCase()
          const tone =
            kind === 'CAUTION' ? 'danger' : kind === 'WARNING' ? 'warning' : kind === 'TIP' ? 'success' : 'info'
          const cleaned = body.trim().replace(alertRe, '<p>')
          return `<aside class="om-notice om-notice--${tone}" role="note"><div class="om-notice-label">${kind}</div><div class="om-notice-body">${cleaned}</div></aside>\n`
        }
        return `<blockquote class="om-quote">${body}</blockquote>\n`
      },
      link({ href, title, tokens }: Tokens.Link): string {
        const text = this.parser.parseInline(tokens)
        const { url, external, staticRef } = resolveDocHref(href, sourcePath, lookup)
        if (staticRef) {
          return text
        }
        const titleAttr = title ? ` title="${escapeAttr(title)}"` : ''
        if (external) {
          return `<a href="${escapeAttr(url)}"${titleAttr} target="_blank" rel="noopener noreferrer" class="om-ext-link">${text}</a>`
        }
        const rawBase = (process.env.VITE_BASE_PATH || '/').replace(/\/+$/, '')
        const prefixed = url.startsWith('/') && rawBase ? `${rawBase}${url}` : url
        return `<a href="${escapeAttr(prefixed)}"${titleAttr} data-doc-link="true" data-doc-route="${escapeAttr(url)}">${text}</a>`
      },
      image({ href, text }: Tokens.Image): string {
        const shotMatch = /(?:^|\/)screenshots\/([a-z0-9-]+)-(dark|light)\.png$/i.exec(href)
        if (shotMatch) {
          const base = shotMatch[1]
          return `<figure class="om-shot" data-shot-base="${escapeAttr(base)}" data-shot-alt="${escapeAttr(text)}"></figure>`
        }
        return `<figure class="om-figure"><img src="${escapeAttr(href)}" alt="${escapeAttr(text)}" loading="lazy" /><figcaption>${escapeAttr(text)}</figcaption></figure>`
      },
      table(token: Tokens.Table): string {
        const head = `<thead><tr>${token.header.map((c) => `<th>${this.parser.parseInline(c.tokens)}</th>`).join('')}</tr></thead>`
        const rows = token.rows
          .map((row) => `<tr>${row.map((c) => `<td>${this.parser.parseInline(c.tokens)}</td>`).join('')}</tr>`)
          .join('')
        return `<div class="om-table-wrap" tabindex="0" role="region" aria-label="Reference table ${++tableIdx}"><table>${head}<tbody>${rows}</tbody></table></div>\n`
      },
    },
  })

  const html = marked.parse(bodyMd, { async: false }) as string
  const plainText = bodyMd
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/[#*_`>|[\]()-]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  return { html, headings, plainText }
}

export async function generateDocs(): Promise<{ docs: number; searchEntries: number }> {
  const hl = await createHighlighter({
    themes: ['github-dark-default', 'github-light-default'],
    langs: [...SUPPORTED_LANGS],
  })
  const lookup = buildSourceLookup()
  const rendered: RenderedDoc[] = []
  const search: SearchRecord[] = []

  for (const entry of DOCS_MANIFEST) {
    const raw = readFileSync(join(root, entry.source), 'utf8')
    const { html, headings, plainText } = renderDocMarkdown(raw, entry.source, hl, lookup)
    const words = plainText.split(/\s+/).filter(Boolean).length
    const readMinutes = Math.max(1, Math.round(words / 220))
    rendered.push({ ...entry, readMinutes, headings, html })

    search.push({
      id: `doc:${entry.slug}`,
      kind: 'doc',
      title: entry.title,
      subtitle: `${entry.section} · ${entry.summary}`,
      route: `/docs/${entry.slug}`,
      keywords: `${entry.title} ${entry.summary} ${entry.section} ${plainText.slice(0, 1200)}`.toLowerCase(),
    })
    for (const h of headings) {
      search.push({
        id: `h:${entry.slug}#${h.id}`,
        kind: 'heading',
        title: h.text,
        subtitle: `${entry.title} (${entry.section})`,
        route: `/docs/${entry.slug}#${h.id}`,
        keywords: `${h.text} ${entry.title} ${entry.section}`.toLowerCase(),
      })
    }
  }

  hl.dispose()
  const nav = buildNavSections()
  mkdirSync(genDir, { recursive: true })
  writeFileSync(join(genDir, 'docs.json'), JSON.stringify({ nav, docs: rendered }, null, 2))
  writeFileSync(join(genDir, 'search-docs.json'), JSON.stringify(search, null, 2))
  return { docs: rendered.length, searchEntries: search.length }
}
