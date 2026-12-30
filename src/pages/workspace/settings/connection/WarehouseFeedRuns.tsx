import { Select, Stack, Text, Title, useMatches } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../../../components/PagedTable.tsx'
import { RelativeTime } from '../../../../components/RelativeTime.tsx'
import type { SiteWarehouseFeedTableName } from '../../../../generated/site-orval/models.ts'
import { getSiteWarehouseFeedsListSyncRunsQueryOptions } from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useFormat } from '../../../../hooks/useFormat.ts'
import { useWarehouseFeedErrors } from './useWarehouseFeedErrors.ts'

const RUNS_PAGE_SIZE = 10

/** The recent loads of a Warehouse feed, those of one table at a time: each is loaded on its own. */
export function WarehouseFeedRuns({
  workspaceId,
  connectionId,
  tables,
  refetchInterval,
}: {
  workspaceId: string
  connectionId: string
  tables: [SiteWarehouseFeedTableName, ...SiteWarehouseFeedTableName[]]
  /** How often the list is read again, false for never. */
  refetchInterval: number | false
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const errors = useWarehouseFeedErrors()
  const [table, setTable] = useState(tables[0])
  // The list is one of several blocks of the Connection's page, so its page is not in the URL.
  const [page, setPage] = useState(1)
  // A phone has no room for four columns, and the result says of a load that it goes on.
  const finishedAt = useMatches({ base: false, sm: true })
  const title = t(($) => $.settings.warehouseFeed.runs.title)
  return (
    <Stack>
      <Title order={3}>{title}</Title>
      {tables.length > 1 && (
        <Select
          label={t(($) => $.settings.warehouseFeed.runs.table)}
          allowDeselect={false}
          data={tables}
          value={table}
          onChange={(value) => {
            setTable(value ?? tables[0])
            setPage(1)
          }}
        />
      )}
      <PagedTable
        onPageChange={setPage}
        options={{
          ...getSiteWarehouseFeedsListSyncRunsQueryOptions(workspaceId, connectionId, {
            table,
            page,
            pageSize: RUNS_PAGE_SIZE,
          }),
          refetchInterval,
        }}
        columnVisibility={{ finishedAt }}
        loadErrorTitle={t(($) => $.settings.warehouseFeed.runs.loadError)}
        collection={title}
        showToolbarTitle={false}
        empty={{ title: t(($) => $.settings.warehouseFeed.runs.empty) }}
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
            header: t(($) => $.settings.warehouseFeed.runs.rows),
            meta: { align: 'end' },
            cell: ({ row }) => formatNumber(row.original.counts.processed),
          },
        ]}
      />
    </Stack>
  )
}
