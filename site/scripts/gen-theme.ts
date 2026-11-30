import { copyFileSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { iconComponent, iconIndex, wordmarkComponent } from '../../web/scripts/lib/svg.ts'
import { tailwindTheme, tokensCss, type TokensFile } from '../../web/scripts/lib/tokens.ts'

const root = join(import.meta.dirname, '../..')
const genDir = join(import.meta.dirname, '../src/generated')
const publicDir = join(import.meta.dirname, '../public')

export function generateThemeAndBrand(): void {
  const tokensFile = JSON.parse(readFileSync(join(root, 'docs/design/tokens.json'), 'utf8')) as TokensFile
  mkdirSync(genDir, { recursive: true })
  writeFileSync(join(genDir, 'tokens.css'), tokensCss(tokensFile))
  writeFileSync(join(genDir, 'tailwind-theme.css'), tailwindTheme(tokensFile))

  // Generate Ometsuke's 24 custom icons + wordmark from brand/ (single source of truth).
  const iconsOut = join(genDir, 'icons')
  rmSync(iconsOut, { recursive: true, force: true })
  mkdirSync(iconsOut, { recursive: true })
  const svgFiles = readdirSync(join(root, 'brand/icons'))
    .filter((f) => f.endsWith('.svg'))
    .sort()
  const names = svgFiles.map((file) => {
    const { name, source } = iconComponent(
      file.replace(/\.svg$/, ''),
      readFileSync(join(root, 'brand/icons', file), 'utf8'),
    )
    writeFileSync(join(iconsOut, `${name}.tsx`), source)
    return name
  })
  writeFileSync(join(iconsOut, 'index.ts'), iconIndex(names))

  const wordmark = wordmarkComponent(readFileSync(join(root, 'brand/ometsuke-wordmark.svg'), 'utf8'))
  writeFileSync(join(genDir, 'Wordmark.tsx'), wordmark.source)

  // Copy brand marks, CSP-clean theme bootstrap script, and real console screenshots into site/public/.
  mkdirSync(publicDir, { recursive: true })
  copyFileSync(join(root, 'brand/ometsuke-mark.svg'), join(publicDir, 'favicon.svg'))
  copyFileSync(join(root, 'brand/ometsuke-mark.svg'), join(publicDir, 'ometsuke-mark.svg'))
  copyFileSync(join(root, 'brand/ometsuke-icon.svg'), join(publicDir, 'ometsuke-icon.svg'))
  writeFileSync(
    join(publicDir, 'theme-init.js'),
    `(function(){try{var t=localStorage.getItem('ometsuke.docs.theme');if(t==='light'||t==='dark'){document.documentElement.dataset.theme=t}else if(window.matchMedia&&window.matchMedia('(prefers-color-scheme: light)').matches){document.documentElement.dataset.theme='light'}}catch(e){}})();\n`,
  )

  const shotOut = join(publicDir, 'screenshots')
  rmSync(shotOut, { recursive: true, force: true })
  mkdirSync(shotOut, { recursive: true })
  const shotSrc = join(root, 'docs/screenshots')
  for (const file of readdirSync(shotSrc).filter((f) => f.endsWith('.png')).sort()) {
    copyFileSync(join(shotSrc, file), join(shotOut, file))
  }
}
