import { useSyncExternalStore } from 'react'

const STORAGE_KEY = 'ometsuke:active-node'

const SCOPED_PREFIXES = [
  '/api/v1/kernel/live',
  '/api/v1/firewall/live',
  '/api/v1/memory/processes',
  '/api/v1/forensics/',
  '/api/v1/hardening/posture',
] as const

const SCOPED_EXACT = new Set<string>(['/api/v1/policies'])

const HUB_ONLY_API_PREFIXES = ['/api/v1/forensics/watchlist', '/api/v1/policies/packs/', '/api/v1/policies/allowlist-draft'] as const

const HUB_WIDE_EXACT = new Set<string>(['/', '/protection', '/protection/egress', '/nodes', '/governance', '/policies/load'])

const HUB_WIDE_ROUTES = [
  '/health',
  '/decisions',
  '/graphs',
  '/settings',
  '/audit',
  '/alerts',
  '/model-usage',
  '/assist',
  '/threats',
  '/tree',
  '/protection/autonomous',
] as const

const listeners = new Set<() => void>()

function readStored(): string | null {
  try {
    const raw = globalThis.sessionStorage?.getItem(STORAGE_KEY)
    return raw && raw.trim() !== '' ? raw.trim() : null
  } catch {
    return null
  }
}

let currentNode: string | null = readStored()

export function getActiveNode(): string | null {
  return currentNode
}

export function setActiveNode(nodeId: string | null): void {
  const next = nodeId && nodeId.trim() !== '' ? nodeId.trim() : null
  if (next === currentNode) return
  currentNode = next
  try {
    if (next === null) globalThis.sessionStorage?.removeItem(STORAGE_KEY)
    else globalThis.sessionStorage?.setItem(STORAGE_KEY, next)
  } catch {
    // Storage unavailable (private mode or test environment).
  }
  for (const fn of listeners) fn()
}

export function subscribeActiveNode(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function useActiveNode(): string | null {
  return useSyncExternalStore(subscribeActiveNode, getActiveNode, () => null)
}

export function isNodeScopedPath(pathname: string): boolean {
  if (HUB_ONLY_API_PREFIXES.some((prefix) => pathname.startsWith(prefix))) return false
  if (SCOPED_EXACT.has(pathname)) return true
  return SCOPED_PREFIXES.some((prefix) => pathname === prefix || pathname.startsWith(prefix))
}

export function isHubWideRoute(pathname: string): boolean {
  if (HUB_WIDE_EXACT.has(pathname)) return true
  if (pathname.startsWith('/policies/') && pathname !== '/policies/hardening') return true
  return HUB_WIDE_ROUTES.some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`))
}

/** Appends `?node=<activeNode>` on proxied live read requests while keeping default local requests untouched. */
export function withRemoteNodeScope(input: RequestInfo | URL): RequestInfo | URL {
  const active = getActiveNode()
  if (active === null) return input
  const raw = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url
  const origin = globalThis.location?.origin ?? 'http://localhost'
  let parsed: URL
  try {
    parsed = new URL(raw, origin)
  } catch {
    return input
  }
  if (!isNodeScopedPath(parsed.pathname) || parsed.searchParams.has('node')) return input
  parsed.searchParams.set('node', active)
  if (typeof input === 'string') {
    return raw.startsWith('/') ? `${parsed.pathname}${parsed.search}` : parsed.toString()
  }
  if (input instanceof URL) return parsed
  return new Request(parsed.toString(), input)
}
