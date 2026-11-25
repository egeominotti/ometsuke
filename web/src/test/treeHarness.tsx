import { screen, waitFor, within } from '@testing-library/react'
import { expect } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { DeskApi } from '@/api/pending/desk'
import { createFixtureClient } from '@/fixtures/client'
import { CHECKOUT } from '@/fixtures/ledger-events'
import { KILLED_EXEC_ID } from '@/fixtures/ledger-tree'

export const SELECTED = `/tree/${CHECKOUT}?process=${encodeURIComponent(KILLED_EXEC_ID)}`

export const grid = () => screen.getByRole('treegrid', { name: 'Process lineage' })
export const rows = () => within(grid()).getAllByRole('row')
export const aside = () => screen.getByRole('complementary', { name: 'Selected process' })

/** Waits until the tree and the aside have what they need. */
export async function shown(): Promise<void> {
  await waitFor(() => expect(grid()).toBeInTheDocument())
  await waitFor(() => expect(document.querySelector('[aria-busy="true"]')).toBeNull())
}

export function withLedger(over: Partial<ConsoleClient['ledger']>): ConsoleClient {
  const base = createFixtureClient()
  return { ...base, ledger: { ...base.ledger, ...over } }
}

export const without = (desk: DeskApi): ConsoleClient => ({ ...createFixtureClient(), desk })

