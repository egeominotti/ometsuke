import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { cleanup, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { PoliciesApi } from '@/api/pending/policies'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { POLICIES, SHADOW_POLICY } from '@/fixtures/policies'
import { renderAt } from '@/test/render'

const SUMMARY =
  'Six policies are known to this host. One enforces, two watch, one is only partly attached, one failed to load, and one has never been loaded.'

const table = () => screen.getByRole('table', { name: 'Policies' })
/** The rows of the table below its header. */
const rows = () => within(table()).getAllByRole('row').slice(1)

async function openList(client: ConsoleClient = createFixtureClient()) {
  const rendered = await renderAt('/policies', client)
  await screen.findByRole('table', { name: 'Policies' })
  return rendered
}

async function openPolicy(client: ConsoleClient = createFixtureClient(), name = 'shadow-write-guard') {
  const rendered = await renderAt(`/policies/${name}`, client)
  await screen.findByRole('region', { name: 'Proof' })
  return rendered
}

/** The muted spans of the mockup's policy text (PolicyDetail:44-72), in order. */
function mockupMutedSpans(): string[] {
  const html = readFileSync(join(import.meta.dirname, '../../../../docs/design/mockups/PolicyDetail.dc.html'), 'utf8')
  const pre = /<pre[^>]*>([\s\S]*?)<\/pre>/.exec(html)?.[1] ?? ''
  return [...pre.matchAll(/<span[^>]*>([^<]*)<\/span>/g)].map((m) => m[1] ?? '')
}

describe('Policies', () => {
  it('scrolls the wide table inside a named region the keyboard reaches', async () => {
    await openList()
    expect(screen.getByRole('region', { name: 'Policies' })).toHaveAttribute('tabindex', '0')
  })

  it('lists the six policies in the API order with their standings', async () => {
    await openList()
    expect(rows().map((r) => within(r).getAllByRole('link')[0]?.textContent)).toEqual([
      'tmp-binary-connect',
      'shadow-write-guard',
      'container-exec-watch',
      'etc-file-integrity',
      'dns-allowlist',
      'ssh-key-read-guard',
    ])
    const tags = rows().map((r) => r.querySelector('[data-tone]'))
    expect(tags.map((t) => t?.textContent)).toEqual(['enforcing', 'watching', 'watching', 'partly attached', 'not loaded', 'unproven'])
    expect(tags.map((t) => `${t?.getAttribute('data-tone')}:${t?.getAttribute('data-filled')}`)).toEqual([
      'success:true',
      'live:false',
      'live:false',
      'warning:false',
      'danger:false',
      'warning:false',
    ])
    expect(rows().map((r) => r.querySelector('svg')?.getAttribute('data-standing'))).toEqual([
      'enforcing',
      'watching',
      'watching',
      'partial',
      'not loaded',
      'unproven',
    ])
    expect(document.title).toBe('Policies · Ometsuke')
  })

  it('says what the policies are, and where each one leads', async () => {
    await openList()
    expect(screen.getByText(/^Six policies are known/).textContent).toBe(SUMMARY)
    const second = rows()[1] as HTMLElement
    expect(within(second).getByRole('link', { name: 'shadow-write-guard' })).toHaveAttribute('href', '/policies/shadow-write-guard')
    expect(within(second).getByRole('link', { name: 'Review it for enforce' })).toHaveAttribute('href', '/policies/shadow-write-guard')
    expect(within(second).getByText('5 of 5')).toHaveClass('text-success')
    expect(within(rows()[3] as HTMLElement).getByText('4 of 5')).toHaveClass('text-warning')
    expect(within(rows()[4] as HTMLElement).getByText('0 of 2')).toHaveClass('text-danger')
    expect(screen.getByText('Policy recovery after a restart')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'View settings' })).toHaveAttribute('href', '/settings')
  })

  it('opens the watch-mode load form from the policy list', async () => {
    await openList()
    expect(screen.getByRole('link', { name: 'Load a policy' })).toHaveAttribute('href', '/policies/load')
  })

  it('prints a hostile or unknown policy as text, and follows no outside link', async () => {
    const client = createFixtureClient()
    const base = POLICIES.rows[1]!
    vi.spyOn(client.policies, 'list').mockResolvedValue({
      summary: ['One policy.'],
      rows: [
        { ...base, name: '<img src=x>‮', standing: 'constructor', hookTone: 'calm' as never, next: { label: 'Elsewhere', to: 'https://evil.example/' } },
      ],
    })
    await openList(client)
    const row = rows()[0] as HTMLElement
    expect(within(row).getByRole('link', { name: '<img src=x>⟨U+202E⟩' })).toHaveAttribute('href', '/policies/%3Cimg%20src%3Dx%3E%E2%80%AE')
    expect(within(row).getByText('constructor')).toHaveAttribute('data-tone', 'info')
    expect(within(row).queryByRole('link', { name: 'Elsewhere' })).toBeNull()
    expect(within(row).getByText('Elsewhere')).toBeInTheDocument()
    expect(within(row).getByText('5 of 5')).toHaveClass('text-ink-muted')
    expect(document.querySelector('main img')).toBeNull()
  })

  it('says when no policy is known', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.policies, 'list').mockResolvedValue({ summary: [], rows: [] })
    await renderAt('/policies', client)
    expect(await screen.findByText('No policy is known to this host.')).toBeInTheDocument()
  })

  it('says what it reads, and a failure it can retry', async () => {
    const client = createFixtureClient()
    const list = vi.spyOn(client.policies, 'list').mockRejectedValue(new Error('down'))
    await renderAt('/policies', client)
    expect(screen.getByText('Reading the policies')).toHaveAttribute('role', 'status')
    expect(await screen.findByRole('alert', {}, { timeout: 5000 })).toHaveTextContent('Ometsuke did not answer. Try again.')
    expect(screen.queryByRole('button', { name: 'Load a policy' })).toBeNull()
    list.mockResolvedValue(POLICIES)
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    await screen.findByRole('table', { name: 'Policies' })
  })
})

describe('one policy', () => {
  it('names the policy, its standing and where it belongs', async () => {
    await openPolicy()
    expect(screen.getByRole('heading', { level: 1, name: 'shadow-write-guard' })).toHaveClass('font-mono')
    expect(within(screen.getByRole('main')).getByRole('link', { name: 'Policies' })).toHaveAttribute('href', '/policies')
    expect(screen.getByText('watching')).toHaveAttribute('data-tone', 'live')
    expect(screen.getByRole('link', { name: 'Switch to enforce' })).toHaveAttribute('href', '/policies/shadow-write-guard/enforce')
    expect(screen.getByText(SHADOW_POLICY.description)).toBeInTheDocument()
    expect(document.title).toBe('Policy shadow-write-guard · Ometsuke')
  })

  it('shows the text as it was loaded, its keys and comments muted as the mockup does', async () => {
    await openPolicy()
    const pre = screen.getByRole('region', { name: 'Policy text' }).querySelector('pre') as HTMLElement
    expect(pre.textContent).toBe(SHADOW_POLICY.text)
    expect([...pre.querySelectorAll('span')].map((s) => s.textContent)).toEqual(mockupMutedSpans())
    for (const span of pre.querySelectorAll('span')) expect(span).toHaveClass('text-ink-muted')
    expect(screen.getByText('TracingPolicy, 5 hooks, 132 lines')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Edit a copy' }))
    const copy = await screen.findByLabelText('TracingPolicy, as YAML')
    expect(copy).not.toHaveAttribute('readonly')
    expect(copy).toHaveValue(SHADOW_POLICY.text)
  })

  it('shows six proof steps, five of them done', async () => {
    await openPolicy()
    const proof = screen.getByRole('region', { name: 'Proof' })
    const steps = within(proof).getAllByRole('listitem')
    expect(steps).toHaveLength(6)
    expect(steps.map((s) => s.querySelector('[data-done]')?.getAttribute('data-done'))).toEqual(['true', 'true', 'true', 'true', 'true', 'false'])
    expect(steps[5]).toHaveTextContent('Not done: A person sealed the switch to enforce')
    expect(steps[0]).toHaveTextContent('Done: The text matches the Tetragon 1.8.0 schema')
  })

  it('lists the five hooks and what each covers', async () => {
    await openPolicy()
    const hooks = screen.getByRole('region', { name: 'Hooks' })
    expect(within(hooks).getAllByRole('listitem')).toHaveLength(5)
    expect(within(hooks).getByText('security_file_truncate')).toBeInTheDocument()
    expect(within(hooks).getByText('ftruncate, O_TRUNC')).toBeInTheDocument()
    expect(within(hooks).getByText('1.1 MB')).toBeInTheDocument()
    // The square shows whether a hook is attached; a hidden word says it.
    expect(within(hooks).getAllByRole('listitem').map((item) => item.textContent)).toContain('security_file_permissionattachedwrite')
  })

  it('says a hook that is not attached in words, not only by its colour', async () => {
    const client = createFixtureClient()
    const [first, ...rest] = SHADOW_POLICY.hooks
    vi.spyOn(client.policies, 'policy').mockResolvedValue({ ...SHADOW_POLICY, hooks: [{ ...first!, attached: false, tone: 'danger' }, ...rest] })
    await openPolicy(client)
    const item = within(screen.getByRole('region', { name: 'Hooks' })).getAllByRole('listitem')[0] as HTMLElement
    expect(within(item).getByText('not attached')).toHaveClass('sr-only')
    expect(item.querySelector('[aria-hidden="true"]')).toHaveClass('bg-danger')
  })

  it('lists what it would have refused, by the day and minute without the zone', async () => {
    await openPolicy()
    const would = screen.getByRole('region', { name: 'In 7 days of watching it would have refused 3 writes' })
    const items = within(would).getAllByRole('listitem')
    expect(items.map((i) => i.firstElementChild?.textContent)).toEqual(['22 Nov 09:14', '20 Nov 16:40', '19 Nov 02:07'])
    expect(items[0]).toHaveTextContent(/^22 Nov 09:14\/usr\/sbin\/useradd -m deploy2$/)
    expect(within(would).getByText('useradd and chpasswd are legitimate here. In enforce they would start to fail.')).toHaveClass('text-warning')
  })

  it('offers the switch to enforce when the API says it may be sealed', async () => {
    await openPolicy()
    expect(screen.getByRole('link', { name: 'Switch to enforce' })).toHaveAttribute('href', '/policies/shadow-write-guard/enforce')
    expect(screen.queryByText(/cannot be switched/)).toBeNull()
  })

  it('offers no switch, and says why, when the API says it may not be sealed', async () => {
    for (const [standing, whyNot] of [
      ['enforcing', 'It already enforces.'],
      ['not loaded', 'It is not in the kernel: load it in watch mode first.'],
      ['watching', 'It has no actions to enforce.'],
    ] as const) {
      const client = createFixtureClient()
      vi.spyOn(client.policies, 'policy').mockResolvedValue({ ...SHADOW_POLICY, standing, canEnforce: false, whyNot })
      await openPolicy(client)
      expect(screen.queryByRole('link', { name: 'Switch to enforce' })).toBeNull()
      expect(screen.getByText(whyNot)).toBeInTheDocument()
      expect(screen.getByText(standing)).toBeInTheDocument()
      cleanup()
    }
  })

  it('draws an enforcing policy as a solid block and any other as an outline', async () => {
    for (const [standing, paths, faces] of [
      ['enforcing', 3, 'enforcing'],
      ['watching', 1, 'watching'],
      ['partly attached', 1, 'partial'],
    ] as const) {
      const client = createFixtureClient()
      vi.spyOn(client.policies, 'policy').mockResolvedValue({ ...SHADOW_POLICY, standing })
      await openPolicy(client)
      const block = screen.getByRole('heading', { level: 1 }).closest('div')?.parentElement?.querySelector('svg')
      expect(block).toHaveAttribute('data-standing', faces)
      expect(block?.querySelectorAll('path')).toHaveLength(paths)
      if (standing === 'enforcing') for (const path of block?.querySelectorAll('path') ?? []) expect(path.getAttribute('class')).toMatch(/fill-/)
      cleanup()
    }
  })

  it('shows hostile policy text as text', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.policies, 'policy').mockResolvedValue({ ...SHADOW_POLICY, text: 'name: <script>alert(1)</script>\n\tx: "<b>"' })
    await openPolicy(client)
    const pre = screen.getByRole('region', { name: 'Policy text' }).querySelector('pre') as HTMLElement
    expect(pre.textContent).toBe('name: <script>alert(1)</script>\n\\tx: "<b>"')
    expect(pre.querySelector('script, b')).toBeNull()
  })

  it('offers Return to watching when a policy is enforcing', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.policies, 'policy').mockResolvedValue({ ...SHADOW_POLICY, standing: 'enforcing', canEnforce: false, whyNot: 'It already enforces.' })
    await openPolicy(client)
    expect(screen.getByRole('link', { name: 'Return to watching' })).toHaveAttribute('href', '/policies/shadow-write-guard/watch')
  })

  it('says a policy that does not exist was not found', async () => {
    await renderAt('/policies/nothing-here', createFixtureClient())
    expect(await screen.findByRole('alert')).toHaveTextContent('Not found')
    expect(screen.getByRole('heading', { level: 1, name: 'nothing-here' })).toBeInTheDocument()
  })
})

describe('without the policies backend', () => {
  it.each([
    ['/policies', 'Policies'],
    ['/policies/shadow-write-guard', 'Policy shadow-write-guard'],
    ['/policies/shadow-write-guard/enforce', 'Confirm enforcement'],
  ])('%s says it is not available yet', async (path, title) => {
    const client: ConsoleClient = { ...createFixtureClient(), policies: createUnavailable<PoliciesApi>('policies', NOT_CONNECTED) }
    await renderAt(path, client)
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument()
    await waitFor(() => expect(document.title).toBe(`${title} · Ometsuke`))
    expect(screen.queryByRole('button', { name: /Load a policy|Confirm enforcement|Edit a copy/ })).toBeNull()
    expect(screen.queryByRole('link', { name: 'Switch to enforce' })).toBeNull()
  })
})
