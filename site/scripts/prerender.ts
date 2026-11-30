import { copyFileSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { DOCS_MANIFEST } from './manifest.ts'

const siteDir = join(import.meta.dirname, '..')
const distDir = join(siteDir, 'dist')
const ssrDir = join(siteDir, 'dist-ssr')

const rawBase = process.env.VITE_BASE_PATH || '/'
const base = rawBase.endsWith('/') ? rawBase : `${rawBase}/`

const template = readFileSync(join(distDir, 'index.html'), 'utf8')
const catalog = JSON.parse(readFileSync(join(siteDir, 'src/generated/catalog.json'), 'utf8')) as {
  policies: unknown[]
  packs: unknown[]
  graphs: unknown[]
}
const reference = JSON.parse(readFileSync(join(siteDir, 'src/generated/reference.json'), 'utf8')) as {
  api: { endpoints: unknown[] }
  mcp: { tools: { mode: string }[] }
}
const policyCount = catalog.policies.length
const packCount = catalog.packs.length
const graphCount = catalog.graphs.length
const endpointCount = reference.api.endpoints.length
const mcpTotal = reference.mcp.tools.length
const mcpReadOnly = reference.mcp.tools.filter((t) => t.mode === 'read-only').length
const mcpProposal = reference.mcp.tools.filter((t) => t.mode === 'proposal').length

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
    title: 'Ometsuke — Ring 0 eBPF Security & Post-Quantum Fleet Control Plane',
    description: `Open enterprise console, Post-Quantum fleet control plane, Four-Eyes seals, and 6 TLA+ formal proofs for Cilium Tetragon — ${policyCount} policies, ${packCount} packs, ${graphCount} CEL graphs, ${endpointCount} HTTP endpoints, and ${mcpTotal} MCP tools.`,
  },
  {
    route: '/playground',
    title: 'Interactive Console Sandbox — Ometsuke',
    description:
      'Use Ometsuke interactively in the browser: Post-Quantum 3D Isometric Fleet Map, AI prompt-injection simulation, Ring 0 Kernel Live, and Human Seal audit chain.',
  },
  {
    route: '/reference/policies',
    title: `TracingPolicy Catalog (${policyCount}) — Ometsuke`,
    description: `Browse all ${policyCount} monitor-first Tetragon TracingPolicies and ${packCount} starter packs with raw validated YAML.`,
  },
  {
    route: '/reference/graphs',
    title: `CEL Decision Graphs (${graphCount}) — Ometsuke`,
    description: `Inspect all ${graphCount} versioned YAML decision graphs, bounded CEL expressions, and calibrated judge thresholds.`,
  },
  {
    route: '/reference/api',
    title: `HTTP API Reference (${endpointCount}) — Ometsuke`,
    description: `OpenAPI 3.1 HTTP reference (${endpointCount} endpoints) generated directly from api/openapi.yaml.`,
  },
  {
    route: '/reference/mcp',
    title: `MCP Agent Tools (${mcpTotal}) — Ometsuke`,
    description: `${mcpReadOnly} strictly read-only MCP inspection, fleet and DFIR tools plus ${mcpProposal} audited non-enforcing proposal tools.`,
  },
  ...DOCS_MANIFEST.map((d) => ({
    route: `/docs/${d.slug}`,
    title: `${d.title} — Ometsuke Docs`,
    description: d.summary,
  })),
]

const siteOrigin = (process.env.SITE_ORIGIN || 'https://ometsuke.dev').replace(/\/$/, '')

function escapeHtml(s: string): string {
  return s.replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

for (const item of routes) {
  const appHtml = serverEntry.render(item.route, base)
  const canonicalUrl = `${siteOrigin}${base}${item.route === '/' ? '' : item.route.replace(/^\//, '')}`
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
    .replace(
      /<meta\s+property="og:url"\s+content="[^"]*"\s*\/>/,
      `<meta property="og:url" content="${escapeHtml(canonicalUrl)}" />`,
    )
    .replace(
      /<link\s+rel="canonical"\s+href="[^"]*"\s*\/>/,
      `<link rel="canonical" href="${escapeHtml(canonicalUrl)}" />`,
    )
    .replace('href="./favicon.svg"', `href="${base}favicon.svg"`)
    .replace('src="./theme-init.js"', `src="${base}theme-init.js"`)

  if (item.route === '/') {
    writeFileSync(join(distDir, 'index.html'), page)
  } else {
    const outDir = join(distDir, item.route.replace(/^\/+/, ''))
    mkdirSync(outDir, { recursive: true })
    writeFileSync(join(outDir, 'index.html'), page)
  }
}

// SPA fallback, GitHub Pages Jekyll bypass, robots.txt, and sitemap.xml.
copyFileSync(join(distDir, 'index.html'), join(distDir, '404.html'))
writeFileSync(join(distDir, '.nojekyll'), '')

const urls = routes
  .map((r) => `  <url><loc>${siteOrigin}${base}${r.route === '/' ? '' : r.route.replace(/^\//, '')}</loc></url>`)
  .join('\n')
writeFileSync(
  join(distDir, 'sitemap.xml'),
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}\n</urlset>\n`,
)
writeFileSync(
  join(distDir, 'robots.txt'),
  `User-agent: *\nAllow: /\n\nSitemap: ${siteOrigin}${base}sitemap.xml\n`,
)

rmSync(ssrDir, { recursive: true, force: true })
console.log(`Pre-rendered ${routes.length} static routes into site/dist (origin=${siteOrigin}, base=${base}).`)
