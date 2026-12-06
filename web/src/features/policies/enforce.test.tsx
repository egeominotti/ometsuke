import { act, fireEvent, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const NAME = 'shadow-write-guard'
const REASON = 'Seven days of watching; useradd and chpasswd were added to the allowed binaries.'
const NO_REASON = 'Give a reason: it is kept in the audit log.'
const WRONG_NAME = `Type ${NAME} exactly to confirm.`
const RECORDING = 'Recording the seal. It is kept even if you leave this page.'

/** Opens the sealed switch for shadow-write-guard and waits until it is drawn. */
async function openSwitch(client: ConsoleClient = createFixtureClient()) {
  const rendered = await renderAt(`/policies/${NAME}/enforce`, client)
  await screen.findByRole('dialog')
  return rendered
}

function deferred(): { promise: Promise<void>; resolve(): void } {
  let resolve = () => undefined as void
  const promise = new Promise<void>((settle) => {
    resolve = settle
  })
  return { promise, resolve }
}

const reason = () => screen.getByRole('textbox', { name: 'Reason, kept in the audit log' })
const typed = () => screen.getByRole('textbox', { name: 'Type the policy name to confirm' })
const sealButton = () => screen.getByRole('button', { name: 'Confirm enforcement' })

describe('the sealed switch to enforce', () => {
  it('is a dialog named by its title, with what the switch will do', async () => {
    await openSwitch()
    const dialog = screen.getByRole('dialog', { name: `Switch ${NAME} to enforce` })
    expect(within(dialog).getByText(/^After you confirm/)).toBeInTheDocument()
    expect(within(dialog).getByText('Two legitimate programs will start to fail')).toHaveClass('text-warning')
    expect(within(dialog).getAllByText('seen once in 7 days')).toHaveLength(2)
    expect(within(dialog).getByText('Would have refused')).toBeInTheDocument()
    expect(within(dialog).getByText('Return it to watching, at any time')).toBeInTheDocument()
    expect(within(dialog).getByText('Sealed as Operator')).toBeInTheDocument()
    expect(typed()).toHaveAttribute('placeholder', NAME)
    expect(within(dialog).getByRole('link', { name: 'Keep watching' })).toHaveAttribute('href', `/policies/${NAME}`)
    expect(document.title).toBe('Confirm enforcement · Ometsuke')
  })

  it('does not switch without a reason: it says why and moves to the reason', async () => {
    const client = createFixtureClient()
    const enforce = vi.spyOn(client.policies, 'switchToEnforce')
    await openSwitch(client)
    await userEvent.click(sealButton())
    const alert = screen.getByRole('alert')
    expect(alert).toHaveTextContent(NO_REASON)
    expect(reason()).toHaveFocus()
    expect(reason()).toHaveAttribute('aria-invalid', 'true')
    expect(reason()).toHaveAccessibleDescription(NO_REASON)
    await userEvent.type(reason(), '   ')
    await userEvent.type(typed(), NAME)
    await userEvent.click(sealButton())
    expect(screen.getByRole('alert')).toHaveTextContent(NO_REASON)
    expect(enforce).not.toHaveBeenCalled()
  })

  it('does not switch unless the name is typed exactly', async () => {
    const client = createFixtureClient()
    const enforce = vi.spyOn(client.policies, 'switchToEnforce')
    await openSwitch(client)
    await userEvent.type(reason(), REASON)
    for (const wrong of ['shadow-write-guar', ` ${NAME}`, NAME.toUpperCase()]) {
      await userEvent.clear(typed())
      await userEvent.type(typed(), wrong)
      await userEvent.click(sealButton())
      expect(screen.getByRole('alert')).toHaveTextContent(WRONG_NAME)
      expect(typed()).toHaveFocus()
      expect(typed()).toHaveAttribute('aria-invalid', 'true')
      expect(typed()).toHaveAccessibleDescription(WRONG_NAME)
      expect(reason()).not.toHaveAttribute('aria-invalid')
    }
    expect(enforce).not.toHaveBeenCalled()
  })

  it('switches with the reason once both hold, and opens the audit log', async () => {
    const client = createFixtureClient()
    const enforce = vi.spyOn(client.policies, 'switchToEnforce')
    const rendered = await openSwitch(client)
    await userEvent.type(reason(), REASON)
    await userEvent.type(typed(), NAME)
    await userEvent.click(sealButton())
    expect(enforce).toHaveBeenCalledExactlyOnceWith(NAME, REASON)
    await waitFor(() => expect(rendered.location().pathname).toBe('/audit'))
  })

  it('switches nothing on Enter or by any key: only the button seals', async () => {
    const client = createFixtureClient()
    const enforce = vi.spyOn(client.policies, 'switchToEnforce')
    const rendered = await openSwitch(client)
    await userEvent.type(reason(), REASON)
    await userEvent.type(typed(), `${NAME}{Enter}`)
    await userEvent.keyboard('{Control>}{Enter}{/Control}')
    expect(enforce).not.toHaveBeenCalled()
    expect(screen.queryByRole('alert')).toBeNull()
    expect(rendered.location().pathname).toBe(`/policies/${NAME}/enforce`)
    expect(document.querySelector('form')).toBeNull()
  })

  it('goes back to the policy on Escape', async () => {
    const rendered = await openSwitch()
    await userEvent.type(reason(), 'half a thought')
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(rendered.location().pathname).toBe(`/policies/${NAME}`))
  })

  it('leaves Escape to whoever handled it first', async () => {
    const rendered = await openSwitch()
    const escape = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    escape.preventDefault()
    act(() => {
      document.body.dispatchEvent(escape)
    })
    expect(rendered.location().pathname).toBe(`/policies/${NAME}/enforce`)
  })

  it('ignores a second press while the switch is recorded, and says it is recording', async () => {
    const client = createFixtureClient()
    const pending = deferred()
    const enforce = vi.spyOn(client.policies, 'switchToEnforce').mockReturnValue(pending.promise)
    const rendered = await openSwitch(client)
    await userEvent.type(reason(), REASON)
    await userEvent.type(typed(), NAME)
    await userEvent.click(sealButton())
    // Visible beside the buttons while it flies, and leaving is offered as leaving, not as keeping watch.
    const status = screen.getByText(RECORDING)
    expect(status).toHaveAttribute('role', 'status')
    expect(status).not.toHaveClass('sr-only')
    expect(screen.getByRole('link', { name: 'Back to the policy' })).toHaveAttribute('href', `/policies/${NAME}`)
    expect(screen.queryByRole('link', { name: 'Keep watching' })).toBeNull()
    expect(sealButton()).toHaveAttribute('aria-disabled', 'true')
    expect(sealButton()).not.toBeDisabled()
    expect(sealButton()).toHaveFocus()
    await userEvent.click(sealButton())
    expect(enforce).toHaveBeenCalledOnce()
    pending.resolve()
    await waitFor(() => expect(rendered.location().pathname).toBe('/audit'))
  })

  it('makes no second switch once it is recorded, before the audit log opens', async () => {
    const client = createFixtureClient()
    const pending = deferred()
    const enforce = vi.spyOn(client.policies, 'switchToEnforce').mockReturnValue(pending.promise)
    const rendered = await openSwitch(client)
    await userEvent.type(reason(), REASON)
    await userEvent.type(typed(), NAME)
    await userEvent.click(sealButton())
    await act(async () => {
      pending.resolve()
      await pending.promise
      await Promise.resolve()
      // The page has not left yet: this press comes after the API recorded the switch.
      fireEvent.click(sealButton())
    })
    expect(enforce).toHaveBeenCalledOnce()
    await waitFor(() => expect(rendered.location().pathname).toBe('/audit'))
  })

  it('leaves on Escape while the switch flies, and stays where the person went once it is recorded', async () => {
    const client = createFixtureClient()
    const pending = deferred()
    vi.spyOn(client.policies, 'switchToEnforce').mockReturnValue(pending.promise)
    const rendered = await openSwitch(client)
    await userEvent.type(reason(), REASON)
    await userEvent.type(typed(), NAME)
    await userEvent.click(sealButton())
    await userEvent.keyboard('{Escape}')
    await waitFor(() => expect(rendered.location().pathname).toBe(`/policies/${NAME}`))
    await act(async () => {
      pending.resolve()
      await pending.promise
      await new Promise((settle) => setTimeout(settle, 20))
    })
    expect(rendered.location().pathname).toBe(`/policies/${NAME}`)
  })

  it('stays on the switch and says so when it is not recorded', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.policies, 'switchToEnforce').mockRejectedValue(new Error('down'))
    const rendered = await openSwitch(client)
    await userEvent.type(reason(), REASON)
    await userEvent.type(typed(), NAME)
    await userEvent.click(sealButton())
    expect(await screen.findByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    expect(rendered.location().pathname).toBe(`/policies/${NAME}/enforce`)
    expect(reason()).not.toHaveAttribute('aria-invalid')
    expect(typed()).not.toHaveAttribute('aria-invalid')
    expect(sealButton()).not.toHaveAttribute('aria-disabled')
  })

  it('offers no seal when the API says the policy may not be switched, and says why', async () => {
    const client = createFixtureClient()
    const preview = await client.policies.enforcePreview(NAME)
    const whyNot = 'It is not in the kernel: load it in watch mode first.'
    vi.spyOn(client.policies, 'enforcePreview').mockResolvedValue({ ...preview, canEnforce: false, whyNot })
    const enforce = vi.spyOn(client.policies, 'switchToEnforce')
    await openSwitch(client)
    const dialog = screen.getByRole('dialog', { name: `Switch ${NAME} to enforce` })
    expect(within(dialog).getByText(whyNot)).toBeInTheDocument()
    expect(within(dialog).queryByText(/^After you confirm/)).toBeNull()
    expect(screen.queryByRole('button', { name: 'Confirm enforcement' })).toBeNull()
    expect(screen.queryByRole('textbox')).toBeNull()
    expect(within(dialog).getByRole('link', { name: 'Back to the policy' })).toHaveAttribute('href', `/policies/${NAME}`)
    expect(enforce).not.toHaveBeenCalled()
  })

  it('says a policy that does not exist was not found, and offers no seal', async () => {
    await renderAt('/policies/nothing-here/enforce', createFixtureClient())
    expect(await screen.findByRole('alert')).toHaveTextContent('Not found')
    expect(screen.queryByRole('button', { name: 'Confirm enforcement' })).toBeNull()
  })

  it('names a hostile policy as text', async () => {
    const client = createFixtureClient()
    const preview = await client.policies.enforcePreview(NAME)
    vi.spyOn(client.policies, 'enforcePreview').mockResolvedValue({ ...preview, name: '<b>x</b>‮', warning: undefined })
    await openSwitch(client)
    expect(screen.getByRole('dialog', { name: 'Switch <b>x</b>⟨U+202E⟩ to enforce' })).toBeInTheDocument()
    expect(screen.queryByText('Two legitimate programs will start to fail')).toBeNull()
    expect(document.querySelector('main b')).toBeNull()
  })

  it('titles the loading state as Return to watching on the watch route', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.policies, 'enforcePreview').mockReturnValue(new Promise(() => undefined))
    await renderAt(`/policies/${NAME}/watch`, client)
    expect(await screen.findByRole('heading', { level: 1, name: 'Return to watching' })).toBeInTheDocument()
  })

  it('shows the required Four-Eyes subject and prefilled console link when requireFourEyes is enabled', async () => {
    const client = createFixtureClient()
    const preview = await client.policies.enforcePreview(NAME)
    vi.spyOn(client.policies, 'enforcePreview').mockResolvedValue({ ...preview, requireFourEyes: true })
    await openSwitch(client)
    expect(screen.getByText(/Required subject: kind=policy-enforce · subject=shadow-write-guard/)).toBeVisible()
    expect(screen.getByRole('link', { name: 'Open Four-Eyes console' })).toHaveAttribute(
      'href',
      '/governance?tab=four-eyes&kind=policy-enforce&subject=shadow-write-guard',
    )
  })
})
