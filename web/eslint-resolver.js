// A resolver for eslint-plugin-boundaries: it follows the `@/` alias and relative paths
// inside src, the only imports the architecture rule judges.
import { statSync } from 'node:fs'
import { dirname, resolve as resolvePath } from 'node:path'
import { fileURLToPath } from 'node:url'

export const interfaceVersion = 2

const SRC = fileURLToPath(new URL('src/', import.meta.url))
const SUFFIXES = ['', '.ts', '.tsx', '.d.ts', '.css', '/index.ts', '/index.tsx']

const isFile = (path) => {
  try {
    return statSync(path).isFile()
  } catch {
    return false
  }
}

export function resolve(source, file) {
  let base
  if (source.startsWith('@/')) base = resolvePath(SRC, source.slice(2))
  else if (source.startsWith('.')) base = resolvePath(dirname(file), source)
  else return { found: false }
  const path = SUFFIXES.map((suffix) => base + suffix).find(isFile)
  return path === undefined ? { found: false } : { found: true, path }
}
