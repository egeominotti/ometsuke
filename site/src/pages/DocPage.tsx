import { useEffect, useState } from 'react'
import { Link, useLocation, useParams } from 'react-router'
import { DocProse } from '@/components/DocProse'
import { cx, Panel, SectionSeal, Tag, ThemeScreenshot } from '@/components/Primitives'
import { InteractiveConsole, type SandboxTab } from '@/components/sandbox/InteractiveConsole'
import { type ScenarioId, ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_DOCS, DOC_BY_SLUG, REPO_URL } from '@/data/content'
import { OpenIcon } from '@/generated/icons'

const DOC_SANDBOX_TAB: Record<string, SandboxTab> = {
  installation: 'isometric',
  'fleet-and-auth': 'isometric',
  operations: 'isometric',
  'architecture/overview': 'isometric',
  'architecture/runtime': 'kernel',
  forensics: 'kernel',
  'workload-egress': 'kernel',
  'threat-investigation': 'events',
  'decision-graph': 'decision',
  'autonomous-protection': 'decision',
}

const DOC_SCENARIO_ID: Record<string, ScenarioId> = {
  installation: 'pq-reverse-rpc',
  'fleet-and-auth': 'pq-reverse-rpc',
  operations: 'pq-reverse-rpc',
  'architecture/overview': 'ai-prompt-injection',
  'architecture/runtime': 'ai-prompt-injection',
  forensics: 'fileless-dfir',
  'workload-egress': 'ai-prompt-injection',
  'threat-investigation': 'ai-prompt-injection',
  'decision-graph': 'ai-prompt-injection',
  'autonomous-protection': 'mcp-read-only',
}

export function DocPage() {
  const params = useParams()
  const slug = (params['*'] || 'installation').replace(/\/+$/, '') || 'installation'
  const doc = DOC_BY_SLUG.get(slug)
  const { hash } = useLocation()
  const [activeId, setActiveId] = useState<string>('')
  const [shotIdx, setShotIdx] = useState(0)
  const sandboxTab = DOC_SANDBOX_TAB[slug]
  const scenarioId = DOC_SCENARIO_ID[slug]
  const [previewMode, setPreviewMode] = useState<'interactive' | 'simulator' | 'captures'>(
    sandboxTab ? 'interactive' : 'captures',
  )

  useEffect(() => {
    setShotIdx(0)
    setPreviewMode(DOC_SANDBOX_TAB[slug] ? 'interactive' : 'captures')
  }, [slug])

  useEffect(() => {
    if (!doc) return
    document.title = `${doc.title} — Ometsuke Docs`
    if (hash) {
      const target = document.getElementById(hash.slice(1))
      target?.scrollIntoView()
    } else {
      window.scrollTo({ top: 0 })
    }
  }, [doc, hash])

  useEffect(() => {
    if (!doc || doc.headings.length === 0) return
    const ids = doc.headings.map((h) => h.id)
    setActiveId(ids[0] ?? '')
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            setActiveId(entry.target.id)
            break
          }
        }
      },
      { rootMargin: '-72px 0px -70% 0px', threshold: 0 },
    )
    for (const id of ids) {
      const el = document.getElementById(id)
      if (el) observer.observe(el)
    }
    return () => observer.disconnect()
  }, [doc])

  if (!doc) {
    return (
      <div className="mx-auto max-w-[920px] p-[28px]">
        <Panel ticks className="p-[24px]">
          <Tag tone="warning">Not found</Tag>
          <h1 className="mt-[10px] mb-[8px] font-display text-heading font-medium text-ink">
            Document not found: {slug}
          </h1>
          <p className="mb-[16px] text-body text-ink-muted">
            The requested guide does not exist in this revision. Return to the installation guide or use ⌘K search.
          </p>
          <Link to="/docs/installation" className="text-body-strong text-link">
            Go to Installation &amp; Quickstart →
          </Link>
        </Panel>
      </div>
    )
  }

  const index = ALL_DOCS.findIndex((d) => d.slug === doc.slug)
  const prev = index > 0 ? ALL_DOCS[index - 1] : undefined
  const next = index >= 0 && index < ALL_DOCS.length - 1 ? ALL_DOCS[index + 1] : undefined

  return (
    <div className="mx-auto flex w-full max-w-[1220px] items-start gap-[24px] px-[20px] py-[24px] lg:px-[32px]">
      <article className="min-w-0 flex-1 space-y-[20px]">
        <Panel ticks className="p-[22px]">
          <div className="flex items-start gap-[14px]">
            <SectionSeal kind={doc.icon} />
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-[8px] text-caption text-ink-muted">
                <span className="text-label uppercase tracking-[0.06em]">{doc.section}</span>
                <span>·</span>
                <span className="font-mono text-code-sm">{doc.readMinutes} min read</span>
                <span>·</span>
                <a
                  href={`${REPO_URL}/blob/main/${doc.source}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-[4px] font-mono text-code-sm text-link"
                >
                  <span>{doc.source}</span>
                  <OpenIcon size={11} />
                </a>
              </div>
              <h1 className="mt-[4px] mb-[6px] font-display text-[28px] font-medium leading-[34px] text-ink">
                {doc.title}
              </h1>
              <p className="m-0 text-body text-ink-muted">{doc.summary}</p>
            </div>
          </div>
        </Panel>

        {(sandboxTab || scenarioId || (doc.screenshots && doc.screenshots.length > 0)) && (
          <div className="space-y-[10px]">
            {(sandboxTab || scenarioId) && (
              <div className="flex flex-wrap items-center justify-between gap-[8px]">
                <span className="text-label uppercase tracking-[0.06em] text-ink-muted">Interactive Guide Lab</span>
                <div className="flex flex-wrap items-center gap-[6px]">
                  {sandboxTab && (
                    <button
                      type="button"
                      aria-pressed={previewMode === 'interactive'}
                      onClick={() => setPreviewMode('interactive')}
                      className={cx(
                        'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
                        previewMode === 'interactive'
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-border bg-surface text-ink-muted hover:text-ink',
                      )}
                    >
                      Interactive Dashboard
                    </button>
                  )}
                  {scenarioId && (
                    <button
                      type="button"
                      aria-pressed={previewMode === 'simulator'}
                      onClick={() => setPreviewMode('simulator')}
                      className={cx(
                        'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
                        previewMode === 'simulator'
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-border bg-surface text-ink-muted hover:text-ink',
                      )}
                    >
                      Isometric Scenario Simulator
                    </button>
                  )}
                  {doc.screenshots && doc.screenshots.length > 0 && (
                    <button
                      type="button"
                      aria-pressed={previewMode === 'captures'}
                      onClick={() => setPreviewMode('captures')}
                      className={cx(
                        'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
                        previewMode === 'captures'
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-border bg-surface text-ink-muted hover:text-ink',
                      )}
                    >
                      Real Linux Captures
                    </button>
                  )}
                </div>
              </div>
            )}

            {scenarioId && previewMode === 'simulator' ? (
              <ScenarioSimulator key={`sim-${slug}`} initialScenario={scenarioId} />
            ) : sandboxTab && previewMode === 'interactive' ? (
              <InteractiveConsole key={slug} initialTab={sandboxTab} />
            ) : (
              doc.screenshots &&
              doc.screenshots.length > 0 && (
                <div className="space-y-[8px]">
                  {doc.screenshots.length > 1 && (
                    <div className="flex flex-wrap items-center gap-[6px]">
                      <span className="mr-[4px] text-label uppercase tracking-[0.06em] text-ink-muted">Console views</span>
                      {doc.screenshots.map((s, idx) => (
                        <button
                          key={s.base}
                          type="button"
                          onClick={() => setShotIdx(idx)}
                          className={cx(
                            'border px-[10px] py-[4px] text-label uppercase tracking-[0.06em] rounded-sm',
                            idx === shotIdx
                              ? 'border-live bg-surface-raised text-ink'
                              : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                          )}
                        >
                          {s.base.replace(/-/g, ' ')}
                        </button>
                      ))}
                    </div>
                  )}
                  <ThemeScreenshot
                    base={(doc.screenshots[shotIdx] ?? doc.screenshots[0]).base}
                    caption={(doc.screenshots[shotIdx] ?? doc.screenshots[0]).caption}
                  />
                </div>
              )
            )}
          </div>
        )}

        <Panel className="p-[22px] lg:p-[28px]">
          <DocProse html={doc.html} />
        </Panel>

        <nav aria-label="Adjacent guides" className="grid grid-cols-1 gap-[12px] sm:grid-cols-2">
          {prev ? (
            <Link to={`/docs/${prev.slug}`} className="group block border border-border bg-surface p-[14px] hover:border-live">
              <div className="text-label uppercase tracking-[0.06em] text-ink-muted">← Previous</div>
              <div className="mt-[4px] text-subtitle text-ink group-hover:text-link">{prev.title}</div>
            </Link>
          ) : (
            <div />
          )}
          {next && (
            <Link to={`/docs/${next.slug}`} className="group block border border-border bg-surface p-[14px] text-right hover:border-live">
              <div className="text-label uppercase tracking-[0.06em] text-ink-muted">Next →</div>
              <div className="mt-[4px] text-subtitle text-ink group-hover:text-link">{next.title}</div>
            </Link>
          )}
        </nav>
      </article>

      {doc.headings.length > 0 && (
        <aside aria-label="On this page" className="sticky top-[72px] hidden w-[224px] shrink-0 xl:block">
          <Panel className="p-[14px]">
            <div className="mb-[10px] text-label uppercase tracking-[0.06em] text-ink-muted">On this page</div>
            <ul className="m-0 list-none space-y-[4px] border-l border-border p-0">
              {doc.headings.map((h) => {
                const active = activeId === h.id
                return (
                  <li key={h.id}>
                    <a
                      href={`#${h.id}`}
                      className={cx(
                        'block border-l-2 py-[3px] text-[12.5px] leading-[17px] -ml-[1px]',
                        h.depth === 3 ? 'pl-[18px]' : 'pl-[10px]',
                        active
                          ? 'border-live font-semibold text-ink'
                          : 'border-transparent text-ink-muted hover:text-ink',
                      )}
                    >
                      {h.text}
                    </a>
                  </li>
                )
              })}
            </ul>
          </Panel>
        </aside>
      )}
    </div>
  )
}
