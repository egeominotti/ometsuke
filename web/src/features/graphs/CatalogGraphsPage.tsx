import { usePending } from '@/api/hooks/usePending'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

const CRUMB = { label: 'Decision graphs', to: '/graphs' }

/** Curated decision graph templates embedded in Ometsuke. */
export function CatalogGraphsPage() {
  const catalog = usePending(['catalog', 'graphs'], (c) => c.catalog.graphs())
  return (
    <>
      <PageHeader seal={<SectionSeal icon="decision" size={32} />} title="Graph catalog" crumb={CRUMB} />
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Curated decision graph definitions compiled against CEL. Save a template YAML into the directory passed to <code className="font-mono text-code-sm">-graphs</code> to activate it alongside the embedded graph.
      </p>
      {catalog.status === 'loading' && <StatePanel state="loading">Reading graph catalog</StatePanel>}
      {catalog.status === 'unavailable' && <StatePanel state="empty">{catalog.why.text}</StatePanel>}
      {catalog.status === 'error' && (
        <StatePanel state="error" onRetry={() => catalog.retry()}>
          {catalog.message}
        </StatePanel>
      )}
      {catalog.status === 'ready' && (
        <div className="flex flex-col gap-[12px]">
          {catalog.data.map((graph) => (
            <Panel key={graph.id} as="article" aria-label={printable(graph.title)} className="flex flex-col items-start gap-[10px] p-[20px]">
              <div className="flex flex-wrap items-center gap-[10px]">
                <h2 className="m-0 text-subtitle">{printable(graph.title)}</h2>
                <Tag tone="live">rev {String(graph.revision)}</Tag>
                <span className="font-mono text-code-sm text-ink-muted">{printable(graph.name)}</span>
              </div>
              <p className="m-0 max-w-[72ch] text-ink-muted">{printable(graph.summary)}</p>
              <details className="w-full">
                <summary className="cursor-pointer text-[13px] text-link">View YAML definition</summary>
                <pre className="mt-[10px] max-h-[360px] overflow-auto border border-border bg-bg p-[12px] font-mono text-code-sm text-ink">
                  {printable(graph.yaml)}
                </pre>
              </details>
            </Panel>
          ))}
        </div>
      )}
    </>
  )
}
