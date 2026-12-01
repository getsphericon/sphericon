import { Button, Group, Stack, Switch, Text } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { CenteredEmptyState } from '../../components/CenteredEmptyState.tsx'
import { CodeBlock } from '../../components/CodeBlock.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { FilterTextInput, FilterSelect } from '../../components/FilterInputs.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { RelativeTime } from '../../components/RelativeTime.tsx'
import { siteLiveEventsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTrackingAttempt } from '../../generated/site/types.gen.ts'
import { zSiteTrackingSource, zSiteTrackingOutcome } from '../../generated/site/zod.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/live-events.tsx'
import type { FieldColumn } from '../../utils/tableColumns.ts'

export function LiveEventsPage() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  const filters = Route.useSearch()
  const navigate = Route.useNavigate()
  const [live, setLive] = useState(true)
  const update = (values: Partial<typeof filters>) =>
    void navigate({ search: (prev) => ({ ...prev, page: undefined, ...values }), replace: true })
  const result = useQuery({
    ...listOptions(workspaceId, filters),
    refetchInterval: live ? 5000 : false,
    refetchOnWindowFocus: live,
  })
  const { items = [], totalItems, pageSize = 1 } = result.data ?? {}
  const filtered = Boolean(
    filters.source || filters.outcome || filters.action || filters.identifier,
  )
  return (
    <Stack flex={1}>
      <PageHeader title={t(($) => $.liveEvents.title)} />
      <Group gap="xs">
        <FilterSelect
          placeholder={t(($) => $.liveEvents.source)}
          clearable
          data={zSiteTrackingSource.options}
          value={filters.source ?? null}
          onChange={(v) => update({ source: zSiteTrackingSource.safeParse(v).data })}
        />
        <FilterSelect
          placeholder={t(($) => $.liveEvents.outcome)}
          clearable
          data={zSiteTrackingOutcome.options}
          value={filters.outcome ?? null}
          onChange={(v) => update({ outcome: zSiteTrackingOutcome.safeParse(v).data })}
        />
        <FilterTextInput
          placeholder={t(($) => $.activity.action)}
          value={filters.action ?? ''}
          onChange={(e) => update({ action: e.currentTarget.value || undefined })}
        />
        <FilterTextInput
          w={200}
          placeholder={t(($) => $.liveEvents.identifier)}
          value={filters.identifier ?? ''}
          onChange={(e) => update({ identifier: e.currentTarget.value || undefined })}
        />
        <Switch
          label={t(($) => $.activity.live)}
          checked={live}
          onChange={(e) => setLive(e.currentTarget.checked)}
        />
      </Group>
      {result.isError && (
        <ApiErrorAlert title={t(($) => $.liveEvents.error)} error={result.error} />
      )}
      {totalItems === 0 ? (
        <CenteredEmptyState
          title={filtered ? t(($) => $.activity.noMatches) : t(($) => $.liveEvents.empty)}
        >
          {filtered && (
            <Button variant="default" onClick={() => void navigate({ search: {}, replace: true })}>
              {t(($) => $.table.clearFilter)}
            </Button>
          )}
        </CenteredEmptyState>
      ) : (
        <DataTable
          records={items}
          fetching={result.isFetching}
          page={filters.page ?? 1}
          totalRecords={totalItems ?? 0}
          recordsPerPage={pageSize}
          onPageChange={(page) => update({ page })}
          noRecordsText={t(($) => $.liveEvents.empty)}
          columns={[
            {
              accessor: 'receivedAt',
              title: t(($) => $.activity.time),
              render: (r) => <RelativeTime value={r.receivedAt} />,
            },
            {
              accessor: 'source',
              title: t(($) => $.liveEvents.source),
            } satisfies FieldColumn<SiteTrackingAttempt>,
            {
              accessor: 'action',
              title: t(($) => $.activity.action),
            } satisfies FieldColumn<SiteTrackingAttempt>,
            {
              accessor: 'outcome',
              title: t(($) => $.liveEvents.outcome),
            } satisfies FieldColumn<SiteTrackingAttempt>,
            {
              accessor: 'reason',
              title: t(($) => $.liveEvents.reason),
            } satisfies FieldColumn<SiteTrackingAttempt>,
          ]}
          rowExpansion={{ content: renderTrackingDetails }}
        />
      )}
    </Stack>
  )
}

function TrackingDetails({ record }: { record: SiteTrackingAttempt }) {
  const { t } = useTranslation()
  return (
    <Stack p="sm">
      <Text>
        {t(($) => $.liveEvents.request)} {record.requestId}
      </Text>
      {record.action === 'Identify' && (
        <Text>
          {t(($) => $.liveEvents.token)}{' '}
          {record.identityTokenPresent
            ? record.identityVerification
            : t(($) => $.liveEvents.absent)}
        </Text>
      )}
      {record.payload && (
        <>
          <Text>{t(($) => $.liveEvents.payload)}</Text>
          <CodeBlock>{JSON.stringify(record.payload, null, 2)}</CodeBlock>
        </>
      )}
    </Stack>
  )
}

function listOptions(workspaceId: string, filters: ReturnType<typeof Route.useSearch>) {
  return siteLiveEventsListOptions({
    path: { workspaceId },
    query: {
      page: filters.page ?? 1,
      ...(filters.action && { action: filters.action }),
      ...(filters.identifier && { identifier: filters.identifier }),
      ...(filters.source && { source: filters.source }),
      ...(filters.outcome && { outcome: filters.outcome }),
    },
  })
}

function renderTrackingDetails({ record }: { record: SiteTrackingAttempt }) {
  return <TrackingDetails record={record} />
}
