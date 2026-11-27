import { useQuery } from '@tanstack/react-query'
import { useClient } from '../provider'
import { OPERATOR_ACCESS } from '../session'

export { OPERATOR_ACCESS } from '../session'

/** Refresh the verified session when the operator opens the link for a new run. */
export function useOperatorAccess() {
  const client = useClient()
  return useQuery({ queryKey: OPERATOR_ACCESS, queryFn: () => client.canOperate(), refetchOnWindowFocus: true })
}
