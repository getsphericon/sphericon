import { Box, EmptyState } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AdAudienceStatusDetails } from '../../../components/AdAudienceState.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { RowLink } from '../../../components/RowLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteConnectionAdAudience } from '../../../generated/site-orval/models.ts'
import { getSiteAdAudiencesListOfConnectionSuspenseQueryOptions } from '../../../generated/site-orval/site-ad-audiences/site-ad-audiences.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as segmentRoute } from '../../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as segmentsRoute } from '../../../routes/workspaces/$workspaceId/segments/index.tsx'

interface ConnectionPath {
  workspaceId: string
  connectionId: string
}

// The Ad audiences that go through a Connection (ADR 0422). It only shows them: the statement an
// audience is turned on and updated with is about the people of its Segment, and is made there.
// `takesAudiences` is whether the Provider still takes them: without it the block is there only for
// those that are left, which the Connection cannot be deleted before.
export function ConnectionAdAudiences({
  takesAudiences,
  ...path
}: ConnectionPath & { takesAudiences: boolean }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={takesAudiences ? <BlockSkeleton /> : null}
      errorTitle={t(($) => $.connectionAudiences.loadError)}
    >
      <Audiences takesAudiences={takesAudiences} {...path} />
    </QueryBoundary>
  )
}

function Audiences({
  workspaceId,
  connectionId,
  takesAudiences,
}: ConnectionPath & { takesAudiences: boolean }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const options = getSiteAdAudiencesListOfConnectionSuspenseQueryOptions(workspaceId, connectionId)
  const { data } = useSuspenseQuery(options)
  const link = ({ segmentId }: SiteConnectionAdAudience) =>
    linkOptions({
      to: segmentRoute.to,
      params: { workspaceId, segmentId },
      search: { tab: 'ads' },
    })
  if (!takesAudiences && data.length === 0) {
    return null
  }
  return (
    <Box>
      <PageHeader order={2} title={t(($) => $.connectionAudiences.title)} />
      <DataTable
        attributes={{ table: { 'aria-label': t(($) => $.connectionAudiences.title) } }}
        data={data}
        getRowId={({ audience }) => audience.id}
        rowClick={{ link }}
        search={false}
        refreshQueryKey={options.queryKey}
        emptyState={
          <EmptyState
            title={t(($) => $.connectionAudiences.empty)}
            description={t(($) => $.connectionAudiences.emptyHint)}
          >
            <EmptyState.Actions>
              <ButtonLink variant="default" to={segmentsRoute.to} params={{ workspaceId }}>
                {t(($) => $.connectionAudiences.openSegments)}
              </ButtonLink>
            </EmptyState.Actions>
          </EmptyState>
        }
        columns={[
          {
            id: 'segment',
            header: t(($) => $.connectionAudiences.segment),
            cell: ({ row: { original } }) => (
              <RowLink link={link(original)}>{original.segmentName}</RowLink>
            ),
          },
          {
            id: 'name',
            header: t(($) => $.adAudiences.listName),
            cell: ({ row: { original } }) => original.audience.name,
          },
          {
            id: 'status',
            header: t(($) => $.connectionAudiences.status),
            cell: ({ row: { original } }) => (
              <AdAudienceStatusDetails audience={original.audience} />
            ),
          },
          {
            id: 'peopleSent',
            header: t(($) => $.adAudiences.peopleSent),
            meta: { align: 'end' },
            cell: ({ row: { original } }) =>
              original.audience.lastListAt ? formatNumber(original.audience.peopleSent) : '-',
          },
          {
            id: 'lastList',
            header: t(($) => $.adAudiences.lastList),
            cell: ({ row: { original } }) =>
              original.audience.lastListAt ? (
                <RelativeTime value={original.audience.lastListAt} />
              ) : (
                '-'
              ),
          },
        ]}
      />
    </Box>
  )
}
