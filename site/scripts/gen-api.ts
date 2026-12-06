import { mkdirSync, readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const root = join(import.meta.dirname, '../..')
const genDir = join(import.meta.dirname, '../src/generated')

export interface ApiParam {
  name: string
  in: string
  required: boolean
  type: string
  description: string
}

export interface ApiEndpoint {
  method: string
  path: string
  group: string
  operationId: string
  summary: string
  description: string
  mutating: boolean
  params: ApiParam[]
  responses: { status: string; description: string }[]
}

export interface McpToolItem {
  name: string
  constName: string
  description: string
  category: string
  mode: 'read-only' | 'proposal'
  args: { name: string; type: string; required: boolean }[]
}

function inferGroup(path: string, tags?: string[]): string {
  if (tags && tags.length > 0) return tags[0]
  const seg = path.replace(/^\/api\/v1\//, '').split('/')[0] || 'system'
  const labels: Record<string, string> = {
    entries: 'Ledger & Events',
    events: 'Ledger & Events',
    containers: 'Ledger & Events',
    'process-tree': 'Ledger & Events',
    cases: 'Cases & Decisions',
    decisions: 'Cases & Decisions',
    graphs: 'Decision Graphs',
    policies: 'Policies & Hardening',
    catalog: 'Curated Catalog',
    protection: 'Firewall & Protection',
    egress: 'Firewall & Protection',
    'kernel-live': 'Kernel Live',
    memory: 'Memory Forensics',
    forensics: 'Host DFIR & IOC',
    threats: 'Threat Signals & Timeline',
    alerts: 'Alerts & Routing',
    health: 'Health & Audit',
    audit: 'Health & Audit',
    settings: 'Settings & Budget',
    budget: 'Settings & Budget',
    assist: 'Contextual AI Help',
    fleet: 'Multi-Host Fleet',
    auth: 'Auth & RBAC',
    proposals: 'Agent Proposals',
  }
  return labels[seg] ?? seg.charAt(0).toUpperCase() + seg.slice(1)
}

function parseOpenApi(): { version: string; endpoints: ApiEndpoint[] } {
  const doc = Bun.YAML.parse(readFileSync(join(root, 'api/openapi.yaml'), 'utf8')) as {
    info?: { version?: string }
    paths?: Record<string, Record<string, Record<string, unknown>>>
    components?: { parameters?: Record<string, Record<string, unknown>> }
  }
  const compParams = doc.components?.parameters ?? {}
  const methods = new Set(['get', 'post', 'put', 'patch', 'delete'])
  const endpoints: ApiEndpoint[] = []

  for (const [path, item] of Object.entries(doc.paths ?? {})) {
    const sharedParams = Array.isArray(item.parameters) ? item.parameters : []
    for (const [method, rawOp] of Object.entries(item)) {
      if (!methods.has(method.toLowerCase())) continue
      const op = rawOp as {
        operationId?: string
        summary?: string
        description?: string
        tags?: string[]
        parameters?: Record<string, unknown>[]
        responses?: Record<string, { description?: string }>
      }
      const allParams = [...sharedParams, ...(op.parameters ?? [])].map((p) => {
        const ref = typeof p.$ref === 'string' ? p.$ref.split('/').pop() : undefined
        const resolved = (ref ? compParams[ref] : p) as {
          name?: string
          in?: string
          required?: boolean
          description?: string
          schema?: { type?: string }
        }
        return {
          name: resolved?.name ?? ref ?? 'param',
          in: resolved?.in ?? 'query',
          required: Boolean(resolved?.required),
          type: resolved?.schema?.type ?? 'string',
          description: (resolved?.description ?? '').trim(),
        }
      })
      const responses = Object.entries(op.responses ?? {}).map(([status, r]) => ({
        status,
        description: (r?.description ?? '').trim(),
      }))
      const upper = method.toUpperCase()
      endpoints.push({
        method: upper,
        path,
        group: inferGroup(path, op.tags),
        operationId: op.operationId ?? `${method}_${path}`,
        summary: (op.summary ?? '').trim(),
        description: (op.description ?? '').trim(),
        mutating: upper !== 'GET',
        params: allParams,
        responses,
      })
    }
  }
  endpoints.sort((a, b) => a.group.localeCompare(b.group) || a.path.localeCompare(b.path) || a.method.localeCompare(b.method))
  return { version: doc.info?.version ?? '0.1.0', endpoints }
}

function parseMcpTools(): { preface: string; tools: McpToolItem[] } {
  const protoSrc = readFileSync(join(root, 'internal/adapter/mcp/protocol/tools.go'), 'utf8')
  const prefaceMatch = /const Preface = "([^"]+)"/.exec(protoSrc)
  const preface = prefaceMatch ? prefaceMatch[1] : ''

  const constMap = new Map<string, string>()
  for (const m of protoSrc.matchAll(/^\s+(\w+)\s*=\s*"([^"]+)"/gm)) {
    constMap.set(m[1], m[2])
  }

  const mcpDir = join(root, 'internal/adapter/mcp')
  const structFields = new Map<string, { name: string; type: string; required: boolean }[]>()
  for (const file of readdirSync(mcpDir).filter((f) => f.startsWith('tools_') && f.endsWith('.go'))) {
    const src = readFileSync(join(mcpDir, file), 'utf8')
    for (const sm of src.matchAll(/type\s+(\w+)\s+struct\s*\{([\s\S]*?)\}/g)) {
      const fields: { name: string; type: string; required: boolean }[] = []
      for (const fm of sm[2].matchAll(/^\s+\w+\s+(\S+)\s+`json:"([^"]+)"`/gm)) {
        const [jsonName, ...opts] = fm[2].split(',')
        fields.push({
          name: jsonName,
          type: fm[1].replace(/^\*/, ''),
          required: !opts.includes('omitempty') && !fm[1].startsWith('*'),
        })
      }
      structFields.set(sm[1], fields)
    }
  }

  const categoryByFile: Record<string, string> = {
    'tools_ledger.go': 'Ledger & Process Tree',
    'tools_policies.go': 'Policies',
    'tools_cases.go': 'Cases',
    'tools_proposals.go': 'Audited Proposals',
    'tools_system.go': 'Health & Audit',
    'tools_forensics.go': 'Live Topologies, Memory & DFIR',
    'tools_enterprise.go': 'Audit Chain, Baseline Diff & FIM',
    'tools_fleet.go': 'Post-Quantum Multi-Node Fleet',
    'tools_governance.go': 'AI Guard, Four-Eyes & Compliance',
  }

  const tools: McpToolItem[] = []
  const regRe = /register(Proposal)?\(t,\s*protocol\.(\w+),\s*"([^"]+)",\s*([^,]+),/g
  for (const file of Object.keys(categoryByFile)) {
    const src = readFileSync(join(mcpDir, file), 'utf8')
    const schemaVarMap = new Map<string, string>()
    for (const vm of src.matchAll(/(\w+)\s*:=\s*schema\[(?:apitypes\.)?(\w+)\]\(\)/g)) {
      schemaVarMap.set(vm[1], vm[2])
    }
    for (const m of src.matchAll(regRe)) {
      const isProposal = Boolean(m[1])
      const constName = m[2]
      const name = constMap.get(constName) ?? constName
      const schemaExpr = m[4].trim()
      const inlineType = /schema\[(?:apitypes\.)?(\w+)\]\(\)/.exec(schemaExpr)?.[1]
      const structName = inlineType ?? schemaVarMap.get(schemaExpr) ?? 'noArgs'
      const args =
        structName === 'ListEntriesParams'
          ? [
              { name: 'kind', type: 'string[]', required: false },
              { name: 'min_severity', type: 'string', required: false },
              { name: 'node', type: 'string', required: false },
              { name: 'container', type: 'string', required: false },
              { name: 'policy', type: 'string', required: false },
              { name: 'before', type: 'string (cursor)', required: false },
              { name: 'limit', type: 'int (1..100)', required: false },
            ]
          : (structFields.get(structName) ?? [])
      tools.push({
        name,
        constName,
        description: m[3],
        category: categoryByFile[file],
        mode: isProposal ? 'proposal' : 'read-only',
        args,
      })
    }
  }
  return { preface, tools }
}

export function generateReference(): { endpoints: number; mcpTools: number; version: string } {
  const api = parseOpenApi()
  const mcp = parseMcpTools()
  mkdirSync(genDir, { recursive: true })
  writeFileSync(join(genDir, 'reference.json'), JSON.stringify({ api, mcp }, null, 2))
  return { endpoints: api.endpoints.length, mcpTools: mcp.tools.length, version: api.version }
}
