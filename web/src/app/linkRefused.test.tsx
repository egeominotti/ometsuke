import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { createLinkRefusals, LinkRefused } from './LinkRefused'

describe('a refused link', () => {
  it('is said only once a link is refused, as an alert, until dismissed', async () => {
    const refusals = createLinkRefusals()
    render(<LinkRefused refusals={refusals} />)
    expect(screen.queryByRole('alert')).toBeNull()
    act(() => refusals.raise())
    const alert = screen.getByRole('alert')
    expect(alert).toHaveTextContent('Open the link Ometsuke printed when it started.')
    expect(alert).toHaveTextContent('did not keep it')
    await userEvent.click(screen.getByRole('button', { name: 'Dismiss' }))
    expect(screen.queryByRole('alert')).toBeNull()
  })
})
