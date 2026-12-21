import { Box, Group, SegmentedControl, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useDeferredValue } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { SiteAnalyticsRange as zSiteAnalyticsRange } from '../../generated/site-orval/forms.ts'
import type { SiteAnalyticsRange } from '../../generated/site-orval/models.ts'
import { getSiteSetupChecklistGetSuspenseQueryOptions } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { FiguresBlock } from './FiguresBlock.tsx'
import { RevenueBlock } from './RevenueBlock.tsx'
import { SECTION_GAP } from './sectionGap.ts'
import { SendsBlock } from './SendsBlock.tsx'
import { SetupChecklist } from './SetupChecklist.tsx'

const RANGES = zSiteAnalyticsRange.options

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
  const range = overviewRoute.useSearch({ select: (search) => search.range })
  const navigate = useNavigate({ from: overviewRoute.fullPath })
  // The blocks read the period a render behind the control: the router's search is an external
  // store, so a new period renders at once and not in a transition, and the blocks' boundaries
  // would fall back to their skeletons, shrinking the page and losing the scroll. The deferred
  // period keeps the figures of the old one on screen until the new one's are in (React's
  // useDeferredValue, "Showing stale content while fresh content is loading").
  const blocksRange = useDeferredValue(range)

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

        <SendsBlock workspaceId={workspaceId} range={blocksRange} />

        <FiguresBlock
          workspaceId={workspaceId}
          range={blocksRange}
          periodControl={
            <Group>
              <SegmentedControl<SiteAnalyticsRange>
                size="xs"
                value={range}
                // A new period is the same page: the router's default scroll to the top on a navigation
                // would lose the place.
                onChange={(next) => void navigate({ search: { range: next }, resetScroll: false })}
                data={RANGES.map((r) => ({ value: r, label: t(($) => $.analytics.range[r]) }))}
              />
            </Group>
          }
        />

        <RevenueBlock workspaceId={workspaceId} range={blocksRange} />
      </Stack>
    </Box>
  )
}
