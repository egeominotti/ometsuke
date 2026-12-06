import { useState } from 'react'

import { usePending } from '@/api/hooks/usePending'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { canCopy, useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import type { Tone } from '@/domain/sentence'

function statusTone(status: string): Tone {
  if (status === 'hardened') return 'success'
  if (status === 'exposed') return 'warning'
  return 'info'
}

/** Read-only CIS/KSPP Linux kernel sysctl and LSM lockdown posture table with copyable remediation. */
export function KernelPosturePanel() {
  const activeNode = useActiveNode()
  const posture = usePending(['hardening', 'posture', activeNode ?? 'local'], (c) => c.hardening.posture())
  const [onlyExposed, setOnlyExposed] = useState(false)
  const { said, copy } = useCopy()
  const [copiedKey, setCopiedKey] = useState('')

  if (posture.status === 'loading') return <StatePanel state="loading">Reading host kernel sysctl posture</StatePanel>
  if (posture.status === 'unavailable') return null
  if (posture.status === 'error') {
    return (
      <StatePanel state="error" onRetry={() => posture.retry()}>
        {posture.message}
      </StatePanel>
    )
  }

  const report = posture.data
  const evaluated = report.hardened + report.exposed
  const rows = onlyExposed ? report.checks.filter((c) => c.status === 'exposed') : report.checks

  return (
    <Panel as="section" aria-label="CIS and KSPP kernel posture audit" className="flex flex-col gap-[12px] p-[18px]">
      <div className="flex flex-wrap items-baseline justify-between gap-[12px]">
        <div className="flex flex-col gap-[3px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <h2 className="m-0 text-subtitle">Host sysctl &amp; LSM posture audit</h2>
            <Tag tone={report.exposed === 0 && evaluated > 0 ? 'success' : 'warning'}>
              {evaluated > 0 ? `${report.score}% hardened (${report.hardened}/${evaluated})` : 'Host sysctl unavailable'}
            </Tag>
            {report.exposed > 0 && <Tag tone="danger">{`${report.exposed} exposed`}</Tag>}
          </div>
          <p className="m-0 text-caption text-ink-muted">
            Read-only CIS/KSPP checks on /proc/sys and LSM lockdown. Ometsuke never modifies sysctl values automatically; copy a command to apply manually.
          </p>
        </div>
        {report.exposed > 0 && (
          <Button variant="outline" size={28} aria-pressed={onlyExposed} onClick={() => setOnlyExposed((v) => !v)}>
            {onlyExposed ? `Show all (${report.checks.length})` : `Exposed only (${report.exposed})`}
          </Button>
        )}
      </div>

      <Panel scroll label="Kernel posture controls table">
        <div role="table" aria-label="Kernel posture controls" className="min-w-[820px]">
          <div
            role="row"
            className="grid grid-cols-[minmax(0,1.4fr)_110px_130px_100px_minmax(0,1.4fr)_86px] items-center gap-x-[12px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
          >
            <div role="columnheader">Control</div>
            <div role="columnheader">Current</div>
            <div role="columnheader">Recommended</div>
            <div role="columnheader">Status</div>
            <div role="columnheader">Manual remediation</div>
            <div role="columnheader" className="text-right">
              Watch
            </div>
          </div>
          {rows.map((check) => (
            <div
              key={check.key}
              role="row"
              className="grid grid-cols-[minmax(0,1.4fr)_110px_130px_100px_minmax(0,1.4fr)_86px] items-center gap-x-[12px] border-t border-border px-[14px] py-[10px]"
            >
              <div role="cell" className="flex min-w-0 flex-col gap-[2px]">
                <span className="font-mono text-code-sm font-medium text-ink">{printable(check.key)}</span>
                <span className="text-caption text-ink-muted">{printable(check.title)}</span>
              </div>
              <div role="cell" className="font-mono text-code-sm text-ink">
                {printable(check.current)}
              </div>
              <div role="cell" className="font-mono text-code-sm text-ink-muted">
                {printable(check.recommended)}
              </div>
              <div role="cell">
                <Tag tone={statusTone(check.status)}>{printable(check.status)}</Tag>
              </div>
              <div role="cell" className="flex min-w-0 items-center justify-between gap-[8px]">
                <span className="truncate font-mono text-code-sm text-ink-muted" title={printable(check.remediation)}>
                  {printable(check.remediation)}
                </span>
                {canCopy() && check.status === 'exposed' && (
                  <Button
                    variant="outline"
                    size={28}
                    onClick={() => {
                      setCopiedKey(check.key)
                      copy(check.remediation)
                    }}
                  >
                    {copiedKey === check.key && said !== '' ? said : 'Copy'}
                  </Button>
                )}
              </div>
              <div role="cell" className="text-right">
                <AppLink href={'/policies/load?catalog=' + encodeURIComponent(check.related_policy)} className="font-mono text-code-sm">
                  Policy
                </AppLink>
              </div>
            </div>
          ))}
        </div>
      </Panel>
    </Panel>
  )
}
