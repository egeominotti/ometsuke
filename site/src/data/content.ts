import catalogRaw from '@/generated/catalog.json'
import docsRaw from '@/generated/docs.json'
import refRaw from '@/generated/reference.json'
import searchDocsRaw from '@/generated/search-docs.json'
import type { ApiEndpoint, McpToolItem } from '../../scripts/gen-api.ts'
import type { GraphItem, PolicyItem, StarterPackItem } from '../../scripts/gen-catalog.ts'
import type { RenderedDoc, SearchRecord } from '../../scripts/gen-docs.ts'
import type { NavSection } from '../../scripts/manifest.ts'

export type { ApiEndpoint, GraphItem, McpToolItem, NavSection, PolicyItem, RenderedDoc, SearchRecord, StarterPackItem }

export const SITE_NAV: NavSection[] = docsRaw.nav as NavSection[]
export const ALL_DOCS: RenderedDoc[] = docsRaw.docs as RenderedDoc[]
export const DOC_BY_SLUG = new Map<string, RenderedDoc>(ALL_DOCS.map((d) => [d.slug, d]))

export const ALL_POLICIES: PolicyItem[] = catalogRaw.policies as PolicyItem[]
export const STARTER_PACKS: StarterPackItem[] = catalogRaw.packs as StarterPackItem[]
export const ALL_GRAPHS: GraphItem[] = catalogRaw.graphs as GraphItem[]

export const API_VERSION: string = refRaw.api.version
export const ALL_ENDPOINTS: ApiEndpoint[] = refRaw.api.endpoints as ApiEndpoint[]
export const MCP_PREFACE: string = refRaw.mcp.preface
export const ALL_MCP_TOOLS: McpToolItem[] = refRaw.mcp.tools as McpToolItem[]

export const REPO_URL = 'https://github.com/egeominotti/ometsuke'

export function assetUrl(relPath: string): string {
  const base = import.meta.env.BASE_URL || '/'
  const cleanBase = base.endsWith('/') ? base : `${base}/`
  const cleanRel = relPath.replace(/^\/+/, '')
  return `${cleanBase}${cleanRel}`
}

export const UNIFIED_SEARCH: SearchRecord[] = [
  ...(searchDocsRaw as SearchRecord[]),
  ...ALL_POLICIES.map((p): SearchRecord => ({
    id: `pol:${p.id}`,
    kind: 'policy',
    title: p.name,
    subtitle: `${p.category} · ${p.title}`,
    route: `/reference/policies?id=${encodeURIComponent(p.id)}`,
    keywords: `${p.id} ${p.name} ${p.title} ${p.category} ${p.description} ${p.hooks.join(' ')}`.toLowerCase(),
  })),
  ...ALL_GRAPHS.map((g): SearchRecord => ({
    id: `grp:${g.id}`,
    kind: 'graph',
    title: g.title,
    subtitle: `${g.id} · ${g.mitreTechniques.join(', ') || 'CEL graph'}`,
    route: `/reference/graphs?id=${encodeURIComponent(g.id)}`,
    keywords: `${g.id} ${g.title} ${g.about} ${g.mitreTechniques.join(' ')} ${g.requiredPolicies.join(' ')}`.toLowerCase(),
  })),
  ...ALL_ENDPOINTS.map((e): SearchRecord => ({
    id: `api:${e.method}:${e.path}`,
    kind: 'api',
    title: `${e.method} ${e.path}`,
    subtitle: `${e.group} · ${e.summary || e.operationId}`,
    route: `/reference/api?q=${encodeURIComponent(e.path)}`,
    keywords: `${e.method} ${e.path} ${e.group} ${e.summary} ${e.operationId}`.toLowerCase(),
  })),
  ...ALL_MCP_TOOLS.map((t): SearchRecord => ({
    id: `mcp:${t.name}`,
    kind: 'mcp',
    title: t.name,
    subtitle: `${t.mode} · ${t.description}`,
    route: `/reference/mcp?tool=${encodeURIComponent(t.name)}`,
    keywords: `${t.name} ${t.category} ${t.mode} ${t.description}`.toLowerCase(),
  })),
]
