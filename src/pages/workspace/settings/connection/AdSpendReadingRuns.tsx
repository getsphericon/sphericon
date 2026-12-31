import { Stack, Text, Title, useMatches } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../../../components/PagedTable.tsx'
import { RelativeTime } from '../../../../components/RelativeTime.tsx'
import { getSiteAdSpendReadingsListSyncRunsQueryOptions } from '../../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { useFormat } from '../../../../hooks/useFormat.ts'
import { useAdSpendErrors } from './useAdSpendErrors.ts'

const RUNS_PAGE_SIZE = 10

/** The recent reads of a Connection's ad spend. */
export function AdSpendReadingRuns({
  workspaceId,
  connectionId,
  permission,
  refetchInterval,
}: {
  workspaceId: string
  connectionId: string
  /** The right the account needs, for a read that lacked it. */
  permission: string | undefined
  /** How often the list is read again, false for never. */
  refetchInterval: number | false
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const errors = useAdSpendErrors(permission)
  // The list is one of several blocks of the Connection's page, so its page is not in the URL.
  const [page, setPage] = useState(1)
  // A phone has no room for four columns, and the result says of a read that it goes on.
  const finishedAt = useMatches({ base: false, sm: true })
  const title = t(($) => $.settings.adSpendReading.runs.title)
  return (
    <Stack>
      <Title order={3}>{title}</Title>
      <PagedTable
        onPageChange={setPage}
        options={{
          ...getSiteAdSpendReadingsListSyncRunsQueryOptions(workspaceId, connectionId, {
            page,
            pageSize: RUNS_PAGE_SIZE,
          }),
          refetchInterval,
        }}
        columnVisibility={{ finishedAt }}
        loadErrorTitle={t(($) => $.settings.adSpendReading.runs.loadError)}
        collection={title}
        showToolbarTitle={false}
        empty={{ title: t(($) => $.settings.adSpendReading.runs.empty) }}
        rowClick="none"
        columns={[
          {
            accessorKey: 'startedAt',
            header: t(($) => $.settings.streamImport.runs.started),
            cell: ({ row }) => <RelativeTime ticking value={row.original.startedAt} />,
          },
          {
            accessorKey: 'finishedAt',
            header: t(($) => $.settings.streamImport.runs.finished),
            cell: ({ row: { original: run } }) =>
              run.finishedAt ? <RelativeTime ticking value={run.finishedAt} /> : '-',
          },
          {
            accessorKey: 'runState',
            header: t(($) => $.settings.streamImport.runs.result),
            cell: ({ row: { original: run } }) => (
              <Stack gap="xs">
                <Text size="sm">
                  {t(($) => $.settings.streamImport.runs.results[run.runState])}
                </Text>
                {run.error && <Text size="xs">{errors[run.error.code].reason}</Text>}
              </Stack>
            ),
          },
          {
            accessorKey: 'counts',
            header: t(($) => $.settings.adSpendReading.runs.rows),
            meta: { align: 'end' },
            cell: ({ row }) => formatNumber(row.original.counts.processed),
          },
        ]}
      />
    </Stack>
  )
}
