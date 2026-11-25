import { useEffect, useRef } from 'react'
import { NavigationType, useLocation, useNavigationType } from 'react-router'
import { TITLE_SUFFIX } from './Titled'

/**
 * Tells keyboard and screen reader users that the page changed: on a new path the focus moves to
 * the page (`#page`, which takes it without a tab stop) and its title is said in a polite live
 * region. Not on the first load, and not on a redirect (a replace, such as `/tree` opening the first
 * container). A control of the page that changed the address itself (the tree's chooser) keeps
 * the focus. It stands after the routes, so their titles are set when it reads one.
 */
export function RouteAnnouncer() {
  const { pathname } = useLocation()
  const type = useNavigationType()
  const previous = useRef(pathname)
  const region = useRef<HTMLParagraphElement>(null)

  useEffect(() => {
    if (previous.current === pathname) return
    previous.current = pathname
    if (type === NavigationType.Replace) return
    const page = document.getElementById('page')
    const active = document.activeElement
    const stays = page !== null && active !== null && active !== page && page.contains(active)
    if (page !== null && !stays) page.focus()
    if (region.current !== null) region.current.textContent = document.title.endsWith(TITLE_SUFFIX) ? document.title.slice(0, -TITLE_SUFFIX.length) : document.title
  }, [pathname, type])

  // A live region without the status role: the one status of the page stays the "Not available yet" announcer.
  return <p ref={region} id="route-announcer" aria-live="polite" aria-atomic="true" className="sr-only" />
}
