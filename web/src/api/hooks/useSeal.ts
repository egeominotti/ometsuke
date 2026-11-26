import { useQueryClient } from '@tanstack/react-query'
import { type RefObject, useCallback, useEffect, useRef, useState } from 'react'
import { messageOf } from './loadable'

/** What the audit log needs from every seal; the one sentence that asks for it. */
export const NO_REASON = 'Give a reason: it is kept in the audit log.'

/** Why a seal was not recorded: a check of the caller's that failed, or the API that did not record it. */
export type SealProblem<K extends string> = { kind: K | 'failure'; message: string }

/** One condition a seal needs; the first that fails is said, and its field takes the focus. */
export interface SealCheck<K extends string> {
  kind: K
  ok: boolean
  message: string
  field?: RefObject<HTMLElement | null>
}

/** The reason every seal carries: something besides blanks. */
export function requireReason(reason: string, field: RefObject<HTMLElement | null>): SealCheck<'reason'> {
  return { kind: 'reason', ok: reason.trim() !== '', message: NO_REASON, field }
}

export interface Seal<K extends string> {
  /** A seal is on its way: a second press does nothing until it is answered. */
  busy: boolean
  problem: SealProblem<K> | undefined
  /** The problem when it is of `kind`, for the field it belongs to. */
  problemOf(kind: K | 'failure'): SealProblem<K> | undefined
  /**
   * Records a seal: says the first failing check and moves to its field, or makes `call`. Once the
   * API recorded it, `onDone` runs only if the person is still on the page, and no later request
   * calls again; a failure is kept as a `failure` problem and allows another try.
   */
  run(checks: SealCheck<K>[], call: () => Promise<void>, onDone: () => void): void
}

/**
 * The one way a person's seal is recorded, for every screen that takes one. `invalidate` names the
 * queries the seal changes; they are refreshed once it is recorded, also after the person left.
 */
export function useSeal<K extends string>({ invalidate }: { invalidate?: readonly (readonly unknown[])[] } = {}): Seal<K> {
  const queries = useQueryClient()
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState<SealProblem<K> | undefined>(undefined)
  // The state is read one render late; the ref stops a second press within the same moment. It is
  // cleared only by a failure: once a seal is recorded, nothing here calls again, also in the moment
  // between the answer and the page the person is taken to.
  const locked = useRef(false)
  // A seal recorded after the person left must not move them, nor set the state of a page gone.
  const here = useRef(true)
  useEffect(() => {
    here.current = true
    return () => {
      here.current = false
    }
  }, [])

  const run = useCallback(
    (checks: SealCheck<K>[], call: () => Promise<void>, onDone: () => void) => {
      if (locked.current) return
      const failed = checks.find((check) => !check.ok)
      if (failed !== undefined) {
        setProblem({ kind: failed.kind, message: failed.message })
        failed.field?.current?.focus()
        return
      }
      locked.current = true
      setBusy(true)
      setProblem(undefined)
      // A call that throws before it returns a promise is a failure like a refused one.
      new Promise<void>((settle) => settle(call())).then(
        () => {
          for (const queryKey of invalidate ?? []) void queries.invalidateQueries({ queryKey })
          if (here.current) onDone()
        },
        (error: unknown) => {
          locked.current = false
          if (!here.current) return
          setProblem({ kind: 'failure', message: messageOf(error) })
          setBusy(false)
        },
      )
    },
    [invalidate, queries],
  )

  const problemOf = (kind: K | 'failure') => (problem?.kind === kind ? problem : undefined)
  return { busy, problem, problemOf, run }
}
