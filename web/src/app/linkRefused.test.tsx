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
    expect(alert).toHaveTextContent('Open the operator link for this run. Ometsuke prints it to standard error by default. In file mode, read operator.url in the data directory.')
    expect(alert).toHaveTextContent('did not keep it')
    expect(screen.getByRole('link', { name: 'Systemd service guide' })).toHaveAttribute(
      'href', 'https://github.com/egeominotti/ometsuke/blob/main/docs/systemd.md#install-and-start',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Dismiss' }))
    expect(screen.queryByRole('alert')).toBeNull()
  })
})
