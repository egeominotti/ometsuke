import { Component, type ReactNode } from 'react'

export interface ErrorBoundaryProps {
  /** What is drawn instead of the children once they failed; `retry` draws them again, mounted anew. */
  fallback: (retry: () => void) => ReactNode
  /** Called before the children are drawn again, to drop what made them fail. */
  onRetry?: () => void
  /** A failure is forgotten when this changes (the address's path): the next page starts clean. */
  resetKey?: unknown
  children: ReactNode
}

interface State {
  failed: boolean
  resetKey: unknown
  /** Grows on every retry, so the children are mounted anew and keep no state of the failed draw. */
  attempt: number
}

/**
 * Catches an error thrown while its children draw, so a part of the console that fails leaves the
 * rest standing. React reports the error on the console itself (createRoot's onCaughtError).
 */
export class ErrorBoundary extends Component<ErrorBoundaryProps, State> {
  override state: State = { failed: false, resetKey: this.props.resetKey, attempt: 0 }

  static getDerivedStateFromError(): Partial<State> {
    return { failed: true }
  }

  // Unlike a `key`, this leaves children that did not fail mounted, with their focus and state.
  static getDerivedStateFromProps(props: ErrorBoundaryProps, state: State): Partial<State> | null {
    return Object.is(props.resetKey, state.resetKey) ? null : { failed: false, resetKey: props.resetKey }
  }

  private readonly retry = (): void => {
    this.props.onRetry?.()
    this.setState(({ attempt }) => ({ failed: false, attempt: attempt + 1 }))
  }

  override render(): ReactNode {
    if (this.state.failed) return this.props.fallback(this.retry)
    return <ErrorBoundaryAttempt key={this.state.attempt}>{this.props.children}</ErrorBoundaryAttempt>
  }
}

function ErrorBoundaryAttempt({ children }: { children: ReactNode }) {
  return children
}
