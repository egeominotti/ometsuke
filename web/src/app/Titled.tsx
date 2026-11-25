import { type ReactNode, useEffect } from 'react'

/** What follows a page's title in the document's. */
export const TITLE_SUFFIX = ' · Ometsuke'

/** The page of a route: sets the document title to the mockup's title and ` · Ometsuke`. */
export function Titled({ title, children }: { title: string; children: ReactNode }) {
  useEffect(() => {
    document.title = `${title}${TITLE_SUFFIX}`
  }, [title])
  return children
}
