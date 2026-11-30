import { useState } from 'react'
import { Link } from 'react-router'
import { cx, Panel, Tag } from '@/components/Primitives'
import { COMPLIANCE_FRAMEWORKS } from './complianceData'

const ENTERPRISE_CAPABILITIES = [
  {
    label: 'S3 Object Lock WORM',
    detail: 'Pure-stdlib AWS SigV4 scheduled & on-demand COMPLIANCE retention pushes.',
  },
  {
    label: 'Blast Radius Preview',
    detail: 'Analyzes 168h monitor telemetry for systemd/sshd/kubelet lockout hazards before enforce.',
  },
  {
    label: "Agent Dead-Man's Switch",
    detail: 'Auto-reverts newly enforced policies to monitor mode if hub heartbeats drop.',
  },
  {
    label: 'Air-Gap & GitOps Native',
    detail: 'Zero-internet Linux tarballs, verified Helm charts, and ArgoCD/Flux/Kustomize exports.',
  },
] as const

export function HomeComplianceSection() {
  const [activeId, setActiveId] = useState(COMPLIANCE_FRAMEWORKS[0].id)
  const active = COMPLIANCE_FRAMEWORKS.find((f) => f.id === activeId) ?? COMPLIANCE_FRAMEWORKS[0]

  return (
    <section id="compliance" aria-label="Enterprise governance and multi-framework compliance">
      <Panel ticks className="p-[22px] lg:p-[28px]">
        <div className="mb-[16px] flex flex-wrap items-end justify-between gap-[12px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="live">Multi-Framework Live Evidence</Tag>
              <Tag tone="success">Ed25519 Signed Exports</Tag>
              <Tag tone="info">Air-Gap Ready</Tag>
            </div>
            <h2 className="m-0 font-display text-[26px] font-medium leading-[32px] tracking-[-0.01em] text-ink lg:text-[30px] lg:leading-[36px]">
              Built for regulated fleets, auditors, and air-gapped Linux.
            </h2>
            <p className="m-0 max-w-[82ch] text-body text-ink-muted">
              Turn real-time Tetragon kernel telemetry into signed compliance posture reports, immutable S3 Object Lock
              WORM archives, and deterministic GitOps manifests — without surrendering production to a cloud SaaS.
            </p>
          </div>
          <Link
            to="/docs/enterprise-governance"
            className="inline-flex h-[34px] items-center border border-border-strong px-[14px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
          >
            Enterprise governance guide →
          </Link>
        </div>

        {/* Framework switcher */}
        <div className="mb-[14px] flex flex-wrap gap-[6px]" role="tablist" aria-label="Compliance frameworks">
          {COMPLIANCE_FRAMEWORKS.map((fw) => (
            <button
              key={fw.id}
              type="button"
              role="tab"
              aria-selected={fw.id === activeId}
              onClick={() => setActiveId(fw.id)}
              className={cx(
                'inline-flex h-[32px] items-center border px-[12px] font-mono text-code-sm uppercase tracking-[0.04em] rounded-sm',
                fw.id === activeId
                  ? 'border-live bg-surface-raised font-semibold text-ink'
                  : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
              )}
            >
              {fw.name}
            </button>
          ))}
        </div>

        <div className="border border-border bg-surface-sunken p-[16px]">
          <div className="mb-[12px] flex flex-wrap items-center justify-between gap-[8px] border-b border-border pb-[10px]">
            <div>
              <div className="font-mono text-label uppercase text-live">{active.scope}</div>
              <h3 className="mt-[2px] mb-0 text-title font-semibold text-ink">{active.name} · Live Runtime Mapping</h3>
            </div>
            <Tag tone="info">{active.badge}</Tag>
          </div>

          <p className="mt-0 mb-[14px] max-w-[84ch] text-body text-ink-muted">{active.summary}</p>

          <div className="grid grid-cols-1 gap-[10px] md:grid-cols-3">
            {active.controls.map((ctrl) => (
              <div key={ctrl.code} className="border border-border bg-surface p-[12px]">
                <div className="font-mono text-label uppercase text-success">{ctrl.code}</div>
                <div className="mt-[3px] text-caption font-semibold text-ink">{ctrl.title}</div>
                <p className="mt-[6px] mb-0 text-caption leading-[18px] text-ink-muted">{ctrl.evidence}</p>
              </div>
            ))}
          </div>

          <div className="mt-[12px] flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[10px]">
            <div className="flex flex-wrap items-center gap-[6px]">
              <span className="font-mono text-label uppercase text-ink-muted">Auditor artifacts:</span>
              {active.artifacts.map((art) => (
                <span key={art} className="border border-border bg-surface px-[8px] py-[2px] font-mono text-[11px] text-ink">
                  {art}
                </span>
              ))}
            </div>
            <span className="font-mono text-code-sm text-live">GET /api/v1/compliance/posture</span>
          </div>
        </div>

        <div className="mt-[14px] grid grid-cols-1 gap-[10px] sm:grid-cols-2 lg:grid-cols-4">
          {ENTERPRISE_CAPABILITIES.map((cap) => (
            <div key={cap.label} className="border border-border bg-surface-sunken p-[12px]">
              <div className="font-mono text-code-sm font-semibold text-ink">{cap.label}</div>
              <p className="mt-[4px] mb-0 text-caption leading-[18px] text-ink-muted">{cap.detail}</p>
            </div>
          ))}
        </div>
      </Panel>
    </section>
  )
}
