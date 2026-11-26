import { usePending } from '@/api/hooks/usePending'
import { ButtonLink } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { SectionSeal } from '@/components/SectionSeal'
import { Access } from './Access'
import { Judgment } from './Judgment'
import { Links } from './Links'

const TITLE = 'Settings'

function Header() {
  return <PageHeader seal={<SectionSeal icon="settings" size={32} />} title={TITLE}>
    <ButtonLink variant="outline" href="/settings/providers">Model providers</ButtonLink>
  </PageHeader>
}

/**
 * Settings (Settings:25-84): what Ometsuke talks to, how it judges and what it keeps. The page
 * shows what is in force and changes nothing; it never shows a secret, only where one comes from.
 */
export function SettingsPage() {
  const view = usePending(['settings', 'read'], (c) => c.settings.read())
  return (
    <PageStates view={view} area="settings" seal="settings" title={TITLE} header={<Header />} reading="Reading the settings">
      {({ links, linksNote, judgment, access }) => (
        <>
          <Header />
          <Links links={links} note={linksNote} />
          <div className="flex flex-wrap items-start gap-[16px]">
            <Judgment judgment={judgment} />
            <Access access={access} />
          </div>
        </>
      )}
    </PageStates>
  )
}
