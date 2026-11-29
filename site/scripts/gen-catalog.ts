import { mkdirSync, readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const root = join(import.meta.dirname, '../..')
const genDir = join(import.meta.dirname, '../src/generated')

export interface PolicyItem {
  id: string
  name: string
  title: string
  category: string
  description: string
  mode: string
  hooks: string[]
  hookKind: 'kprobe' | 'lsmhook' | 'tracepoint' | 'mixed'
  yaml: string
}

export interface StarterPackItem {
  id: string
  title: string
  category: string
  summary: string
  policyIds: string[]
}

export interface GraphStepItem {
  id: string
  kind: string
  ask: string
  expr?: string
  proposition?: string
  noAt?: number
  yesAt?: number
  propose?: string
  yes?: string
  no?: string
  uncertain?: string
}

export interface GraphItem {
  id: string
  title: string
  about: string
  revision: number
  embedded: boolean
  judge: string
  enterWhen: string
  settle: string
  start: string
  requiredPolicies: string[]
  mitreTechniques: string[]
  steps: GraphStepItem[]
  yaml: string
}

function parsePolicyMeta(): Map<string, { title: string; category: string; description: string }> {
  const dir = join(root, 'internal/adapter/catalog')
  const map = new Map<string, { title: string; category: string; description: string }>()
  const lineRe = /^\s*"([^"]+)":\s*\{"([^"]+)",\s*"([^"]+)",\s*"((?:[^"\\]|\\.)*)"\},?\s*$/gm
  for (const file of readdirSync(dir)) {
    if (!file.startsWith('meta_') || file === 'meta_graphs.go' || !file.endsWith('.go')) continue
    const text = readFileSync(join(dir, file), 'utf8')
    for (const m of text.matchAll(lineRe)) {
      map.set(m[1], { title: m[2], category: m[3], description: m[4].replaceAll('\\"', '"') })
    }
  }
  return map
}

function parsePacks(): StarterPackItem[] {
  const src = readFileSync(join(root, 'internal/adapter/catalog/packs.go'), 'utf8')
  const packs: StarterPackItem[] = []
  const blockRe = /\{\s*ID:\s*"([^"]+)",\s*Title:\s*"([^"]+)",\s*Category:\s*"([^"]+)",\s*Summary:\s*"([^"]+)",\s*PolicyIDs:\s*\[\]string\{([\s\S]*?)\}/g
  for (const m of src.matchAll(blockRe)) {
    const policyIds = [...m[5].matchAll(/"([^"]+)"/g)].map((x) => x[1])
    packs.push({ id: m[1], title: m[2], category: m[3], summary: m[4], policyIds })
  }
  return packs
}

function parseGraphMeta(): Map<string, { title: string; requiredPolicies: string[]; mitreTechniques: string[] }> {
  const src = readFileSync(join(root, 'internal/adapter/catalog/meta_graphs.go'), 'utf8')
  const map = new Map<string, { title: string; requiredPolicies: string[]; mitreTechniques: string[] }>()
  const re = /"([^"]+)":\s*\{title:\s*"([^"]+)",\s*requiredPolicies:\s*\[\]string\{([^}]*)\},\s*mitreTechniques:\s*\[\]string\{([^}]*)\}\}/g
  for (const m of src.matchAll(re)) {
    const requiredPolicies = [...m[3].matchAll(/"([^"]+)"/g)].map((x) => x[1])
    const mitreTechniques = [...m[4].matchAll(/"([^"]+)"/g)].map((x) => x[1])
    map.set(m[1], { title: m[2], requiredPolicies, mitreTechniques })
  }
  return map
}

function parsePolicyYaml(id: string, yaml: string, meta?: { title: string; category: string; description: string }): PolicyItem {
  const parsed = Bun.YAML.parse(yaml) as {
    metadata?: { name?: string }
    spec?: {
      options?: { name?: string; value?: string }[]
      kprobes?: { call?: string }[]
      lsmhooks?: { hook?: string }[]
      tracepoints?: { subsystem?: string; event?: string }[]
    }
  }
  const spec = parsed?.spec ?? {}
  const modeOpt = spec.options?.find((o) => o.name === 'policy-mode')?.value ?? 'monitor'
  const kp = (spec.kprobes ?? []).map((k) => k.call ?? '').filter(Boolean)
  const lsm = (spec.lsmhooks ?? []).map((h) => h.hook ?? '').filter(Boolean)
  const tp = (spec.tracepoints ?? []).map((t) => `${t.subsystem ?? ''}/${t.event ?? ''}`).filter((s) => s !== '/')
  const hooks = [...kp, ...lsm, ...tp]
  const kinds = [kp.length > 0 && 'kprobe', lsm.length > 0 && 'lsmhook', tp.length > 0 && 'tracepoint'].filter(Boolean)
  const hookKind = (kinds.length === 1 ? kinds[0] : 'mixed') as PolicyItem['hookKind']
  return {
    id,
    name: parsed?.metadata?.name ?? `ometsuke-${id}`,
    title: meta?.title ?? id,
    category: meta?.category ?? 'general',
    description: meta?.description ?? 'Monitor-first Tetragon TracingPolicy.',
    mode: modeOpt,
    hooks,
    hookKind,
    yaml: yaml.trim(),
  }
}

function parseGraphYaml(
  id: string,
  yaml: string,
  embedded: boolean,
  meta?: { title: string; requiredPolicies: string[]; mitreTechniques: string[] },
): GraphItem {
  const g = Bun.YAML.parse(yaml) as {
    graph?: string
    revision?: number
    about?: string
    judge?: { name?: string; version?: string }
    enter?: { when?: string; settle?: string }
    start?: string
    steps?: Record<string, Record<string, unknown>>
  }
  const steps: GraphStepItem[] = Object.entries(g?.steps ?? {}).map(([stepId, raw]) => ({
    id: stepId,
    kind: String(raw.kind ?? 'read'),
    ask: String(raw.ask ?? ''),
    expr: typeof raw.expr === 'string' ? raw.expr : undefined,
    proposition: typeof raw.proposition === 'string' ? raw.proposition : undefined,
    noAt: typeof raw.no_at === 'number' ? raw.no_at : undefined,
    yesAt: typeof raw.yes_at === 'number' ? raw.yes_at : undefined,
    propose: typeof raw.propose === 'string' ? raw.propose : undefined,
    yes: typeof raw.yes === 'string' ? raw.yes : undefined,
    no: typeof raw.no === 'string' ? raw.no : undefined,
    uncertain: typeof raw.uncertain === 'string' ? raw.uncertain : undefined,
  }))
  const judgeName = g?.judge?.name ? `${g.judge.name} (${g.judge.version ?? 'pinned'})` : 'deterministic CEL'
  return {
    id,
    title: meta?.title ?? (embedded ? 'Exec in container (built-in default)' : id),
    about: g?.about ?? '',
    revision: g?.revision ?? 1,
    embedded,
    judge: judgeName,
    enterWhen: g?.enter?.when ?? '',
    settle: g?.enter?.settle ?? '0s',
    start: g?.start ?? '',
    requiredPolicies: meta?.requiredPolicies ?? [],
    mitreTechniques: meta?.mitreTechniques ?? [],
    steps,
    yaml: yaml.trim(),
  }
}

export function generateCatalog(): { policies: number; packs: number; graphs: number } {
  const pMeta = parsePolicyMeta()
  const policiesDir = join(root, 'policies')
  const policies = readdirSync(policiesDir)
    .filter((f) => f.endsWith('.yaml'))
    .sort()
    .map((file) => {
      const id = file.replace(/\.yaml$/, '')
      return parsePolicyYaml(id, readFileSync(join(policiesDir, file), 'utf8'), pMeta.get(id))
    })

  const packs = parsePacks()
  const gMeta = parseGraphMeta()
  const graphs: GraphItem[] = []
  const builtInPath = join(root, 'graphs/exec-in-container.yaml')
  graphs.push(parseGraphYaml('exec-in-container', readFileSync(builtInPath, 'utf8'), true))

  const gDir = join(root, 'graphs/catalog')
  for (const file of readdirSync(gDir).filter((f) => f.endsWith('.yaml')).sort()) {
    const id = file.replace(/\.yaml$/, '')
    graphs.push(parseGraphYaml(id, readFileSync(join(gDir, file), 'utf8'), false, gMeta.get(id)))
  }

  mkdirSync(genDir, { recursive: true })
  writeFileSync(join(genDir, 'catalog.json'), JSON.stringify({ policies, packs, graphs }, null, 2))
  return { policies: policies.length, packs: packs.length, graphs: graphs.length }
}
