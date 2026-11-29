import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

describe('Graph workbench (compare and editor)', () => {
  it('compares baseline vs candidate thresholds and shows diverging entries', async () => {
    const user = userEvent.setup()
    await renderAt('/graphs/compare?graph=exec-in-container', createFixtureClient())

    expect(await screen.findByRole('heading', { name: 'Compare decision graphs' })).toBeVisible()
    const yesInput = screen.getByLabelText('Override yes_at', { selector: '#cmp-right-yes' })
    await user.type(yesInput, '0.95')
    await user.click(screen.getByRole('button', { name: 'Compare replay' }))

    expect(await screen.findByText(/2 of 58 sampled entries changed outcome/)).toBeVisible()
    expect(screen.getByText('/tmp/.x/kworkerd')).toBeVisible()
  })

  it('validates graph YAML and saves a sealed revision in GraphEditorPage', async () => {
    const user = userEvent.setup()
    const client = createFixtureClient()
    const saveSpy = vi.spyOn(client.graphs, 'save')
    await renderAt('/graphs/editor?graph=exec-in-container', client)

    const editor = await screen.findByLabelText<HTMLTextAreaElement>('Decision graph YAML')
    expect(editor.value).toContain('graph: exec-in-container')

    await user.click(screen.getByRole('button', { name: 'Bump revision' }))
    expect(await screen.findByText(/Valid graph exec-in-container revision 8/)).toBeVisible()

    await user.type(screen.getByLabelText('Reason, kept in the audit log'), 'Calibrate thresholds after replay')
    await user.click(screen.getByRole('button', { name: 'Seal and save revision' }))

    expect(await screen.findByText(/Saved exec-in-container revision 8/)).toBeVisible()
    expect(saveSpy).toHaveBeenCalledWith('exec-in-container', expect.stringContaining('revision: 8'), 'Calibrate thresholds after replay')
  })
})
