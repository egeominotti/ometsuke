// Builds the real console's fixtures build (synthetic data, no network) into
// site/dist/demo/ under the site's base path, as the public live demo.
import { copyFileSync, existsSync, mkdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { staticRoutes } from './demo-routes.ts'

const siteDir = join(import.meta.dirname, '..')
const webDir = join(siteDir, '..', 'web')
const rawBase = process.env.VITE_BASE_PATH || '/'
const base = `${rawBase.endsWith('/') ? rawBase : `${rawBase}/`}demo/`
const outDir = join(siteDir, 'dist', 'demo')

if (!existsSync(join(webDir, 'node_modules'))) {
  console.error('build-demo: the console packages are missing. Run: bun install --cwd web --frozen-lockfile')
  process.exit(1)
}

const build = Bun.spawnSync(
  ['bun', 'run', '--bun', 'vite', 'build', '--mode', 'fixtures', '--base', base, '--outDir', outDir, '--emptyOutDir'],
  { cwd: webDir, env: { ...process.env, VITE_PUBLIC_DEMO: '1' }, stdout: 'inherit', stderr: 'inherit' },
)
if (build.exitCode !== 0) process.exit(build.exitCode ?? 1)
if (!existsSync(join(outDir, 'index.html'))) {
  console.error('build-demo: the console build wrote no index.html')
  process.exit(1)
}
// Hosts without rewrites (GitHub Pages) serve a reloaded screen from its own copy.
const routes = staticRoutes(readFileSync(join(webDir, 'src', 'app', 'routes.tsx'), 'utf8'))
for (const route of routes) {
  mkdirSync(join(outDir, route), { recursive: true })
  copyFileSync(join(outDir, 'index.html'), join(outDir, route, 'index.html'))
}
console.log(`Built the live console demo into site/dist/demo (base=${base}, ${routes.length} screens).`)
