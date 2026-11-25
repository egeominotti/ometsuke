import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { tailwindTheme, tokensCss, type TokensFile } from './lib/tokens.ts'

const root = join(import.meta.dirname, '../..')
const out = join(import.meta.dirname, '../src/theme/generated')

export function generateTokens(): void {
  const file = JSON.parse(readFileSync(join(root, 'docs/design/tokens.json'), 'utf8')) as TokensFile
  mkdirSync(out, { recursive: true })
  writeFileSync(join(out, 'tokens.css'), tokensCss(file))
  writeFileSync(join(out, 'tailwind-theme.css'), tailwindTheme(file))
}
