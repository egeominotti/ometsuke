import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'

export type Theme = 'dark' | 'light'

const STORAGE_KEY = 'ometsuke.docs.theme'

interface ThemeCtx {
  theme: Theme
  toggle: () => void
  setTheme: (next: Theme) => void
}

const Context = createContext<ThemeCtx>({
  theme: 'light',
  toggle: () => {},
  setTheme: () => {},
})

export function ThemeProvider({ children }: { children: ReactNode }) {
  // Always start on 'light' to match pre-rendered static HTML on hydration, then sync saved theme.
  const [theme, setThemeState] = useState<Theme>('light')

  useEffect(() => {
    const initial = document.documentElement.dataset.theme
    if (initial === 'light' || initial === 'dark') {
      setThemeState(initial)
      return
    }
    try {
      const saved = localStorage.getItem(STORAGE_KEY)
      if (saved === 'light' || saved === 'dark') setThemeState(saved)
    } catch {
      // Ignore restricted storage.
    }
  }, [])

  const apply = (next: Theme) => {
    setThemeState(next)
    document.documentElement.dataset.theme = next
    try {
      localStorage.setItem(STORAGE_KEY, next)
    } catch {
      // Ignore restricted storage.
    }
  }

  const toggle = () => apply(theme === 'dark' ? 'light' : 'dark')

  return <Context.Provider value={{ theme, toggle, setTheme: apply }}>{children}</Context.Provider>
}

export function useTheme(): ThemeCtx {
  return useContext(Context)
}
