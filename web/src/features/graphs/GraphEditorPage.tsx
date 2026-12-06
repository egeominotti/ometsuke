import { useState } from 'react'
import { useSearchParams } from 'react-router'
import { usePending } from '@/api/hooks/usePending'
import { AppLink } from '@/components/AppLink'
import { Field, Select } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { EditorWorkspace } from './GraphEditorWorkspace'

const CRUMB = { label: 'Decision graphs', to: '/graphs' }

/** Interactive visual & YAML Decision Graph Editor with human-sealed saves (J-9). */
export function GraphEditorPage() {
  const [params, setParams] = useSearchParams()
  const [savedNote, setSavedNote] = useState('')
  const [saveCount, setSaveCount] = useState(0)
  const graphsView = usePending(['graphs', 'view', undefined], (c) => c.graphs.view())
  const available = graphsView.status === 'ready' ? graphsView.data.graphs.map((g) => g.name) : []
  const graphName = params.get('graph') ?? available[0] ?? ''
  const source = usePending(['graphs', 'source', graphName], (c) => c.graphs.source(graphName), graphName !== '')
  const unloadedGraph = graphsView.status === 'ready' && graphName !== '' && !available.includes(graphName)

  function selectGraph(name: string) {
    setSavedNote('')
    setParams({ graph: name })
  }

  return (
    <>
      <PageHeader seal={<SectionSeal icon="decision" size={32} />} title="Graph editor" crumb={CRUMB}>
        <AppLink href={graphName ? '/graphs/compare?graph=' + encodeURIComponent(graphName) : '/graphs/compare'}>Compare</AppLink>
        <AppLink href="/graphs/catalog">Catalog</AppLink>
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Edit decision graph steps, expressions, thresholds and AI investigation branches, preview the compiled DAG, and seal a new revision
        to hot-reload evaluators.
      </p>
      {savedNote && (
        <Notice title="Revision saved" role="status">
          {savedNote}
        </Notice>
      )}
      {graphName === '' && graphsView.status === 'loading' && <StatePanel state="loading">Reading loaded graphs</StatePanel>}
      {graphName === '' && graphsView.status === 'unavailable' && <StatePanel state="empty">{graphsView.why.text}</StatePanel>}
      {graphName === '' && graphsView.status === 'error' && (
        <StatePanel state="error" onRetry={() => graphsView.retry()}>
          {graphsView.message}
        </StatePanel>
      )}
      {graphName === '' && graphsView.status === 'ready' && <StatePanel state="empty">No decision graph is loaded.</StatePanel>}
      {graphName !== '' && source.status === 'loading' && <StatePanel state="loading">Reading graph source</StatePanel>}
      {graphName !== '' && source.status === 'error' && (
        <>
          <StatePanel state="error" onRetry={() => source.retry()}>
            {source.message}
          </StatePanel>
          <Panel as="section" aria-label="Graph recovery options" className="flex flex-col items-start gap-[12px] p-[20px]">
            <p className="m-0 text-ink-muted">
              {unloadedGraph
                ? `Graph ${printable(graphName)} is not currently loaded on this hub. Choose a loaded graph below or browse the catalog.`
                : `Could not open graph ${printable(graphName)}. Choose another loaded graph or browse the catalog.`}
            </p>
            {available.length > 0 && (
              <div className="w-full max-w-[360px]">
                <Field label="Open a loaded graph" htmlFor="editor-recovery-select">
                  <Select
                    id="editor-recovery-select"
                    value=""
                    onChange={(e) => {
                      if (e.target.value) selectGraph(e.target.value)
                    }}
                  >
                    <option value="">Select a loaded graph</option>
                    {available.map((n) => (
                      <option key={n} value={n}>
                        {printable(n)}
                      </option>
                    ))}
                  </Select>
                </Field>
              </div>
            )}
            <div className="flex flex-wrap gap-[16px]">
              <AppLink href="/graphs/catalog">Browse graph catalog</AppLink>
              <AppLink href="/graphs">Return to decision graphs</AppLink>
            </div>
          </Panel>
        </>
      )}
      {graphName !== '' && source.status === 'unavailable' && <StatePanel state="empty">{source.why.text}</StatePanel>}
      {graphName !== '' && source.status === 'ready' && (
        <EditorWorkspace
          key={`${source.data.name}@${String(source.data.revision)}#${String(saveCount)}`}
          initial={source.data}
          available={available.length > 0 ? available : [source.data.name]}
          onSelectGraph={selectGraph}
          onClearSaved={() => setSavedNote('')}
          onSaved={(message) => {
            setSavedNote(message)
            setSaveCount((count) => count + 1)
          }}
        />
      )}
    </>
  )
}
