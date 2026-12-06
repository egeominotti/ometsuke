import { afterEach, describe, expect, it, vi } from 'vitest'
import type { components } from '@/api/generated/schema'
import { downloadStixBundle } from './forensicsExport'

type HostForensicsSweep = components['schemas']['HostForensicsSweep']
type ForensicsIOCScanResult = components['schemas']['ForensicsIOCScanResult']

describe('downloadStixBundle', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('base64-encodes artifact:payload_bin, escapes STIX patterns, formats UUIDv4 hex IDs, and sanitizes filenames', async () => {
    let capturedBlob: Blob | undefined
    vi.spyOn(URL, 'createObjectURL').mockImplementation((b) => {
      capturedBlob = b as Blob
      return 'blob:test-stix'
    })
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    const sweep: HostForensicsSweep = {
      captured_at: '2026-12-06T12:00:00Z',
      hostname: 'evil/../host name',
      kernel_release: '6.12.0',
      live: true,
      risk_score: 70,
      overall_severity: 'high',
      total_findings: 1,
      critical_findings: 0,
      high_findings: 1,
      active_policies_count: 1,
      loaded_modules_count: 1,
      suspicious_modules: [],
      chain_hash_sha256: 'ABCDEF1234567890',
      taint: { raw_mask: 0, tainted: false, flags: [] },
      hidden_pids: { suspicious: false, proc_dir_count: 1, cross_view_checked: 1, hidden_pids: [], detail: 'ok' },
      persistence: [
        {
          category: 'cron',
          path: `/etc/cron.d/p'a\\th`,
          detail: 'run',
          reason: 'suspicious',
          severity: 'high',
          mitre: 'T1053',
          suspicious: true,
        },
      ],
      suid_binaries: [],
    }
    const ioc: ForensicsIOCScanResult = {
      scanned_at: '2026-12-06T12:00:00Z',
      hostname: sweep.hostname,
      rules_evaluated: 1,
      ledger_scanned: 1,
      processes_scanned: 1,
      flows_scanned: 0,
      persistence_scanned: 1,
      total_matches: 1,
      critical_matches: 0,
      high_matches: 1,
      matches: [
        {
          rule_id: 'IOC-1',
          kind: 'pattern',
          source: 'ledger',
          severity: 'high',
          mitre: 'T1071',
          title: 'C2 hit',
          indicator: "curl 'evil'",
          subject: '/usr/bin/curl',
          evidence: 'matched',
          observed_at: '2026-12-06T12:00:00Z',
        },
      ],
    }

    const appended: HTMLElement[] = []
    const origAppend = document.body.appendChild.bind(document.body)
    vi.spyOn(document.body, 'appendChild').mockImplementation((node) => {
      appended.push(node as HTMLElement)
      return origAppend(node)
    })

    downloadStixBundle(sweep, ioc)
    expect(clickSpy).toHaveBeenCalledTimes(1)
    const anchor = appended.find((el) => el.tagName === 'A') as HTMLAnchorElement | undefined
    expect(anchor?.download).toBe('ometsuke-stix21-evil_.._host_name.json')

    const parsed = JSON.parse(await capturedBlob!.text()) as { objects: Array<{ id: string; pattern?: string }> }
    const indicators = parsed.objects.filter((o) => o.id.startsWith('indicator--'))
    expect(indicators).toHaveLength(2)
    expect(indicators[0]?.id).toMatch(/^indicator--00000000-0000-4000-800a-abcdef123456$/)
    expect(indicators[0]?.pattern).toBe("[file:name = '/etc/cron.d/p\\'a\\\\th']")
    expect(indicators[1]?.id).toMatch(/^indicator--00000000-0000-4000-800b-abcdef123456$/)
    expect(indicators[1]?.pattern).toBe(`[artifact:payload_bin = '${btoa("curl 'evil'")}']`)
  })
})
