import { useQuery } from '@tanstack/react-query'
import type { components } from '../generated/schema'
import { useClient } from '../provider'

export type AuthIdentity = components['schemas']['AuthIdentity']

export const AUTH_IDENTITY = ['auth', 'me'] as const

const LOOPBACK_FALLBACK: AuthIdentity = {
  subject: '',
  name: '',
  email: '',
  role: 'admin',
  source: 'loopback',
}

/** Reads the caller's identity and RBAC role from /api/v1/auth/me. */
export function useAuthIdentity() {
  const client = useClient()
  const query = useQuery({
    queryKey: AUTH_IDENTITY,
    queryFn: () => client.auth.me(),
    staleTime: 60_000,
    retry: false,
  })
  const identity = query.data ?? LOOPBACK_FALLBACK
  const authenticated = identity.source !== 'loopback'
  const canOperate = !authenticated || identity.role === 'operator' || identity.role === 'admin'
  const canAdmin = !authenticated || identity.role === 'admin'
  return { ...query, identity, authenticated, canOperate, canAdmin }
}
