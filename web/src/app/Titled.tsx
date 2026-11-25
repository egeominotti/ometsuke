import { type ReactNode, useEffect } from 'react'

/** The page of a route: sets the document title to the mockup's title and ` · Ometsuke`. */
export function Titled({ title, children }: { title: string; children: ReactNode }) {
  useEffect(() => {
    document.title = `${title} · Ometsuke`
  }, [title])
  return children
}
