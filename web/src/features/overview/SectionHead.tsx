import type { ReactNode } from 'react'
import { AppLink } from '@/components/AppLink'

/** The head of a section of the overview: its title and the link to its screen (Main:55-58). */
export function SectionHead({ title, to, link, children }: { title: string; to: string; link: string; children?: ReactNode }) {
  return (
    <div className="flex items-baseline gap-[12px]">
      <h2 className="m-0 grow text-subtitle">{title}</h2>
      {children}
      <AppLink href={to} className="text-[13px] leading-5">
        {link}
      </AppLink>
    </div>
  )
}
