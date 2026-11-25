/** What the status line says while a seal is on its way: leaving does not take it back. */
export const RECORDING = 'Recording the seal. It is kept even if you leave this page.'

/**
 * The line beside a seal's buttons: visible while the seal is on its way, then the API's answer
 * when it did not record it. Idle, the live region is out of the flow (absolute) and empty, so the
 * panel looks as the mockup draws it; the same element is kept, so its change is announced.
 */
export function SealStatus({ busy, failure }: { busy: boolean; failure?: string }) {
  return (
    <>
      <p role="status" className={busy ? 'm-0 text-caption text-ink-muted' : 'sr-only'}>
        {busy ? RECORDING : ''}
      </p>
      {failure !== undefined && <SealAlert message={failure} />}
    </>
  )
}

/** Why a seal was not recorded, under the field it is about (`id` names it for `aria-describedby`). */
export function SealAlert({ id, message }: { id?: string; message: string }) {
  return (
    <p id={id} role="alert" className="m-0 text-danger">
      {message}
    </p>
  )
}
