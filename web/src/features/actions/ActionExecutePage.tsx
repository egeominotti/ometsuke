import { useSearchParams } from 'react-router'
import { ActionExecuteForm } from './ActionExecuteForm'

/** Sealed E-7 response action dialog: explicit human confirmation and audit recording. */
export function ActionExecutePage() {
  const [params, setParams] = useSearchParams()
  const paramKind = params.get('kind')
  const initialPid = params.get('pid') ?? ''
  const initialContainer = params.get('container') ?? ''
  const paramKey = `${paramKind ?? ''}|${initialPid}|${initialContainer}`
  return (
    <ActionExecuteForm
      key={paramKey}
      initialCase={params.get('case_id') ?? ''}
      paramKind={paramKind}
      initialPid={initialPid}
      initialContainer={initialContainer}
      paramNode={params.get('node')}
      onClearNodeParam={() =>
        setParams(
          (current) => {
            const next = new URLSearchParams(current)
            next.delete('node')
            return next
          },
          { replace: true },
        )
      }
    />
  )
}
