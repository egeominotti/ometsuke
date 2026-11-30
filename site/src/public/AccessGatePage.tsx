import { Link } from 'react-router'
import { Panel, Tag } from '@/components/Primitives'

const RESTRICTED_ITEMS = [
  {
    title: 'Architecture & Threat Model Dossier',
    detail: 'System boundaries, trust assumptions, network topology, and deployment hardening procedures.',
  },
  {
    title: 'Runtime Policy & Governance Sets',
    detail: 'Curated operating system controls, workload egress boundaries, and AI agent containment profiles.',
  },
  {
    title: 'Formal Verification Artifacts',
    detail: 'Mathematical safety models covering dual approvals, transport identity, and tamper-evident audit chains.',
  },
  {
    title: 'Evaluation Packages & Offline Bundles',
    detail: 'Signed Linux binaries, cluster manifests, and air-gapped installation bundles for staging pilots.',
  },
] as const

export function AccessGatePage() {
  const mailto = `mailto:hello@ometsuke.dev?subject=${encodeURIComponent(
    'Ometsuke Technical Dossier Access Request',
  )}&body=${encodeURIComponent(
    'Hello Ometsuke team,\n\nWe would like to request access to the technical dossier and discuss a staging evaluation.\n\nOrganization:\nRole:\nFleet environment:\n',
  )}`

  return (
    <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
      <Panel ticks className="w-full p-[28px] lg:p-[40px]">
        <div className="grid grid-cols-1 gap-[28px] lg:grid-cols-12">
          <div className="space-y-[16px] lg:col-span-6">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="warning">Access Controlled</Tag>
              <Tag tone="info">Released Upon Approval</Tag>
            </div>

            <h1 className="m-0 font-display text-[34px] font-medium leading-[40px] tracking-[-0.015em] text-ink lg:text-[42px] lg:leading-[48px]">
              Technical documentation is unlocked on request.
            </h1>

            <p className="m-0 max-w-[60ch] text-[15px] font-normal leading-[24px] text-ink-muted">
              Internal architecture details, runtime control catalogs, formal verification proofs, and evaluation
              packages are not published openly. Access is granted selectively to qualified security teams and pilot
              partners.
            </p>

            <div className="flex flex-wrap items-center gap-[10px] pt-[6px]">
              <a
                href={mailto}
                className="inline-flex h-[40px] items-center bg-accent px-[18px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
              >
                Request dossier access
              </a>
              <Link
                to="/#pilot"
                className="inline-flex h-[40px] items-center border border-border-strong bg-surface px-[16px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
              >
                Scope a 14-day pilot
              </Link>
              <Link
                to="/"
                className="inline-flex h-[40px] items-center border border-border bg-transparent px-[16px] text-body-strong text-link hover:border-border-strong hover:text-ink rounded-sm"
              >
                Return to overview
              </Link>
            </div>
            <div className="font-mono text-code-sm text-ink-muted">
              Direct contact: <a href={mailto}>hello@ometsuke.dev</a>
            </div>
          </div>

          <div className="lg:col-span-6">
            <div className="mb-[12px] font-mono text-label uppercase text-ink-muted">Included Once Approved</div>
            <div className="grid grid-cols-1 gap-[12px] sm:grid-cols-2">
              {RESTRICTED_ITEMS.map((item) => (
                <div key={item.title} className="border border-border bg-surface-sunken p-[16px]">
                  <div className="text-subtitle text-ink">{item.title}</div>
                  <p className="mt-[6px] mb-0 text-body leading-[20px] text-ink-muted">{item.detail}</p>
                </div>
              ))}
            </div>
          </div>
        </div>
      </Panel>
    </div>
  )
}
