import { describe, expect, test } from 'bun:test'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

const genDir = join(import.meta.dirname, '../src/generated')
const shotsDir = join(import.meta.dirname, '../../docs/screenshots')

describe('docs site single-source-of-truth generation', () => {
  test('generates all canonical docs, policies, graphs, OpenAPI endpoints and 22 MCP tools', () => {
    expect(existsSync(join(genDir, 'tokens.css'))).toBe(true)
    expect(existsSync(join(genDir, 'tailwind-theme.css'))).toBe(true)
    expect(existsSync(join(genDir, 'docs.json'))).toBe(true)
    expect(existsSync(join(genDir, 'catalog.json'))).toBe(true)
    expect(existsSync(join(genDir, 'reference.json'))).toBe(true)

    const docs = JSON.parse(readFileSync(join(genDir, 'docs.json'), 'utf8'))
    const catalog = JSON.parse(readFileSync(join(genDir, 'catalog.json'), 'utf8'))
    const ref = JSON.parse(readFileSync(join(genDir, 'reference.json'), 'utf8'))

    expect(docs.docs.length).toBe(34)
    expect(catalog.policies.length).toBe(108)
    expect(catalog.packs.length).toBe(6)
    expect(catalog.graphs.length).toBe(17)
    expect(ref.api.endpoints.length).toBeGreaterThan(40)
    expect(ref.mcp.tools.length).toBe(22)
    expect(ref.mcp.tools.filter((t: { mode: string }) => t.mode === 'read-only').length).toBe(20)
    expect(ref.mcp.tools.filter((t: { mode: string }) => t.mode === 'proposal').length).toBe(2)
  })

  test('has zero broken internal doc links, anchors, or missing theme screenshots', () => {
    const docs = JSON.parse(readFileSync(join(genDir, 'docs.json'), 'utf8')).docs as {
      slug: string
      html: string
      screenshots?: { base: string }[]
    }[]
    const bySlug = new Map(docs.map((d) => [d.slug, d]))
    const issues: string[] = []

    for (const d of docs) {
      for (const s of d.screenshots ?? []) {
        if (!existsSync(join(shotsDir, `${s.base}-dark.png`))) issues.push(`${d.slug}: missing ${s.base}-dark.png`)
        if (!existsSync(join(shotsDir, `${s.base}-light.png`))) issues.push(`${d.slug}: missing ${s.base}-light.png`)
      }
      for (const m of d.html.matchAll(/data-doc-route="([^"]+)"/g)) {
        const route = m[1]
        const [pathPart, hashPart] = route.split('#')
        if (pathPart.startsWith('/docs/')) {
          const targetSlug = pathPart.slice('/docs/'.length)
          const target = bySlug.get(targetSlug)
          if (!target) {
            issues.push(`${d.slug}: broken internal link ${route}`)
          } else if (hashPart && !target.html.includes(`id="${hashPart}"`)) {
            issues.push(`${d.slug}: broken cross-doc anchor ${route}`)
          }
        }
      }
    }
    expect(issues).toEqual([])
  })
})
