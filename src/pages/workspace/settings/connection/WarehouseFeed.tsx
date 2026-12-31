import { Button, DataList, Group, Stack, Text, Title } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../../components/RelativeTime.tsx'
import { SetupGuideLink } from '../../../../components/sending-setup/SetupGuideLink.tsx'
import { SettingItem } from '../../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../../components/StatusIndicator.tsx'
import { refusedBy } from '../../../../forms/refusals.ts'
import type { Refused } from '../../../../forms/refusals.ts'
import { SaveForm } from '../../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../../forms/useAppForm.ts'
import { SiteTurnOnWarehouseFeedInput as zSiteTurnOnWarehouseFeedInput } from '../../../../generated/site-orval/forms.ts'
import type {
  SiteProviderCatalogEntry,
  SiteTurnOnWarehouseFeedInput,
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedStartOverReason,
  SiteWarehouseFeedTable,
} from '../../../../generated/site-orval/models.ts'
import { getSiteConnectionsGetQueryOptions } from '../../../../generated/site-orval/site-connections/site-connections.ts'
import {
  getSiteWarehouseFeedsGetSuspenseQueryOptions,
  useSiteWarehouseFeedsTurnOn,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { useWarehouseFeedErrors } from './useWarehouseFeedErrors.ts'
import { WarehouseFeedActions, WarehouseFeedIntervalSetting } from './WarehouseFeedControls.tsx'
import { WarehouseFeedIntervalField } from './WarehouseFeedIntervalField.tsx'
import { WarehouseFeedRuns } from './WarehouseFeedRuns.tsx'
import { feedStatus, tableStatus } from './warehouseFeedStatus.ts'

// How often the page asks about a feed that runs: the server loads its tables, fails and goes on by itself.
const PROGRESS_REFETCH_MS = 10_000

interface WarehouseFeedProps {
  workspaceId: string
  connectionId: string
  provider: SiteProviderCatalogEntry
  /** Whether the Member may turn the feed on and change it; the rest only see its state. */
  canManage: boolean
}

// The block of a Connection's page whose Provider takes a Warehouse feed (ADR 0417): the state of the
// feed, turning it on, and what is done with one that is on (WarehouseFeedControls).
export function WarehouseFeed(props: WarehouseFeedProps) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.warehouseFeed.title)}</Title>
      <Text variant="description">{t(($) => $.settings.warehouseFeed.description)}</Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.warehouseFeed.loadError)}
      >
        <FeedState {...props} />
      </QueryBoundary>
    </Stack>
  )
}

const refetchWhile = (feed: SiteWarehouseFeedSettings | null | undefined) =>
  feed?.state === 'running' ? PROGRESS_REFETCH_MS : false

function FeedState({ workspaceId, connectionId, provider, canManage }: WarehouseFeedProps) {
  const { t } = useTranslation()
  const {
    data: { feed },
  } = useSuspenseQuery({
    ...getSiteWarehouseFeedsGetSuspenseQueryOptions(workspaceId, connectionId),
    refetchInterval: (query) => refetchWhile(query.state.data?.feed),
  })
  // A feed that stops, or goes on, changes the status of the Connection, which the head of the page shows.
  useQuery({
    ...getSiteConnectionsGetQueryOptions(workspaceId, connectionId),
    refetchInterval: refetchWhile(feed),
  })
  if (feed) {
    return (
      <TurnedOnFeed
        workspaceId={workspaceId}
        connectionId={connectionId}
        provider={provider}
        canManage={canManage}
        feed={feed}
      />
    )
  }
  return canManage ? (
    <TurnOnForm workspaceId={workspaceId} connectionId={connectionId} provider={provider} />
  ) : (
    <Text size="sm">{t(($) => $.settings.warehouseFeed.off)}</Text>
  )
}

function TurnedOnFeed({
  canManage,
  ...props
}: WarehouseFeedProps & { feed: SiteWarehouseFeedSettings }) {
  const { t } = useTranslation()
  const { feed } = props
  const [first, ...rest] = feed.tables.map((table) => table.name)
  return (
    <Stack>
      <DataList>
        <SettingItem label={t(($) => $.settings.warehouseFeed.state)}>
          <FeedStatus feed={feed} />
        </SettingItem>
        <WarehouseFeedIntervalSetting {...props} canManage={canManage} />
        {feed.tables.map((table) => (
          <SettingItem
            key={table.name}
            label={t(($) => $.settings.warehouseFeed.table, { name: table.name })}
          >
            <TableState table={table} paused={feed.state === 'paused'} provider={props.provider} />
          </SettingItem>
        ))}
      </DataList>
      {canManage && <WarehouseFeedActions {...props} />}
      {first && (
        <WarehouseFeedRuns
          workspaceId={props.workspaceId}
          connectionId={props.connectionId}
          tables={[first, ...rest]}
          refetchInterval={refetchWhile(feed)}
        />
      )}
    </Stack>
  )
}

function FeedStatus({ feed }: { feed: SiteWarehouseFeedSettings }) {
  const { t } = useTranslation()
  switch (feedStatus(feed)) {
    case 'stopped':
      return (
        <StatusIndicator type="error">
          {t(($) => $.settings.warehouseFeed.loadStopped)}
        </StatusIndicator>
      )
    case 'failing':
      return (
        <StatusIndicator type="error">{t(($) => $.settings.warehouseFeed.failing)}</StatusIndicator>
      )
    case 'paused':
      return (
        <StatusIndicator type="stopped">
          {t(($) => $.settings.warehouseFeed.paused)}
        </StatusIndicator>
      )
    case 'loading':
      return (
        <StatusIndicator type="inProgress">
          {t(($) => $.settings.warehouseFeed.loading)}
        </StatusIndicator>
      )
    case 'on':
      return (
        <StatusIndicator type="success">{t(($) => $.settings.warehouseFeed.on)}</StatusIndicator>
      )
  }
}

function useStartOverReasons(): Record<SiteWarehouseFeedStartOverReason, string> {
  const { t } = useTranslation()
  return {
    stood_still: t(($) => $.settings.warehouseFeed.startOver.reasons.stoodStill),
    database_moved: t(($) => $.settings.warehouseFeed.startOver.reasons.databaseMoved),
    table_missing: t(($) => $.settings.warehouseFeed.startOver.reasons.tableMissing),
    by_hand: t(($) => $.settings.warehouseFeed.startOver.reasons.byHand),
    columns_gained: t(($) => $.settings.warehouseFeed.startOver.reasons.columnsGained),
  }
}

interface TableProps {
  table: SiteWarehouseFeedTable
  paused: boolean
}

// The status of a table, whose details say why it is in that state. What to do about it is beside it (TableState).
function TableStatus({ table, paused }: TableProps) {
  const { t } = useTranslation()
  const errors = useWarehouseFeedErrors()
  const reasons = useStartOverReasons()
  const loading = paused ? 'stopped' : 'inProgress'
  switch (tableStatus(table)) {
    case 'stopped':
      return (
        <StatusIndicator type="error" details={table.error ? [errors[table.error].reason] : []}>
          {t(($) => $.settings.warehouseFeed.loadStopped)}
        </StatusIndicator>
      )
    case 'failing':
      return (
        <StatusIndicator type="error" details={table.error ? [errors[table.error].reason] : []}>
          {t(($) => $.settings.warehouseFeed.lastLoadFailed)}
        </StatusIndicator>
      )
    case 'first':
      return (
        <StatusIndicator type={loading}>
          {paused
            ? t(($) => $.settings.warehouseFeed.firstLoadPaused)
            : t(($) => $.settings.warehouseFeed.firstLoad)}
        </StatusIndicator>
      )
    case 'again':
      return (
        <StatusIndicator
          type={loading}
          details={table.startOverReason ? [reasons[table.startOverReason]] : []}
        >
          {paused
            ? t(($) => $.settings.warehouseFeed.startOver.loadingPaused)
            : t(($) => $.settings.warehouseFeed.startOver.loading)}
        </StatusIndicator>
      )
    case 'waiting':
      return (
        <StatusIndicator
          type={paused ? 'stopped' : 'pending'}
          details={table.startOverReason ? [reasons[table.startOverReason]] : []}
        >
          {paused
            ? t(($) => $.settings.warehouseFeed.startOver.loadingPaused)
            : t(($) => $.settings.warehouseFeed.startOver.waiting)}
        </StatusIndicator>
      )
    case 'following':
      return null
  }
}

function TableState({
  table,
  paused,
  provider,
}: TableProps & { provider: SiteProviderCatalogEntry }) {
  const { t } = useTranslation()
  const errors = useWarehouseFeedErrors()
  const failure = table.error && errors[table.error]
  return (
    <Stack gap="xs">
      <TableStatus table={table} paused={paused} />
      {failure?.action && <Text size="sm">{failure.action}</Text>}
      {failure?.instructions && <SetupGuideLink provider={provider} />}
      {table.stoppedAt && (
        <Text size="sm">{t(($) => $.settings.warehouseFeed.authorizeAgain)}</Text>
      )}
      {table.error && table.nextLoadAt && !paused && (
        <Text size="sm">
          {t(($) => $.settings.warehouseFeed.triedAgain)}{' '}
          <RelativeTime ticking value={table.nextLoadAt} />
        </Text>
      )}
      {table.awaitsAnswerUntil && !table.error && !paused && (
        <Text size="sm">
          {t(($) => $.settings.warehouseFeed.awaitsAnswer)}{' '}
          <RelativeTime ticking value={table.awaitsAnswerUntil} />
        </Text>
      )}
      {tableStatus(table) === 'waiting' && table.nextLoadAt && !paused && (
        <Text size="sm">
          {t(($) => $.settings.warehouseFeed.startOver.starts)}{' '}
          <RelativeTime ticking value={table.nextLoadAt} />
        </Text>
      )}
      {table.rowsSent !== null && (
        <Text size="sm">
          {t(($) => $.settings.warehouseFeed.rowsSoFar, { count: table.rowsSent })}
        </Text>
      )}
      {table.lastLoadedAt && (
        <Text size="sm">
          {t(($) => $.settings.warehouseFeed.lastLoaded)}{' '}
          <RelativeTime ticking value={table.lastLoadedAt} />
        </Text>
      )}
      {table.startOverReason && (
        <Text size="sm">
          {table.startOverReason === 'table_missing'
            ? t(($) => $.settings.warehouseFeed.startOver.meanwhileMissing)
            : t(($) => $.settings.warehouseFeed.startOver.meanwhile)}
        </Text>
      )}
    </Stack>
  )
}

function TurnOnForm({
  workspaceId,
  connectionId,
  provider,
}: Omit<WarehouseFeedProps, 'canManage'>) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const initial: SiteTurnOnWarehouseFeedInput = { interval: '3h' }
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zSiteTurnOnWarehouseFeedInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const turnOn = useSiteWarehouseFeedsTurnOn({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.warehouseFeed.turnedOn)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.warehouseFeed.turnOnError),
          form,
        ),
    },
  })
  async function save(value: SiteTurnOnWarehouseFeedInput) {
    return turnOn.mutateAsync({ workspaceId, connectionId, data: value })
  }
  return (
    <>
      <SaveForm form={form} pending={turnOn.isPending}>
        <Stack>
          <Text size="sm">{t(($) => $.settings.warehouseFeed.ownDatabase)}</Text>
          <SetupGuideLink provider={provider} />
          <WarehouseFeedIntervalField form={form} fields={{ interval: 'interval' }} />
          <Group>
            <Button type="submit" loading={turnOn.isPending}>
              {t(($) => $.settings.warehouseFeed.turnOn)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={turnOn.isPending} />
      </form.AppForm>
    </>
  )
}
