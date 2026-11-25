import { createContext, type ReactNode, useCallback, useContext, useLayoutEffect, useMemo, useState, useSyncExternalStore } from 'react'

export type ThemeChoice = 'system' | 'dark' | 'light'
export type Theme = 'dark' | 'light'

export interface ThemeState {
  choice: ThemeChoice
  /** What the page shows: the choice, or the system's scheme while the choice is `system`. */
  resolved: Theme
  setChoice: (choice: ThemeChoice) => void
}

const KEY = 'ometsuke.theme'
const LIGHT = '(prefers-color-scheme: light)'

const ThemeContext = createContext<ThemeState | undefined>(undefined)

// A storage that is missing, full or blocked must not stop the theme from switching.
function readChoice(): ThemeChoice {
  try {
    const stored = localStorage.getItem(KEY)
    return stored === 'dark' || stored === 'light' ? stored : 'system'
  } catch {
    return 'system'
  }
}

function writeChoice(choice: ThemeChoice): void {
  try {
    localStorage.setItem(KEY, choice)
  } catch {
    // The choice holds for this visit only.
  }
}

function subscribeSystem(onChange: () => void): () => void {
  if (typeof window.matchMedia !== 'function') return () => undefined
  const query = window.matchMedia(LIGHT)
  query.addEventListener('change', onChange)
  return () => query.removeEventListener('change', onChange)
}

const systemIsLight = (): boolean => typeof window.matchMedia === 'function' && window.matchMedia(LIGHT).matches

/** The theme of the page: the Operator menu's choice, else the operating system's, on `<html data-theme>`. */
export function ThemeProvider({ children }: { children: ReactNode }) {
  const [choice, setChoiceState] = useState<ThemeChoice>(readChoice)
  const light = useSyncExternalStore(subscribeSystem, systemIsLight)
  const resolved: Theme = choice === 'system' ? (light ? 'light' : 'dark') : choice

  useLayoutEffect(() => {
    document.documentElement.dataset.theme = resolved
  }, [resolved])

  const setChoice = useCallback((next: ThemeChoice) => {
    setChoiceState(next)
    writeChoice(next)
  }, [])
  const value = useMemo(() => ({ choice, resolved, setChoice }), [choice, resolved, setChoice])
  return <ThemeContext value={value}>{children}</ThemeContext>
}

export function useTheme(): ThemeState {
  const state = useContext(ThemeContext)
  if (!state) throw new Error('useTheme needs a ThemeProvider')
  return state
}
