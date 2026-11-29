import { describe, expect, test } from 'bun:test'
import { existsSync, lstatSync, readdirSync, readFileSync, readlinkSync } from 'node:fs'
import { join } from 'node:path'

const root = join(import.meta.dirname, '../..')

interface HarnessJSON {
  schema: string
  single_source_instructions: string
  instruction_imports: string[]
  skills_dir: string
  skills_symlink: string
  invariants: {
    max_file_lines: number
    tla_runner: string
    tla_specs: string[]
  }
  skills: {
    name: string
    path: string
    match_globs: string[]
    recommended_profiles: string[]
  }[]
  profiles: Record<string, string>
}

function lineCount(relPath: string): number {
  return readFileSync(join(root, relPath), 'utf8').split('\n').length
}

function parseFrontmatter(content: string): Record<string, string> {
  const m = content.match(/^---\n([\s\S]*?)\n---\n/)
  if (!m) return {}
  const out: Record<string, string> = {}
  for (const line of m[1].split('\n')) {
    const idx = line.indexOf(':')
    if (idx > 0) {
      out[line.slice(0, idx).trim()] = line.slice(idx + 1).trim()
    }
  }
  return out
}

describe('Ometsuke AI agent harness and skills integrity', () => {
  const harness = JSON.parse(readFileSync(join(root, '.agents/harness.json'), 'utf8')) as HarnessJSON
  const agentsMD = readFileSync(join(root, 'AGENTS.md'), 'utf8')
  const harnessScript = readFileSync(join(root, 'scripts/agent-harness.sh'), 'utf8')

  test('AGENTS.md is single source of truth, <= 300 lines, and imported by CLAUDE.md and GEMINI.md', () => {
    expect(lineCount('AGENTS.md')).toBeLessThanOrEqual(harness.invariants.max_file_lines)
    for (const alias of harness.instruction_imports) {
      const text = readFileSync(join(root, alias), 'utf8').trim()
      expect(text).toContain('AGENTS.md')
    }
    const symPath = join(root, harness.skills_symlink)
    expect(lstatSync(symPath).isSymbolicLink()).toBe(true)
    expect(readlinkSync(symPath)).toBe('../.agents/skills')
  })

  test('every project skill has valid frontmatter, <= 300 lines, and is indexed in AGENTS.md and harness.json', () => {
    const diskDirs = readdirSync(join(root, harness.skills_dir), { withFileTypes: true })
      .filter((d) => d.isDirectory())
      .map((d) => d.name)
      .sort()
    const manifestNames = harness.skills.map((s) => s.name).sort()
    expect(diskDirs).toEqual(manifestNames)
    expect(diskDirs.length).toBeGreaterThanOrEqual(7)

    for (const skill of harness.skills) {
      const fullPath = join(root, skill.path)
      expect(existsSync(fullPath)).toBe(true)
      expect(lineCount(skill.path)).toBeLessThanOrEqual(harness.invariants.max_file_lines)

      const body = readFileSync(fullPath, 'utf8')
      const fm = parseFrontmatter(body)
      expect(fm.name).toBe(skill.name)
      expect(fm.description).toBeDefined()
      expect(fm.description.startsWith('Use when ')).toBe(true)
      expect(fm.description.length).toBeLessThanOrEqual(500)
      expect(agentsMD).toContain(skill.path)
      expect(skill.match_globs.length).toBeGreaterThan(0)
      for (const p of skill.recommended_profiles) {
        expect(Object.hasOwn(harness.profiles, p)).toBe(true)
      }
    }
  })

  test('all TLA+ specs in harness.json exist with .cfg files and are wired in specs/tla/verify.sh', () => {
    expect(existsSync(join(root, harness.invariants.tla_runner))).toBe(true)
    const verifySh = readFileSync(join(root, harness.invariants.tla_runner), 'utf8')
    expect(harness.invariants.tla_specs.length).toBe(6)
    for (const spec of harness.invariants.tla_specs) {
      const tlaRel = `specs/tla/${spec}.tla`
      const cfgRel = `specs/tla/${spec}.cfg`
      expect(existsSync(join(root, tlaRel))).toBe(true)
      expect(existsSync(join(root, cfgRel))).toBe(true)
      expect(lineCount(tlaRel)).toBeLessThanOrEqual(harness.invariants.max_file_lines)
      expect(verifySh).toContain(spec)
    }
  })

  test('every declared profile in harness.json is implemented in scripts/agent-harness.sh', () => {
    expect(lineCount('scripts/agent-harness.sh')).toBeLessThanOrEqual(harness.invariants.max_file_lines)
    for (const profile of Object.keys(harness.profiles)) {
      expect(harnessScript).toContain(`${profile})`)
    }
  })
})
