import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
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

  it('allows saving twice in GraphEditorPage without bumping revision and wires reason aria-describedby', async () => {
    const user = userEvent.setup()
    const client = createFixtureClient()
    let currentYaml = (await client.graphs.source('exec-in-container')).yaml
    vi.spyOn(client.graphs, 'source').mockImplementation(async (name) => ({
      ...(await createFixtureClient().graphs.source(name)),
      revision: 7,
      yaml: currentYaml,
    }))
    const saveSpy = vi.spyOn(client.graphs, 'save').mockImplementation((name, yaml) => {
      currentYaml = yaml
      return Promise.resolve({ name, revision: 7, yaml })
    })
    await renderAt('/graphs/editor?graph=exec-in-container', client)
    const reason = await screen.findByLabelText('Reason, kept in the audit log')

    await user.click(screen.getByRole('button', { name: 'Seal and save revision' }))
    expect(reason).toHaveAttribute('aria-describedby', 'graph-reason-problem')

    await user.type(reason, 'First same-revision save')
    await user.click(screen.getByRole('button', { name: 'Seal and save revision' }))
    expect(await screen.findByText(/Saved exec-in-container revision 7/)).toBeVisible()

    const nextReason = await screen.findByLabelText('Reason, kept in the audit log')
    await user.type(nextReason, 'Second same-revision save')
    await user.click(screen.getByRole('button', { name: 'Seal and save revision' }))
    await waitFor(() => expect(saveSpy).toHaveBeenCalledTimes(2))
  })

  it('shows recovery options when opening an unloaded catalog graph in GraphEditorPage', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.graphs, 'source').mockRejectedValue(new ProblemError({ status: 404, title: 'Graph not found' }))
    await renderAt('/graphs/editor?graph=container-escape', client)

    expect(await screen.findByText(/container-escape is not currently loaded on this hub/)).toBeVisible()
    expect(screen.getByRole('link', { name: 'Browse graph catalog' })).toHaveAttribute('href', '/graphs/catalog')
  })

  it('defaults to a loaded graph and offers catalog YAML when comparing an unloaded graph', async () => {
    const user = userEvent.setup()
    const client = createFixtureClient()
    const compareSpy = vi.spyOn(client.graphs, 'compare')
    await renderAt('/graphs/compare?graph=container-escape', client)

    expect(await screen.findByText(/Graph container-escape is not currently loaded on this hub/)).toBeVisible()
    await user.click(await screen.findByRole('button', { name: 'Load catalog YAML as candidate' }))
    const candidateYaml = screen.getByLabelText<HTMLTextAreaElement>('Optional candidate YAML (overrides right graph selection when filled)')
    expect(candidateYaml.value).toContain('graph: container-escape')
    await user.click(screen.getByRole('button', { name: 'Compare replay' }))
    expect(compareSpy).toHaveBeenCalledWith(expect.objectContaining({ left_graph: 'exec-in-container' }))
  })
})
