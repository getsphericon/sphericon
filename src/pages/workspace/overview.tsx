import { Box, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { getSiteSetupChecklistGetSuspenseQueryOptions } from '../../generated/site-orval/site-setup-checklist/site-setup-checklist.ts'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { FiguresBlock } from './FiguresBlock.tsx'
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
// the Setup checklist until it is finished, what is going out and what went out, then the last 30
// days: the Channels, the audience, and the revenue once the Workspace sends Orders. It answers how
// things are now and picks no dates (ADR 0394). A block with nothing to show is not there.
export function OverviewPage() {
  const { t } = useTranslation()
  const { workspaceId } = overviewRoute.useParams()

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

        <SendsBlock workspaceId={workspaceId} />

        <FiguresBlock workspaceId={workspaceId} />
      </Stack>
    </Box>
  )
}
