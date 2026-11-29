import { execSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

interface SkillDef {
  name: string
  path: string
  match_globs: string[]
  recommended_profiles: string[]
}

interface HarnessConfig {
  skills: SkillDef[]
}

const root = join(import.meta.dirname, '../..')
const cfg = JSON.parse(readFileSync(join(root, '.agents/harness.json'), 'utf8')) as HarnessConfig
const jsonMode = process.argv.includes('--json')

function globToRegex(glob: string): RegExp {
  const escaped = glob
    .replace(/[.+^${}()|[\]\\]/g, '\\$&')
    .replace(/\*\*/g, '::DOUBLE_STAR::')
    .replace(/\*/g, '[^/]*')
    .replace(/::DOUBLE_STAR::/g, '.*')
  return new RegExp(`^${escaped}$`)
}

const rawStatus = execSync('git status --porcelain -uall', { cwd: root, encoding: 'utf8' })
const changedFiles = rawStatus
  .split('\n')
  .filter(Boolean)
  .map((line) => line.slice(3).replace(/^.* -> /, '').trim())

const matchedSkills: { name: string; path: string; matched_files: string[] }[] = []
const profileSet = new Set<string>(['doctor'])

for (const skill of cfg.skills) {
  const regexes = skill.match_globs.map(globToRegex)
  const hits = changedFiles.filter((f) => regexes.some((re) => re.test(f)))
  if (hits.length > 0) {
    matchedSkills.push({ name: skill.name, path: skill.path, matched_files: hits })
    for (const p of skill.recommended_profiles) profileSet.add(p)
  }
}

if (changedFiles.length > 0) profileSet.add('fast')

const payload = {
  changed_files_count: changedFiles.length,
  changed_files: changedFiles,
  recommended_skills: matchedSkills,
  recommended_profiles: [...profileSet],
}

if (jsonMode) {
  console.log(JSON.stringify(payload, null, 2))
} else {
  console.log(`Changed files (${changedFiles.length}):`)
  if (changedFiles.length === 0) {
    console.log('  (working tree clean)')
  } else {
    for (const f of changedFiles.slice(0, 25)) console.log(`  - ${f}`)
    if (changedFiles.length > 25) console.log(`  ... and ${changedFiles.length - 25} more`)
  }
  console.log('\nRecommended skills to read:')
  if (matchedSkills.length === 0) {
    console.log('  (none triggered; read AGENTS.md for baseline rules)')
  } else {
    for (const s of matchedSkills) {
      console.log(`  - ${s.name} -> ${s.path} (${s.matched_files.length} file(s))`)
    }
  }
  console.log(`\nRecommended harness profiles: ${[...profileSet].join(', ')}`)
}
