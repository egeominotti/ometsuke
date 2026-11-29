import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { DOCS_MANIFEST } from './manifest.ts'

const siteDir = join(import.meta.dirname, '..')
const distDir = join(siteDir, 'dist')
const ssrDir = join(siteDir, 'dist-ssr')

const rawBase = process.env.VITE_BASE_PATH || '/'
const base = rawBase.endsWith('/') ? rawBase : `${rawBase}/`

const template = readFileSync(join(distDir, 'index.html'), 'utf8')
const serverEntry = (await import(join(ssrDir, 'entry-server.js'))) as {
  render: (url: string, basename: string) => string
}

interface RouteMeta {
  route: string
  title: string
  description: string
}

const routes: RouteMeta[] = [
  {
    route: '/',
    title: 'Ometsuke — eBPF Runtime Security Documentation',
    description:
      'Open web console, CEL decision engine, Post-Quantum multi-node fleet hub, and read-only DFIR workbench for Cilium Tetragon with 108 policies, 17 decision graphs, OpenAPI HTTP reference, and 23 MCP tools.',
  },
  {
    route: '/playground',
    title: 'Interactive Console Sandbox — Ometsuke Docs',
    description:
      'Use Ometsuke interactively in the browser: Post-Quantum 3D Isometric Fleet Map, AI prompt-injection simulation, Ring 0 Kernel Live, and Human Seal audit chain.',
  },
  {
    route: '/reference/policies',
    title: 'TracingPolicy Catalog (108) — Ometsuke Docs',
    description: 'Browse all 108 monitor-first Tetragon TracingPolicies and 6 starter packs with raw validated YAML.',
  },
  {
    route: '/reference/graphs',
    title: 'CEL Decision Graphs (17) — Ometsuke Docs',
    description: 'Inspect versioned YAML decision graphs, bounded CEL expressions, and judge thresholds.',
  },
  {
    route: '/reference/api',
    title: 'HTTP API Reference — Ometsuke Docs',
    description: 'OpenAPI 3.1 HTTP reference generated directly from api/openapi.yaml.',
  },
  {
    route: '/reference/mcp',
    title: 'MCP Agent Tools (23) — Ometsuke Docs',
    description: '21 strictly read-only MCP inspection, fleet and DFIR tools plus 2 audited non-enforcing proposal tools.',
  },
  ...DOCS_MANIFEST.map((d) => ({
    route: `/docs/${d.slug}`,
    title: `${d.title} — Ometsuke Docs`,
    description: d.summary,
  })),
]

function escapeHtml(s: string): string {
  return s.replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

for (const item of routes) {
  const appHtml = serverEntry.render(item.route, base)
  let page = template
    .replace('<div id="root"><!--app-html--></div>', `<div id="root" data-prerender-route="${escapeHtml(item.route)}">${appHtml}</div>`)
    .replace(/<title>[\s\S]*?<\/title>/, `<title>${escapeHtml(item.title)}</title>`)
    .replace(
      /<meta\s+name="description"\s+content="[^"]*"\s*\/>/,
      `<meta name="description" content="${escapeHtml(item.description)}" />`,
    )
    .replace(
      /<meta\s+property="og:title"\s+content="[^"]*"\s*\/>/,
      `<meta property="og:title" content="${escapeHtml(item.title)}" />`,
    )
    .replace(
      /<meta\s+property="og:description"\s+content="[^"]*"\s*\/>/,
      `<meta property="og:description" content="${escapeHtml(item.description)}" />`,
    )
    .replace('href="./favicon.svg"', `href="${base}favicon.svg"`)

  if (item.route === '/') {
    writeFileSync(join(distDir, 'index.html'), page)
  } else {
    const outDir = join(distDir, item.route.replace(/^\/+/, ''))
    mkdirSync(outDir, { recursive: true })
    writeFileSync(join(outDir, 'index.html'), page)
  }
}

// GitHub Pages SPA fallback & Jekyll bypass + sitemap.
copyFileSync(join(distDir, 'index.html'), join(distDir, '404.html'))
writeFileSync(join(distDir, '.nojekyll'), '')

const siteOrigin = (process.env.SITE_ORIGIN || 'https://egeominotti.github.io').replace(/\/$/, '')
const urls = routes
  .map((r) => `  <url><loc>${siteOrigin}${base}${r.route === '/' ? '' : r.route.replace(/^\//, '') + '/'}</loc></url>`)
  .join('\n')
writeFileSync(
  join(distDir, 'sitemap.xml'),
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`,
)

rmSync(ssrDir, { recursive: true, force: true })
console.log(`Pre-rendered ${routes.length} static GitHub Pages routes into site/dist (base=${base}).`)
