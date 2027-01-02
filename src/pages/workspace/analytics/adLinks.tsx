import { EmptyState, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../../../components/CopyField.tsx'
import { DataTable } from '../../../components/DataTable.tsx'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { getSiteAnalyticsAdLinksSuspenseQueryOptions } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/analytics/ad-links.tsx'
import { DeletedVisitorsNote } from './DeletedVisitorsNote.tsx'

// The link suffix of each ad platform (ADR 0425), and whether visits tagged by them arrive.
export function AdLinksPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={t(($) => $.adLinks.title)} description="adLinks" />
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.adLinks.loadError)}>
        <AdLinks />
      </QueryBoundary>
    </>
  )
}

function AdLinks() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  const { formatDay, formatNumber } = useFormat()
  const query = getSiteAnalyticsAdLinksSuspenseQueryOptions(workspaceId)
  const { data } = useSuspenseQuery(query)
  return (
    <Stack gap="xl">
      <Stack>
        <PageHeader order={2} title={t(($) => $.adLinks.suffixes)} />
        {data.links.map(({ id, name, field, step, suffix }) => (
          <CopyField
            key={id}
            label={name}
            description={t(($) => $.adLinks.steps[step], { field })}
            value={suffix}
          />
        ))}
        <Text size="sm" c="dimmed">
          {t(($) => $.adLinks.matching)}
        </Text>
      </Stack>
      <Stack>
        <PageHeader order={2} title={t(($) => $.adLinks.arrivals)} />
        <Text>
          {t(($) => $.adLinks.period, {
            from: formatDay(data.period.from),
            to: formatDay(data.period.to),
          })}
        </Text>
        <DeletedVisitorsNote upTo={data.visitorsDeletedUpTo} />
        {data.lastTaggedAt === null ? (
          <Text>{t(($) => $.adLinks.noTagged)}</Text>
        ) : (
          <Group gap="xs">
            <Text>{t(($) => $.adLinks.lastTagged)}</Text>
            <RelativeTime value={data.lastTaggedAt} />
          </Group>
        )}
        <Text>{t(($) => $.adLinks.untagged, { visits: formatNumber(data.untaggedVisits) })}</Text>
        <DataTable
          getRowId={(record) =>
            JSON.stringify([record.source, record.medium, record.campaign, record.clickId])
          }
          data={data.untagged}
          rowClick="none"
          emptyState={<EmptyState title={t(($) => $.adLinks.allTagged)} />}
          refreshQueryKey={query.queryKey}
          search={false}
          columns={[
            {
              accessorKey: 'source',
              header: t(($) => $.adLinks.source),
              cell: ({ row: { original: record } }) => record.source || '-',
            },
            {
              accessorKey: 'medium',
              header: t(($) => $.adLinks.medium),
              cell: ({ row: { original: record } }) => record.medium || '-',
            },
            {
              accessorKey: 'campaign',
              header: t(($) => $.adLinks.campaign),
              cell: ({ row: { original: record } }) => record.campaign || '-',
            },
            {
              accessorKey: 'clickId',
              header: t(($) => $.adLinks.clickId),
              cell: ({ row: { original: record } }) => record.clickId || '-',
            },
            {
              accessorKey: 'visits',
              header: t(($) => $.adLinks.visits),
              meta: { align: 'end' },
              cell: ({ row: { original: record } }) => formatNumber(record.visits),
            },
            {
              accessorKey: 'lastAt',
              header: t(($) => $.adLinks.lastVisit),
              cell: ({ row: { original: record } }) => <RelativeTime value={record.lastAt} />,
            },
          ]}
        />
      </Stack>
    </Stack>
  )
}
