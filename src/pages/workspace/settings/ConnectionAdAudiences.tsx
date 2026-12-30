import { EmptyState, Stack, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { linkOptions } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AdAudienceExplanation, AdAudienceStatus } from '../../../components/AdAudienceState.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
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
export function ConnectionAdAudiences(props: ConnectionPath) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Title order={2}>{t(($) => $.connectionAudiences.title)}</Title>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.connectionAudiences.loadError)}
      >
        <AudienceTable {...props} />
      </QueryBoundary>
    </Stack>
  )
}

function AudienceTable({ workspaceId, connectionId }: ConnectionPath) {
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
  return (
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
            <Stack gap={4}>
              <AdAudienceStatus audience={original.audience} />
              <AdAudienceExplanation audience={original.audience} />
            </Stack>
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
  )
}
