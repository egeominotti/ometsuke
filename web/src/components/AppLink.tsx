import type { AnchorHTMLAttributes } from 'react'
import { Link, useInRouterContext } from 'react-router'

type AppLinkProps = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & { href: string }

/**
 * A link that stays inside the page: a path of this application goes through the router, so the
 * page does not reload; anything else (an anchor, another origin, a render outside a router) is
 * a plain anchor.
 */
export function AppLink({ href, children, ...props }: AppLinkProps) {
  const inRouter = useInRouterContext()
  if (inRouter && href.startsWith('/') && !href.startsWith('//')) {
    return (
      <Link to={href} {...props}>
        {children}
      </Link>
    )
  }
  return (
    <a href={href} {...props}>
      {children}
    </a>
  )
}
