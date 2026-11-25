/* Helpers of the shell's tests: the whole app on a memory router, and a stand-in for the system theme. */
import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { expect, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { Instruments } from '@/api/pending/status'
import { Providers } from '@/app/App'
import { AppRoutes } from '@/app/routes'

/** A client whose instruments are replaced. */
export function withInstruments(client: ConsoleClient, instruments: Instruments): ConsoleClient {
  return { ...client, status: { instruments: () => Promise.resolve(instruments) } }
}

/** Renders the app at a path and waits until the top bar has its answer. */
export async function renderAt(path: string, client: ConsoleClient): Promise<void> {
  render(
    <Providers client={client}>
      <MemoryRouter initialEntries={[path]}>
        <AppRoutes />
      </MemoryRouter>
    </Providers>,
  )
  await waitFor(() => {
    expect(screen.getByRole('banner')).not.toHaveAttribute('aria-busy', 'true')
  })
}

/** The system's colour scheme as a test controls it; `matchMedia` is missing from jsdom. */
export function mockSystemTheme(light: boolean): { set(light: boolean): void } {
  const listeners = new Set<() => void>()
  let current = light
  vi.stubGlobal('matchMedia', (query: string) => ({
    get matches() {
      return query.includes('light') ? current : !current
    },
    media: query,
    addEventListener: (_: string, listener: () => void) => listeners.add(listener),
    removeEventListener: (_: string, listener: () => void) => listeners.delete(listener),
  }))
  return {
    set(next) {
      current = next
      listeners.forEach((listener) => listener())
    },
  }
}
