import { Stack, Text } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../../components/PagedTable.tsx'
import { RelativeTime } from '../../../components/RelativeTime.tsx'
import type {
  SiteImportStream,
  StreamImportProgress,
  SyncRunError,
  SyncRunSkippedRecord,
} from '../../../generated/site-orval/models.ts'
import { getSiteStreamImportsListSyncRunsQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'

const RUNS_PAGE_SIZE = 10

/** What a run applied, in the words of what its stream reads. */
export function RunCounts({
  reader,
  counts,
}: {
  reader: SiteImportStream['reader']
  counts: StreamImportProgress
}) {
  const { t } = useTranslation()
  const { created, updated, skipped, processed } = counts
  return (
    <>
      {reader === 'customers' &&
        t(($) => $.settings.streamImport.customers, { created, updated, skipped })}
      {reader === 'events' &&
        t(($) => $.settings.streamImport.events, { recorded: created, skipped })}
      {reader === 'orders' && t(($) => $.settings.streamImport.orders, { count: processed })}
      {reader === 'orders' && skipped > 0 && (
        <> {t(($) => $.settings.streamImport.ordersSkipped, { skipped })}</>
      )}
    </>
  )
}

/** Why a read of a run failed and what to do about it. */
function Failure({ error: { code, action } }: { error: SyncRunError }) {
  const { t } = useTranslation()
  return (
    <>
      <Text size="xs">{t(($) => $.settings.streamImport.runs.errors[code])}</Text>
      <Text size="xs">{t(($) => $.settings.streamImport.runs.actions[action])}</Text>
    </>
  )
}

/** The last record a run could not take, by its id at the service when it has one there. */
function Skipped({ record: { id, reason } }: { record: SyncRunSkippedRecord }) {
  const { t } = useTranslation()
  return (
    <Text size="xs">
      {id
        ? t(($) => $.settings.streamImport.runs.lastSkipped[reason], { id })
        : t(($) => $.settings.streamImport.runs.lastSkippedUnnamed[reason])}
    </Text>
  )
}

/** The stream's recent Sync runs: when it last worked and why it stopped (ADR 0350). */
export function SyncRuns({
  workspaceId,
  connectionId,
  stream,
  running,
  refetchMs,
}: {
  workspaceId: string
  connectionId: string
  stream: SiteImportStream
  /** Whether the import runs now, so that the list is read again until its run has ended. */
  running: boolean
  refetchMs: number
}) {
  const { t } = useTranslation()
  // The stream is shown in a modal of its connection, which is no route: its page is the modal's.
  const [page, setPage] = useState(1)
  const options = getSiteStreamImportsListSyncRunsQueryOptions(
    workspaceId,
    connectionId,
    stream.id,
    { page, pageSize: RUNS_PAGE_SIZE },
  )
  const title = t(($) => $.settings.streamImport.runs.title)
  return (
    <PagedTable
      onPageChange={setPage}
      options={{
        ...options,
        refetchInterval: (query) =>
          running || query.state.data?.items.some((run) => run.runState === 'running')
            ? refetchMs
            : false,
      }}
      loadErrorTitle={t(($) => $.settings.streamImport.runs.loadError)}
      collection={title}
      empty={{ title: t(($) => $.settings.streamImport.runs.empty) }}
      rowClick="none"
      columns={[
        {
          accessorKey: 'startedAt',
          header: t(($) => $.settings.streamImport.runs.started),
          cell: ({ row }) => <RelativeTime value={row.original.startedAt} />,
        },
        {
          accessorKey: 'finishedAt',
          header: t(($) => $.settings.streamImport.runs.finished),
          cell: ({ row: { original: run } }) =>
            run.finishedAt ? <RelativeTime value={run.finishedAt} /> : null,
        },
        {
          accessorKey: 'kind',
          header: t(($) => $.settings.streamImport.runs.kind),
          cell: ({ row }) => t(($) => $.settings.streamImport.runs.kinds[row.original.kind]),
        },
        {
          accessorKey: 'runState',
          header: t(($) => $.settings.streamImport.runs.result),
          cell: ({ row: { original: run } }) => (
            <Stack gap="xs">
              <Text size="sm">{t(($) => $.settings.streamImport.runs.results[run.runState])}</Text>
              {run.error && <Failure error={run.error} />}
            </Stack>
          ),
        },
        {
          accessorKey: 'counts',
          header: t(($) => $.settings.streamImport.runs.records),
          cell: ({ row: { original: run } }) => (
            <Stack gap="xs">
              <Text size="sm">
                <RunCounts reader={stream.reader} counts={run.counts} />
              </Text>
              {run.lastSkipped && <Skipped record={run.lastSkipped} />}
            </Stack>
          ),
        },
      ]}
    />
  )
}
