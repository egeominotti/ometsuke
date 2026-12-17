export function assetUrl(relPath: string): string {
  const base = import.meta.env.BASE_URL || '/'
  const cleanBase = base.endsWith('/') ? base : `${base}/`
  const cleanRel = relPath.replace(/^\/+/, '')
  return `${cleanBase}${cleanRel}`
}

/** The live demo: the real console's fixtures build, served beside the site at `<base>demo/` (a full page, outside this router). */
export function demoUrl(): string {
  return assetUrl('demo/')
}

export const GITHUB_URL = 'https://github.com/egeominotti/ometsuke'
