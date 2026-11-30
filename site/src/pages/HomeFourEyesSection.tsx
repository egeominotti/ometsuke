import { useState } from 'react'
import { Link } from 'react-router'
import { cx, Panel, Tag } from '@/components/Primitives'
import { AI_GUARD_SCENARIOS } from './fourEyesDemoData'

type GateState = 'open' | 'pending_second_seal' | 'consumed'

interface GateLogEntry {
  id: number
  code: string
  tone: 'danger' | 'warning' | 'success'
  invariant: string
  detail: string
}

export function HomeFourEyesSection() {
  const [scenarioId, setScenarioId] = useState(AI_GUARD_SCENARIOS[0].id)
  const [gateState, setGateState] = useState<GateState>('open')
  const [logs, setLogs] = useState<GateLogEntry[]>([
    {
      id: 0,
      code: 'MONITOR',
      tone: 'warning',
      invariant: 'MonitorFirst',
      detail: 'Ring 0 Tetragon hook raised a sealed case awaiting human review. Zero automated action taken.',
    },
  ])

  const scenario = AI_GUARD_SCENARIOS.find((s) => s.id === scenarioId) ?? AI_GUARD_SCENARIOS[0]

  const pushLog = (code: string, tone: GateLogEntry['tone'], invariant: string, detail: string) => {
    setLogs((prev) => [{ id: prev.length + 1, code, tone, invariant, detail }, ...prev.slice(0, 3)])
  }

  const selectScenario = (id: string) => {
    setScenarioId(id)
    setGateState('open')
    setLogs([
      {
        id: 0,
        code: 'MONITOR',
        tone: 'warning',
        invariant: 'MonitorFirst',
        detail: 'Ring 0 Tetragon hook raised a sealed case awaiting human review. Zero automated action taken.',
      },
    ])
  }

  const tryAiAutoEnforce = () => {
    pushLog(
      '403 FORBIDDEN',
      'danger',
      'ZeroAutoEnforceInvariant',
      'MCP agent attempted enforce/kill directly. Refused: 26 read-only + 2 proposal tools have zero enforcement code path.',
    )
  }

  const requestSealOperatorA = () => {
    if (gateState !== 'open') {
      pushLog('409 CONFLICT', 'danger', 'TerminalImmutability', 'Seal request already exists for this subject; reset to test a fresh request.')
      return
    }
    setGateState('pending_second_seal')
    pushLog(
      '201 PENDING',
      'warning',
      'EnforceRequiresCryptoDualSeal',
      `operator-alice opened Four-Eyes request bound to ${scenario.payloadHash.slice(0, 22)}... awaiting a distinct cosigner.`,
    )
  }

  const trySelfCosign = () => {
    pushLog(
      '400 REJECTED',
      'danger',
      'NoSelfApproval',
      'operator-alice attempted to cosign her own approval request. Blocked by domain guard and FourEyesSeal.tla.',
    )
  }

  const cosignOperatorB = () => {
    if (gateState === 'open') {
      pushLog('400 REJECTED', 'danger', 'EnforceRequiresCryptoDualSeal', 'Request a seal from Operator A before Operator B can cosign.')
      return
    }
    if (gateState === 'consumed') {
      pushLog('409 CONFLICT', 'danger', 'NoApprovalReplay', 'Seal already consumed by atomic SQLite CAS. Replay permanently refused.')
      return
    }
    setGateState('consumed')
    pushLog(
      '200 SEALED + CONSUMED',
      'success',
      'AuditMonotonicity',
      `operator-bob verified ECDSA P-256 signature over challenge_hex, consumed seal via SQLite CAS, appended ${scenario.auditEntryHash.slice(0, 22)}..., and executed ${scenario.actionKind}.`,
    )
  }

  const tryReplay = () => {
    pushLog(
      '409 CONFLICT',
      'danger',
      'NoApprovalReplay',
      gateState === 'consumed'
        ? 'Attempted to reuse consumed four_eyes_approval_id on a second action. SQLite CAS returned 0 rows affected.'
        : 'Only a fresh, cosigned, unconsumed seal bound to exact (kind, subject) can unlock the enforcement gate.',
    )
  }

  const stampClass =
    gateState === 'consumed'
      ? 'om-seal-stamp om-seal-stamp--sealed'
      : logs[0]?.tone === 'danger'
        ? 'om-seal-stamp om-seal-stamp--rejected'
        : 'om-seal-stamp'

  return (
    <section id="four-eyes-lab" aria-label="Interactive AI-Agent Ring 0 Guard and Four-Eyes Seal workbench">
      <Panel ticks className="p-[22px] lg:p-[28px]">
        <div className="mb-[16px] flex flex-wrap items-end justify-between gap-[12px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="critical">AI-Agent Ring 0 Guard</Tag>
              <Tag tone="warning">Four-Eyes Cryptographic Seal</Tag>
              <Tag tone="success">Forensic SIGSTOP Freeze</Tag>
            </div>
            <h2 className="m-0 font-display text-[26px] font-medium leading-[32px] tracking-[-0.01em] text-ink lg:text-[30px] lg:leading-[36px]">
              Try to break the human seal — right here.
            </h2>
            <p className="m-0 max-w-[82ch] text-body text-ink-muted">
              Pick a live <span className="font-mono text-code-sm text-ink">ai-agent-runtime-guard</span> detection
              below and test Ometsuke&apos;s enforcement gate. Try auto-enforcing from an AI agent, self-approving, or
              replaying a consumed cryptographic seal.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-[8px]">
            <Link
              to="/docs/ai-agent-guard"
              className="inline-flex h-[32px] items-center border border-border-strong px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
            >
              AI Guard pack (8 policies) →
            </Link>
            <Link
              to="/docs/enterprise-governance"
              className="inline-flex h-[32px] items-center border border-border-strong px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
            >
              Governance spec →
            </Link>
          </div>
        </div>

        {/* Scenario selector */}
        <div className="mb-[14px] flex flex-wrap gap-[6px]" role="tablist" aria-label="AI agent Ring 0 threat scenarios">
          {AI_GUARD_SCENARIOS.map((item) => (
            <button
              key={item.id}
              type="button"
              role="tab"
              aria-selected={item.id === scenarioId}
              onClick={() => selectScenario(item.id)}
              className={cx(
                'inline-flex h-[32px] items-center gap-[8px] border px-[12px] text-caption font-semibold rounded-sm',
                item.id === scenarioId
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
              )}
            >
              <span>{item.label}</span>
              <span className="font-mono text-[11px] text-danger">{item.mitre}</span>
            </button>
          ))}
        </div>

        <div className="grid grid-cols-1 gap-[14px] lg:grid-cols-12">
          {/* Left: Ring 0 Telemetry Evidence */}
          <div className="flex flex-col justify-between border border-border bg-surface-sunken p-[16px] lg:col-span-5">
            <div className="space-y-[10px]">
              <div className="flex items-center justify-between gap-[8px] border-b border-border pb-[8px]">
                <span className="font-mono text-label uppercase text-danger">RING 0 DETECTION · {scenario.node}</span>
                <Tag tone="critical">RISK {scenario.riskScore}/100</Tag>
              </div>
              <dl className="m-0 grid grid-cols-2 gap-[8px] text-caption">
                <div className="border border-border bg-surface px-[9px] py-[6px]">
                  <dt className="font-mono text-[10px] uppercase text-ink-muted">Observed runtime</dt>
                  <dd className="m-0 mt-[2px] font-mono text-code-sm text-ink">{scenario.agent}</dd>
                </div>
                <div className="border border-border bg-surface px-[9px] py-[6px]">
                  <dt className="font-mono text-[10px] uppercase text-ink-muted">Tetragon v1.8 hook</dt>
                  <dd className="m-0 mt-[2px] font-mono text-code-sm text-live">{scenario.hook}</dd>
                </div>
                <div className="col-span-2 border border-border bg-surface px-[9px] py-[6px]">
                  <dt className="font-mono text-[10px] uppercase text-ink-muted">Sanitized kernel lineage (printable())</dt>
                  <dd className="m-0 mt-[3px] break-all font-mono text-code-sm text-ink">{scenario.lineage}</dd>
                </div>
                <div className="col-span-2 border border-border bg-surface px-[9px] py-[6px]">
                  <dt className="font-mono text-[10px] uppercase text-ink-muted">Proposed sealed action</dt>
                  <dd className="m-0 mt-[2px] font-mono text-code-sm text-warning">{scenario.actionSubject}</dd>
                </div>
              </dl>
              <p className="m-0 text-caption leading-[18px] text-ink-muted">{scenario.sanitizedNote}</p>
            </div>

            <div className="mt-[12px] border-t border-border pt-[8px] font-mono text-[11px] text-ink-muted">
              <div>policy_id: <span className="text-ink">{scenario.policyId}</span></div>
              <div>challenge_hex: <span className="text-live">{scenario.challengeHex}</span></div>
            </div>
          </div>

          {/* Right: Interactive Four-Eyes State Machine */}
          <div className="flex flex-col justify-between border border-border bg-surface-sunken p-[16px] lg:col-span-7">
            <div className="space-y-[12px]">
              <div className="flex flex-wrap items-center justify-between gap-[10px] border-b border-border pb-[10px]">
                <div>
                  <div className="font-mono text-label uppercase text-ink-muted">Enforcement Gate State</div>
                  <div className="mt-[2px] font-mono text-subtitle text-ink">
                    {gateState === 'open' && 'MONITOR_ONLY · AWAITING OPERATOR A'}
                    {gateState === 'pending_second_seal' && 'PENDING_SECOND_SEAL · AWAITING OPERATOR B'}
                    {gateState === 'consumed' && 'SEALED & CONSUMED · ACTION AUTHORIZED'}
                  </div>
                </div>
                <div className={cx('px-[10px] py-[6px] font-mono text-label uppercase', stampClass)}>
                  {gateState === 'consumed' ? '✓ DUAL-SEALED' : 'SEAL REQUIRED'}
                </div>
              </div>

              <div className="grid grid-cols-1 gap-[8px] sm:grid-cols-2">
                <button
                  type="button"
                  onClick={tryAiAutoEnforce}
                  className="border border-danger bg-danger-soft px-[10px] py-[8px] text-left font-mono text-code-sm text-danger hover:bg-surface-raised rounded-sm"
                >
                  1. AI Agent tries auto-enforce
                </button>
                <button
                  type="button"
                  onClick={requestSealOperatorA}
                  className="border border-warning bg-warning-soft px-[10px] py-[8px] text-left font-mono text-code-sm text-warning hover:bg-surface-raised rounded-sm"
                >
                  2. Operator A requests seal
                </button>
                <button
                  type="button"
                  onClick={trySelfCosign}
                  className="border border-danger bg-surface px-[10px] py-[8px] text-left font-mono text-code-sm text-danger hover:bg-surface-raised rounded-sm"
                >
                  3. Operator A tries self-approval
                </button>
                <button
                  type="button"
                  onClick={cosignOperatorB}
                  className="border border-success bg-success-soft px-[10px] py-[8px] text-left font-mono text-code-sm text-success hover:bg-surface-raised rounded-sm"
                >
                  4. Operator B cosigns (P-256)
                </button>
              </div>

              <div className="flex flex-wrap items-center justify-between gap-[8px]">
                <button
                  type="button"
                  onClick={tryReplay}
                  className="border border-border-strong bg-surface px-[10px] py-[5px] font-mono text-code-sm text-ink hover:bg-surface-raised rounded-sm"
                >
                  5. Attempt replay of consumed seal
                </button>
                <button
                  type="button"
                  onClick={() => selectScenario(scenarioId)}
                  className="border border-border bg-transparent px-[10px] py-[5px] font-mono text-code-sm text-ink-muted hover:border-border-strong hover:text-ink rounded-sm"
                >
                  Reset gate
                </button>
              </div>

              <div className="space-y-[6px] border-t border-border pt-[10px]" aria-live="polite">
                <div className="font-mono text-label uppercase text-ink-muted">Live Gate &amp; Audit Chain Verdicts</div>
                {logs.map((entry) => (
                  <div key={entry.id} className="border border-border bg-surface px-[10px] py-[7px] text-caption">
                    <div className="flex flex-wrap items-center justify-between gap-[6px]">
                      <Tag tone={entry.tone}>{entry.code}</Tag>
                      <span className="font-mono text-[11px] text-live">{entry.invariant}</span>
                    </div>
                    <p className="mt-[4px] mb-0 leading-[18px] text-ink">{entry.detail}</p>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      </Panel>
    </section>
  )
}
