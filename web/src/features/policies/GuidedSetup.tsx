import { type FormEvent, useEffect, useRef, useState } from 'react'
import { messageOf } from '@/api/hooks/loadable'
import { useClient } from '@/api/provider'
import { Button, ButtonLink } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { type Activity, type Scope, type WatchSettings, watchPathProblem, watchPolicy } from '@/domain/watchPolicy'
import { Dialog } from './EnforceDialog'
import { type GuidedDraft, LoadForm } from './LoadForm'

export function GuidedSetup({ initial }: { initial?: WatchSettings }) {
  const client = useClient()
  const [activity, setActivity] = useState<Activity>(initial?.activity ?? 'files')
  const [scope, setScope] = useState<Scope>(initial?.scope ?? 'exact')
  const [name, setName] = useState(initial?.name ?? '')
  const [path, setPath] = useState(initial?.path ?? '')
  const pathField = useRef<HTMLInputElement>(null)
  const pathProblem = path ? watchPathProblem(path, activity, scope) : undefined
  useEffect(() => { pathField.current?.setCustomValidity(pathProblem ?? '') }, [pathProblem])
  const [draft, setDraft] = useState<GuidedDraft>()
  const [busy, setBusy] = useState(false)
  const inFlight = useRef(false)

  async function review(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (inFlight.current || watchPathProblem(path, activity, scope)) return
    inFlight.current = true
    setBusy(true)
    const text = watchPolicy({ activity, scope, name, path })
    try {
      setDraft({ text, validation: await client.policies.validate(text) })
    } catch (err) {
      setDraft({ text, error: messageOf(err) })
    } finally {
      inFlight.current = false
      setBusy(false)
    }
  }
  if (draft) return <LoadForm guided={draft} onSettings={() => setDraft(undefined)} />
  const target = activity === 'files' ? 'files opened' : 'programs making TCP connections'
  const hint = scope === 'directory'
    ? 'Record ' + target + ' under this directory, including subdirectories.'
    : activity === 'files' ? 'Record opens of this file.' : 'Record TCP connections from this executable.'
  return (
    <Dialog title="Guided policy setup" sentence="Choose which activity to observe and where. You can inspect the generated policy before loading it in watch mode." watching busy={busy}>
      <form onSubmit={(event) => void review(event)}>
        <fieldset disabled={busy} className="m-0 flex min-w-0 flex-col gap-[16px] border-0 p-0">
          <legend className="sr-only">Observation settings</legend>
          <Field htmlFor="guide-activity" label="Activity to record">
            <Select id="guide-activity" value={activity} onChange={(event) => setActivity(event.target.value === 'connections' ? 'connections' : 'files')}>
              <option value="files">File opens</option><option value="connections">TCP connections</option>
            </Select>
          </Field>
          <Field htmlFor="guide-scope" label="Match">
            <Select id="guide-scope" value={scope} onChange={(event) => setScope(event.target.value === 'directory' ? 'directory' : 'exact')}>
              <option value="exact">An exact path</option><option value="directory">A directory</option>
            </Select>
          </Field>
          <Field htmlFor="guide-path" label="Absolute path">
            <TextInput id="guide-path" ref={pathField} mono required value={path} aria-invalid={pathProblem ? true : undefined}
              onChange={(event) => setPath(event.currentTarget.value)}
              placeholder={scope === 'directory' ? '/srv/app' : activity === 'files' ? '/srv/app/settings.json' : '/usr/bin/curl'} aria-describedby={pathProblem ? 'guide-path-problem guide-target' : 'guide-target'} />
            {pathProblem && <span id="guide-path-problem" role="alert" className="text-caption text-danger">{pathProblem}</span>}
            <span id="guide-target" className="text-caption text-ink-muted">{hint}</span>
          </Field>
          <Field htmlFor="guide-name" label="Policy name">
            <TextInput id="guide-name" mono required maxLength={63} value={name} onChange={(event) => setName(event.target.value)}
              placeholder={activity === 'files' ? 'watch-app-files' : 'watch-app-connections'} aria-describedby="guide-name-hint" />
            <span id="guide-name-hint" className="text-caption text-ink-muted">Use a short lowercase name to find this policy in Events and the audit log.</span>
          </Field>
          <div className="flex flex-wrap items-center gap-[12px]">
            <Button variant="primary" type="submit">Review policy</Button>
            <ButtonLink variant="outline" href="/policies">Cancel</ButtonLink>
          </div>
        </fieldset>
      </form>
    </Dialog>
  )
}
