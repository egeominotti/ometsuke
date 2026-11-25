import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react'

const NotYetContext = createContext<() => void>(() => undefined)

/**
 * Holds the one polite live region that says "Not available yet". A control whose action has no
 * source stays focusable and calls `useNotYet()` when it is used (reference section 5).
 */
export function NotYetProvider({ children }: { children: ReactNode }) {
  const [uses, setUses] = useState(0)
  const notYet = useCallback(() => setUses((n) => n + 1), [])
  const value = useMemo(() => notYet, [notYet])
  return (
    <NotYetContext value={value}>
      {children}
      <div role="status" aria-live="polite" className="sr-only">
        {/* A region that repeats the same words is not read again, so every other use ends in a no-break space. */}
        {uses === 0 ? '' : `Not available yet${uses % 2 === 0 ? ' ' : ''}`}
      </div>
    </NotYetContext>
  )
}

/** The function that announces "Not available yet"; it does nothing outside a `NotYetProvider`. */
export function useNotYet(): () => void {
  return useContext(NotYetContext)
}
