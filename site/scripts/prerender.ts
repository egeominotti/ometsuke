import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { buildRouteJsonLd, OG_IMAGE_ALT } from './gen-seo.ts'
import { DOCS_MANIFEST } from './manifest.ts'

const siteDir = join(import.meta.dirname, '..')
const distDir = join(siteDir, 'dist')
const ssrDir = join(siteDir, 'dist-ssr')

const rawBase = process.env.VITE_BASE_PATH || '/'
const base = rawBase.endsWith('/') ? rawBase : `${rawBase}/`
const siteOrigin = (process.env.SITE_ORIGIN || 'https://ometsuke.dev').replace(/\/$/, '')
const unlockDocs = process.env.VITE_UNLOCK_DOCS === '1'
const ogImageUrl = `${siteOrigin}${base}og-card.png`
const buildDate = new Date().toISOString().slice(0, 10)

const template = readFileSync(join(distDir, 'index.html'), 'utf8')
const serverEntry = (await import(join(ssrDir, 'entry-server.js'))) as {
  render: (url: string, basename: string) => string
}

interface RouteMeta {
  route: string
  title: string
  description: string
}

function buildRoutes(): RouteMeta[] {
  if (!unlockDocs) {
    return [
      {
        route: '/',
        title: 'Ometsuke | Linux Security for Servers, IoT, and AI Agents',
        description:
          'Self-hosted Linux runtime security for servers, ARM64 IoT edge, and AI agents. Kernel Live, Firewall Live, Memory Forensics, Hub offloading, and zero auto-kill.',
      },
      {
        route: '/access',
        title: 'Technical Dossier Access | Ometsuke',
        description:
          'Request controlled access to Ometsuke technical documentation, formal verification artifacts, and self-hosted staging evaluation packages.',
      },
    ]
  }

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

  return [
    {
      route: '/',
      title: 'Ometsuke | Technical Documentation and Console',
      description: `Ometsuke technical portal with ${policyCount} policies, ${packCount} packs, ${graphCount} graphs, ${endpointCount} HTTP endpoints, and ${mcpTotal} MCP tools.`,
    },
    {
      route: '/playground',
      title: 'Interactive Console Sandbox | Ometsuke',
      description: 'Interactive fleet and governance sandbox.',
    },
    {
      route: '/reference/policies',
      title: `TracingPolicy Catalog (${policyCount}) | Ometsuke`,
      description: `Browse ${policyCount} monitor-first policies and ${packCount} starter packs.`,
    },
    {
      route: '/reference/graphs',
      title: `CEL Decision Graphs (${graphCount}) | Ometsuke`,
      description: `Inspect ${graphCount} versioned YAML decision graphs.`,
    },
    {
      route: '/reference/api',
      title: `HTTP API Reference (${endpointCount}) | Ometsuke`,
      description: `OpenAPI 3.0.3 reference (${endpointCount} endpoints).`,
    },
    {
      route: '/reference/mcp',
      title: `MCP Agent Tools (${mcpTotal}) | Ometsuke`,
      description: `${mcpReadOnly} read-only tools plus ${mcpProposal} proposal tools.`,
    },
    ...DOCS_MANIFEST.map((d) => ({
      route: `/docs/${d.slug}`,
      title: `${d.title} | Ometsuke Docs`,
      description: d.summary,
    })),
  ]
}

function escapeHtml(s: string): string {
  return s.replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

function rewritePublicRefs(html: string): string {
  const files = [
    'favicon.svg',
    'favicon-96.png',
    'favicon-48.png',
    'favicon.ico',
    'apple-touch-icon.png',
    'site.webmanifest',
    'theme-init.js',
  ]
  let out = html
  for (const f of files) {
    out = out.replaceAll(`href="./${f}"`, `href="${base}${f}"`).replaceAll(`src="./${f}"`, `src="${base}${f}"`)
  }
  return out
}

function renderDocument(opts: {
  route: string
  title: string
  description: string
  robots: string
  canonicalUrl: string | null
  jsonLd: string
}): string {
  const appHtml = serverEntry.render(opts.route, base)
  const safeTitle = escapeHtml(opts.title)
  const safeDesc = escapeHtml(opts.description)
  const safeImg = escapeHtml(ogImageUrl)
  const safeAlt = escapeHtml(OG_IMAGE_ALT)

  let page = rewritePublicRefs(template)
    .replace(
      '<div id="root"><!--app-html--></div>',
      `<div id="root" data-prerender-route="${escapeHtml(opts.route)}">${appHtml}</div>`,
    )
    .replace(/<title>[\s\S]*?<\/title>/, `<title>${safeTitle}</title>`)
    .replace(/<meta\s+name="robots"\s+content="[^"]*"\s*\/>/, `<meta name="robots" content="${escapeHtml(opts.robots)}" />`)
    .replace(/<meta\s+name="description"\s+content="[^"]*"\s*\/>/, `<meta name="description" content="${safeDesc}" />`)
    .replace(/<meta\s+property="og:title"\s+content="[^"]*"\s*\/>/, `<meta property="og:title" content="${safeTitle}" />`)
    .replace(/<meta\s+property="og:description"\s+content="[^"]*"\s*\/>/, `<meta property="og:description" content="${safeDesc}" />`)
    .replace(/<meta\s+property="og:image"\s+content="[^"]*"\s*\/>/, `<meta property="og:image" content="${safeImg}" />`)
    .replace(/<meta\s+property="og:image:alt"\s+content="[^"]*"\s*\/>/, `<meta property="og:image:alt" content="${safeAlt}" />`)
    .replace(/<meta\s+name="twitter:title"\s+content="[^"]*"\s*\/>/, `<meta name="twitter:title" content="${safeTitle}" />`)
    .replace(/<meta\s+name="twitter:description"\s+content="[^"]*"\s*\/>/, `<meta name="twitter:description" content="${safeDesc}" />`)
    .replace(/<meta\s+name="twitter:image"\s+content="[^"]*"\s*\/>/, `<meta name="twitter:image" content="${safeImg}" />`)
    .replace(/<meta\s+name="twitter:image:alt"\s+content="[^"]*"\s*\/>/, `<meta name="twitter:image:alt" content="${safeAlt}" />`)
    .replace('<!--json-ld-->', opts.jsonLd)

  if (opts.canonicalUrl) {
    const safeUrl = escapeHtml(opts.canonicalUrl)
    page = page
      .replace(/<meta\s+property="og:url"\s+content="[^"]*"\s*\/>/, `<meta property="og:url" content="${safeUrl}" />`)
      .replace(/<link\s+rel="canonical"\s+href="[^"]*"\s*\/>/, `<link rel="canonical" href="${safeUrl}" />`)
  } else {
    page = page
      .replace(/\s*<meta\s+property="og:url"\s+content="[^"]*"\s*\/>/, '')
      .replace(/\s*<link\s+rel="canonical"\s+href="[^"]*"\s*\/>/, '')
  }
  return page
}

const routes = buildRoutes()
for (const item of routes) {
  const canonicalUrl = `${siteOrigin}${base}${item.route === '/' ? '' : item.route.replace(/^\//, '')}`
  const page = renderDocument({
    route: item.route,
    title: item.title,
    description: item.description,
    robots: 'index, follow, max-image-preview:large, max-snippet:-1',
    canonicalUrl,
    jsonLd: buildRouteJsonLd({
      origin: siteOrigin,
      base,
      route: item.route,
      title: item.title,
      description: item.description,
    }),
  })

  if (item.route === '/') {
    writeFileSync(join(distDir, 'index.html'), page)
  } else {
    const outDir = join(distDir, item.route.replace(/^\/+/, ''))
    mkdirSync(outDir, { recursive: true })
    writeFileSync(join(outDir, 'index.html'), page)
  }
}

// Keep internal console screenshots out of the public build unless explicitly unlocked.
if (!unlockDocs) {
  rmSync(join(distDir, 'screenshots'), { recursive: true, force: true })
}

// Dedicated 404.html with noindex and no homepage canonical to prevent mixed signals.
const notFoundHtml = renderDocument({
  route: '/404',
  title: 'Page Not Found | Ometsuke',
  description: 'The requested page could not be found on ometsuke.dev.',
  robots: 'noindex, nofollow',
  canonicalUrl: null,
  jsonLd: '',
})
writeFileSync(join(distDir, '404.html'), notFoundHtml)
writeFileSync(join(distDir, '.nojekyll'), '')

const urls = routes
  .map((r) => {
    const loc = `${siteOrigin}${base}${r.route === '/' ? '' : r.route.replace(/^\//, '')}`
    return `  <url>\n    <loc>${loc}</loc>\n    <lastmod>${buildDate}</lastmod>\n  </url>`
  })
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
console.log(
  `Pre-rendered ${routes.length} static routes + 404.html into site/dist (mode=${unlockDocs ? 'unlocked' : 'public-locked'}, origin=${siteOrigin}, base=${base}).`,
)
