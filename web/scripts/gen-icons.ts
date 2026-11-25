import { mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { iconComponent, iconIndex, wordmarkComponent } from './lib/svg.ts'

const root = join(import.meta.dirname, '../..')
const icons = join(import.meta.dirname, '../src/components/icons/generated')
const brand = join(import.meta.dirname, '../src/components/brand/generated')

export function generateIcons(): void {
  const files = readdirSync(join(root, 'brand/icons'))
    .filter((file) => file.endsWith('.svg'))
    .sort()
  // A deleted icon must disappear from the folder, so it is rebuilt from nothing.
  rmSync(icons, { recursive: true, force: true })
  mkdirSync(icons, { recursive: true })
  const names = files.map((file) => {
    const { name, source } = iconComponent(
      file.replace(/\.svg$/, ''),
      readFileSync(join(root, 'brand/icons', file), 'utf8'),
    )
    writeFileSync(join(icons, `${name}.tsx`), source)
    return name
  })
  writeFileSync(join(icons, 'index.ts'), iconIndex(names))

  mkdirSync(brand, { recursive: true })
  const wordmark = wordmarkComponent(readFileSync(join(root, 'brand/ometsuke-wordmark.svg'), 'utf8'))
  writeFileSync(join(brand, 'Wordmark.tsx'), wordmark.source)
}
