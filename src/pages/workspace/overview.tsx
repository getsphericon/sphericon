import { Box, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useDeferredValue } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ReportPeriodInput } from '../../components/ReportPeriodInput.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { getSiteSetupChecklistGetSuspenseQueryOptions } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { periodSearch, reportPeriodOf } from '../../utils/reportPeriod.ts'
import { FiguresBlock } from './FiguresBlock.tsx'
import { RevenueBlock } from './RevenueBlock.tsx'
import { SECTION_GAP } from './sectionGap.ts'
import { SendsBlock } from './SendsBlock.tsx'
import { SetupChecklist } from './SetupChecklist.tsx'

// UnfinishedChecklist is the Setup checklist until it is finished, and nothing after.
function UnfinishedChecklist({ workspaceId }: { workspaceId: string }) {
  const checklist = useSuspenseQuery({
    ...getSiteSetupChecklistGetSuspenseQueryOptions(workspaceId),
    // Acceptance can arrive from a job or API send while the Member is away.
    staleTime: 0,
  }).data
  return checklist.completedAt || checklist.dismissed ? null : (
    <SetupChecklist workspaceId={workspaceId} checklist={checklist} />
  )
}

// OverviewPage is the Workspace's landing page, ordered by how many Workspaces a block applies to:
// the Setup checklist until it is finished, what is going out and what went out, the period's sending and audience,
// and the revenue of the Orders once the Workspace sends any. A block with nothing to show is not
// there.
export function OverviewPage() {
  const { t } = useTranslation()
  const { workspaceId } = overviewRoute.useParams()
  const period = reportPeriodOf(overviewRoute.useSearch())
  const navigate = useNavigate({ from: overviewRoute.fullPath })
  // The blocks read the period a render behind the control: the router's search is an external
  // store, so a new period renders at once and not in a transition, and the blocks' boundaries
  // would fall back to their skeletons, shrinking the page and losing the scroll. The deferred
  // period keeps the figures of the old one on screen until the new one's are in (React's
  // useDeferredValue, "Showing stale content while fresh content is loading").
  const blocksPeriod = useDeferredValue(period)

  return (
    // The page's header keeps its own margin: the sections' gap is between the sections.
    <Box>
      <PageHeader title={t(($) => $.nav.overview)} />
      <Stack gap={SECTION_GAP}>
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.setupChecklist.loadError)}
        >
          <UnfinishedChecklist workspaceId={workspaceId} />
        </QueryBoundary>

        <SendsBlock workspaceId={workspaceId} period={blocksPeriod} />

        <FiguresBlock
          workspaceId={workspaceId}
          period={blocksPeriod}
          periodControl={
            <ReportPeriodInput
              workspaceId={workspaceId}
              value={period}
              // A new period is the same page: the router's default scroll to the top on a navigation
              // would lose the place.
              onChange={(next) => void navigate({ search: periodSearch(next), resetScroll: false })}
            />
          }
        />

        <RevenueBlock workspaceId={workspaceId} period={blocksPeriod} />
      </Stack>
    </Box>
  )
}
