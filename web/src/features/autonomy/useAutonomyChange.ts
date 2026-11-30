import { useQueryClient } from '@tanstack/react-query'
import type { components } from '@/api/generated/schema'
import { useClient } from '@/api/provider'

export const autonomyKey = ['autonomous-response']

export function useAutonomyChange() {
  const client = useClient()
  const cache = useQueryClient()
  return async (request: components['schemas']['AutonomyChange'], fourEyesApprovalId?: string) => {
    const updated = fourEyesApprovalId ? await client.autonomy.update(request, fourEyesApprovalId) : await client.autonomy.update(request)
    await cache.cancelQueries({ queryKey: autonomyKey })
    cache.setQueryData(autonomyKey, updated)
    void cache.invalidateQueries({ queryKey: ['instruments'] })
    void cache.invalidateQueries({ queryKey: ['pending', 'audit'] })
    void cache.invalidateQueries({ queryKey: ['pending', 'policies'] })
  }
}
