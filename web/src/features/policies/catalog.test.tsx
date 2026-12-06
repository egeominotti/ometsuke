import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

describe('Curated policy, hardening, graph and timeline workbenches', () => {
  it('lists curated monitor-first policies with packs, allowlist tuner and inspector', async () => {
    await renderAt('/policies/load?catalog=1', createFixtureClient())
    expect(await screen.findByText('Showing 6 of 6 curated monitor-first templates.')).toBeInTheDocument()
    expect(screen.getByText('Starter policy packs')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Reverse shell connections/ }))
    expect(screen.getByRole('complementary', { name: 'Inspecting Reverse shell connections' })).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Allowlist benign binary path'), '/usr/sbin/sshd')
    await userEvent.click(screen.getByRole('button', { name: 'Allowlist binary' }))
    expect(await screen.findByText(/Prepended fail-closed matchBinaries In \+ NoPost allowlist/)).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Allowlist benign binary path'), '/usr/bin/draft')
    await userEvent.click(screen.getByRole('button', { name: /Anomalous egress/ }))
    expect(screen.getByLabelText('Allowlist benign binary path')).toHaveValue('')
  })

  it('shows the dedicated kernel hardening section with CIS/KSPP posture audit on /policies/hardening', async () => {
    await renderAt('/policies/hardening', createFixtureClient())
    expect(await screen.findByRole('heading', { name: 'Kernel hardening' })).toBeInTheDocument()
    expect(await screen.findByText('Host sysctl & LSM posture audit')).toBeInTheDocument()
    expect(screen.getByText('kernel.kptr_restrict')).toBeInTheDocument()
    expect(screen.getByText('Showing 1 kernel hardening controls across 1 defense layer.')).toBeInTheDocument()
  })

  it('lists curated decision graph templates with MITRE techniques on /graphs/catalog', async () => {
    await renderAt('/graphs/catalog', createFixtureClient())
    expect(await screen.findByRole('heading', { name: 'Container escape' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Credential theft' })).toBeInTheDocument()
    expect(screen.getByText('Required TracingPolicies')).toBeInTheDocument()
  })

  it('renders correlated MITRE ATT&CK kill-chain stories on /threats/timeline', async () => {
    await renderAt('/threats/timeline', createFixtureClient())
    expect(await screen.findByRole('heading', { name: 'Incident timeline' })).toBeInTheDocument()
    expect(await screen.findByRole('heading', { name: 'checkout-worker' })).toBeInTheDocument()
    expect(screen.getAllByText('T1003.008').length).toBeGreaterThanOrEqual(1)
    expect(screen.getByText('OS Credential Dumping (/etc/shadow)')).toBeInTheDocument()
  })

  it('renders live kernel-space and user-space process topology on /kernel-live', async () => {
    await renderAt('/kernel-live', createFixtureClient())
    expect(await screen.findByRole('heading', { name: 'Kernel live' })).toBeInTheDocument()
    expect(await screen.findByRole('group', { name: /Real-time relationship diagram/ })).toBeInTheDocument()
    expect(screen.getByText(/3 kernel threads \(Ring 0\), 3 user processes \(Ring 3/)).toBeInTheDocument()
  })

  it('renders live firewall SVG topology, verdict gates and host listeners on /protection/egress/live', async () => {
    await renderAt('/protection/egress/live', createFixtureClient())
    expect(await screen.findByRole('heading', { name: 'Firewall live' })).toBeInTheDocument()
    expect(await screen.findByRole('group', { name: /Real-time firewall flow diagram/ })).toBeInTheDocument()
    expect(screen.getByText(/5 active flow\(s\).*1 blocked/)).toBeInTheDocument()
    expect(screen.getByRole('complementary', { name: /Inspecting flow to 169\.254\.169\.254:80/ })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Listening ports \(4\)/ }))
    expect(screen.getByRole('table', { name: 'Live host listening sockets' })).toBeInTheDocument()
    expect(screen.getByText('0.0.0.0:22')).toBeInTheDocument()
  })

  it('renders live per-process memory forensics VMA map and RWX/memfd findings on /memory', async () => {
    await renderAt('/memory', createFixtureClient())
    expect(await screen.findByRole('heading', { name: 'Memory forensics' })).toBeInTheDocument()
    expect(await screen.findByRole('group', { name: /Virtual memory layout and RAM composition/ })).toBeInTheDocument()
    expect(screen.getByText('Fileless memfd executable region')).toBeInTheDocument()
    expect(screen.getByText('T1620')).toBeInTheDocument()
    expect(screen.getByText('W^X violated')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /Open FDs \(4\)/ }))
    expect(screen.getByRole('table', { name: 'Process open file descriptors' })).toBeInTheDocument()
    expect(screen.getByText('/etc/shadow')).toBeInTheDocument()
  })

  it('renders host-wide DFIR sweep radar, persistence, SUID and IOC hunter on /forensics', async () => {
    await renderAt('/forensics', createFixtureClient())
    expect(await screen.findByRole('heading', { name: 'DFIR sweep' })).toBeInTheDocument()
    expect(await screen.findByRole('group', { name: /Host DFIR integrity radar/ })).toBeInTheDocument()
    expect(screen.getByText('/etc/ld.so.preload')).toBeInTheDocument()
    expect(screen.getByText('/tmp/rootme')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'STIX 2.1' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'SARIF' })).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: /IOC hunter \(3\)/ }))
    expect(await screen.findByRole('table', { name: 'IOC hunt matches' })).toBeInTheDocument()
    expect(screen.getByText(/TI-MEMFD-004/)).toBeInTheDocument()
  })
})
