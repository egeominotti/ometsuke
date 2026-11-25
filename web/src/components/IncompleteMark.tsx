import { IncompleteIcon } from './icons/generated'

/**
 * The warning diamond of an entry that arrived with something missing (Events:77 at 16px, :86 at 14px):
 * an image named by `label`, with the label as its `<title>` so the hover says it too. The generated
 * icon draws inside; it takes no children, so the image and its title are the svg around it.
 */
export function IncompleteMark({ label, size = 16, decorative = false }: { label: string; size?: 14 | 16; decorative?: boolean }) {
  return (
    <svg
      width={size}
      height={size}
      className="text-warning"
      {...(decorative ? { 'aria-hidden': true } : { role: 'img', 'aria-label': label })}
    >
      {!decorative && <title>{label}</title>}
      <IncompleteIcon size={size} />
    </svg>
  )
}
