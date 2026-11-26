import { useEffect } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useClient } from '../provider'

export const OPERATOR_ACCESS = ['session', 'operator'] as const

/** Refresh the verified session when the operator opens the link for a new run. */
export function useOperatorAccess() {
  const client = useClient()
  const query = useQuery({ queryKey: OPERATOR_ACCESS, queryFn: () => client.canOperate(), refetchOnWindowFocus: true })
  const { refetch } = query
  useEffect(() => {
    const refresh = () => { void refetch() }
    window.addEventListener('ometsuke-session-ready', refresh)
    window.addEventListener('storage', refresh)
    return () => {
      window.removeEventListener('ometsuke-session-ready', refresh)
      window.removeEventListener('storage', refresh)
    }
  }, [refetch])
  return query
}
