import type { AnchorHTMLAttributes } from 'react'
import { Link, useInRouterContext } from 'react-router'
import { isAppHref } from '../domain/links'

type AppLinkProps = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & { href: string }

/**
 * A link that stays inside the interface. A path of this application goes through the router, so
 * the page does not reload; a place on the page, or a path outside a router, is a plain anchor.
 * Any other address (another origin, a scheme, what the URL parser turns into another host) may
 * come from data, a view model or a model's words, so it is never followed: its words are shown
 * alone, in the link's look.
 */
export function AppLink({ href, children, className, ...props }: AppLinkProps) {
  const inRouter = useInRouterContext()
  if (!isAppHref(href)) return <span className={className}>{children}</span>
  if (inRouter && href.startsWith('/')) {
    return (
      <Link to={href} className={className} {...props}>
        {children}
      </Link>
    )
  }
  return (
    <a href={href} className={className} {...props}>
      {children}
    </a>
  )
}
