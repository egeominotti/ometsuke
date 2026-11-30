import { Link } from 'react-router'
import { Panel, Tag } from '@/components/Primitives'

export function NotFoundPage() {
  return (
    <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[72px] xl:px-[64px]">
      <Panel ticks className="w-full p-[28px] lg:p-[44px]">
        <div className="max-w-[64ch] space-y-[16px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone="warning">HTTP 404</Tag>
            <Tag tone="info">Route Not Found</Tag>
          </div>

          <h1 className="m-0 font-display text-[34px] font-medium leading-[40px] tracking-[-0.015em] text-ink lg:text-[44px] lg:leading-[50px]">
            This page does not exist.
          </h1>

          <p className="m-0 text-[15px] font-normal leading-[24px] text-ink-muted">
            The address you requested is not available on ometsuke.dev. Return to the product overview or request
            controlled access to the technical dossier.
          </p>

          <div className="flex flex-wrap items-center gap-[10px] pt-[8px]">
            <Link
              to="/"
              className="inline-flex h-[40px] items-center bg-accent px-[18px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
            >
              Return to overview
            </Link>
            <Link
              to="/access"
              className="inline-flex h-[40px] items-center border border-border-strong bg-surface px-[16px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
            >
              Technical dossier access
            </Link>
          </div>
        </div>
      </Panel>
    </div>
  )
}
