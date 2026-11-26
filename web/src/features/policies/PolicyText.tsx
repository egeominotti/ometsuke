import { useNavigate } from 'react-router'
import { Button } from '@/components/Button'
import { printable } from '@/domain/ids'
import { yamlSegments } from '@/domain/yaml'

interface Run {
  text: string
  muted: boolean
}

/**
 * The text as runs, as the mockup writes its `<pre>` (PolicyDetail:44-72): each muted part is its
 * own run and everything between two muted parts, line breaks included, is one run, so the page has
 * the mockup's text nodes. Every part is shown through `printable`: the text is the API's data.
 */
function runs(text: string): Run[] {
  const out: Run[] = []
  const add = (part: string, muted: boolean) => {
    const last = out.at(-1)
    if (!muted && last !== undefined && !last.muted) last.text += part
    else out.push({ text: part, muted })
  }
  yamlSegments(text).forEach((line, index) => {
    if (index > 0) add('\n', false)
    for (const segment of line) add(printable(segment.text), segment.muted)
  })
  return out.filter((run) => run.text !== '')
}

/** What was loaded (PolicyDetail:38-73): the policy's text as the kernel has it, never edited here. */
export function PolicyText({ name, text, meta }: { name: string; text: string; meta: string }) {
  const navigate = useNavigate()
  return (
    <section aria-label="Policy text" className="flex min-w-0 flex-[3_1_480px] flex-col gap-[12px]">
      <div className="flex flex-wrap items-baseline gap-[12px]">
        <h2 className="m-0 grow text-subtitle">What was loaded</h2>
        <span className="text-caption text-ink-muted">{printable(meta)}</span>
        <Button variant="outline" size={28} disabled={text === ''} onClick={() => void navigate('/policies/load?copy=' + encodeURIComponent(name))}>
          Edit a copy
        </Button>
      </div>
      <pre className="m-0 overflow-x-auto border border-border bg-surface-sunken px-[20px] py-[16px] font-mono text-code text-ink">
        {runs(text).map((run, index) =>
          run.muted ? (
            <span key={index} className="text-ink-muted">
              {run.text}
            </span>
          ) : (
            run.text
          ),
        )}
      </pre>
    </section>
  )
}
