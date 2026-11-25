import { Button } from '@/components/Button'
import { useNotYet } from '@/components/NotYet'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { Desk } from './Desk'
import { KernelPolicies } from './KernelPolicies'
import { LatestEntries } from './LatestEntries'
import { Watch } from './Watch'

/** Overview (Main:25-149): the watch, the desk, the policies in the kernel and the latest entries. */
export function OverviewPage() {
  const notYet = useNotYet()
  return (
    <>
      <PageHeader seal={<SectionSeal char="見" size={32} />} title="Overview">
        {/* Choosing the window arrives with the plan that lets the API be asked for another. */}
        <Button variant="outline" onClick={notYet}>
          Last 15 minutes
        </Button>
      </PageHeader>
      <Watch />
      <div className="flex flex-wrap items-start gap-[16px]">
        <Desk />
        <KernelPolicies />
      </div>
      <LatestEntries />
    </>
  )
}
