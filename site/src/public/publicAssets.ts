export function publicAssetUrl(relPath: string): string {
  const base = import.meta.env.BASE_URL || '/'
  const cleanBase = base.endsWith('/') ? base : `${base}/`
  const cleanRel = relPath.replace(/^\/+/, '')
  return `${cleanBase}${cleanRel}`
}
