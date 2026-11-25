import type { ButtonHTMLAttributes } from 'react'
import { cx } from './cx'

/**
 * A button drawn as a link inside a line of text: "Try again" beside a failure in a footer,
 * "Clear" beside a filter. It takes the type of the line it stands in.
 */
export function TextButton({ className, type = 'button', ...props }: ButtonHTMLAttributes<HTMLButtonElement>) {
  return <button type={type} className={cx('cursor-pointer border-0 bg-transparent p-0 text-link underline [font:inherit]', className)} {...props} />
}

/** The retry beside a failure that stands inside a line of text. */
export function InlineRetry({ onRetry }: { onRetry: () => void }) {
  return <TextButton onClick={onRetry}>Try again</TextButton>
}
