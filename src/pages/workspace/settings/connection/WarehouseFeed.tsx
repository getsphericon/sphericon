import { Button, DataList, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../../components/RelativeTime.tsx'
import { SettingItem } from '../../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../../components/StatusIndicator.tsx'
import { refusedBy } from '../../../../forms/refusals.ts'
import type { Refused } from '../../../../forms/refusals.ts'
import { SaveForm } from '../../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../../forms/useAppForm.ts'
import { SiteTurnOnWarehouseFeedInput as zSiteTurnOnWarehouseFeedInput } from '../../../../generated/site-orval/forms.ts'
import type {
  SiteTurnOnWarehouseFeedInput,
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedStartOverReason,
  SiteWarehouseFeedTable,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteWarehouseFeedsGetSuspenseQueryOptions,
  useSiteWarehouseFeedsTurnOn,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { useWarehouseFeedErrors } from './useWarehouseFeedErrors.ts'
import { WarehouseFeedActions, WarehouseFeedIntervalSetting } from './WarehouseFeedControls.tsx'
import { useIntervalOptions } from './warehouseFeedIntervals.ts'
import { WarehouseFeedRuns } from './WarehouseFeedRuns.tsx'

// How often the page asks how far a load is, or whether a failing table goes on: the server does both by
// itself.
const PROGRESS_REFETCH_MS = 10_000

interface WarehouseFeedProps {
  workspaceId: string
  connectionId: string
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

// goesOnAlone says whether what the page shows changes soon with nobody asking for it.
function goesOnAlone(feed: SiteWarehouseFeedSettings | null | undefined): boolean {
  return (
    feed?.state === 'running' &&
    (feed.loading ||
      feed.tables.some((table) => table.state !== 'following' || table.error !== null))
  )
}

function FeedState({ workspaceId, connectionId, canManage }: WarehouseFeedProps) {
  const { t } = useTranslation()
  const {
    data: { feed },
  } = useSuspenseQuery({
    ...getSiteWarehouseFeedsGetSuspenseQueryOptions(workspaceId, connectionId),
    refetchInterval: (query) => (goesOnAlone(query.state.data?.feed) ? PROGRESS_REFETCH_MS : false),
  })
  if (feed) {
    return (
      <TurnedOnFeed
        workspaceId={workspaceId}
        connectionId={connectionId}
        canManage={canManage}
        feed={feed}
      />
    )
  }
  return canManage ? (
    <TurnOnForm workspaceId={workspaceId} connectionId={connectionId} />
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
            <TableState table={table} paused={feed.state === 'paused'} />
          </SettingItem>
        ))}
      </DataList>
      {canManage && <WarehouseFeedActions {...props} />}
      {first && (
        <WarehouseFeedRuns
          workspaceId={props.workspaceId}
          connectionId={props.connectionId}
          tables={[first, ...rest]}
        />
      )}
    </Stack>
  )
}

function FeedStatus({ feed }: { feed: SiteWarehouseFeedSettings }) {
  const { t } = useTranslation()
  if (feed.state === 'paused') {
    return (
      <StatusIndicator type="stopped">{t(($) => $.settings.warehouseFeed.paused)}</StatusIndicator>
    )
  }
  return feed.loading ? (
    <StatusIndicator type="inProgress">
      {t(($) => $.settings.warehouseFeed.loading)}
    </StatusIndicator>
  ) : (
    <StatusIndicator type="success">{t(($) => $.settings.warehouseFeed.on)}</StatusIndicator>
  )
}

function useStartOverReasons(): Record<SiteWarehouseFeedStartOverReason, string> {
  const { t } = useTranslation()
  return {
    stood_still: t(($) => $.settings.warehouseFeed.startOver.reasons.stoodStill),
    database_moved: t(($) => $.settings.warehouseFeed.startOver.reasons.databaseMoved),
    by_hand: t(($) => $.settings.warehouseFeed.startOver.reasons.byHand),
  }
}

function TableState({ table, paused }: { table: SiteWarehouseFeedTable; paused: boolean }) {
  const { t } = useTranslation()
  const errors = useWarehouseFeedErrors()
  const reasons = useStartOverReasons()
  return (
    <Stack gap="xs">
      {table.state === 'first' && (
        <StatusIndicator type={paused ? 'stopped' : 'inProgress'}>
          {paused
            ? t(($) => $.settings.warehouseFeed.firstLoadPaused)
            : t(($) => $.settings.warehouseFeed.firstLoad)}
        </StatusIndicator>
      )}
      {table.startOverReason && (
        <>
          <StatusIndicator type={paused ? 'stopped' : 'inProgress'}>
            {paused
              ? t(($) => $.settings.warehouseFeed.startOver.loadingPaused)
              : t(($) => $.settings.warehouseFeed.startOver.loading)}
          </StatusIndicator>
          <Text size="sm">{reasons[table.startOverReason]}</Text>
          <Text size="sm">{t(($) => $.settings.warehouseFeed.startOver.meanwhile)}</Text>
        </>
      )}
      {table.lastLoadedAt && (
        <Text size="sm">
          {t(($) => $.settings.warehouseFeed.lastLoaded)}{' '}
          <RelativeTime value={table.lastLoadedAt} />
        </Text>
      )}
      {table.error && (
        <>
          <StatusIndicator type="error">
            {table.stoppedAt
              ? t(($) => $.settings.warehouseFeed.loadStopped)
              : t(($) => $.settings.warehouseFeed.lastLoadFailed)}
          </StatusIndicator>
          <Text size="sm">{errors[table.error]}</Text>
          {table.stoppedAt && (
            <Text size="sm">{t(($) => $.settings.warehouseFeed.authorizeAgain)}</Text>
          )}
          {table.nextLoadAt && !paused && (
            <Text size="sm">
              {t(($) => $.settings.warehouseFeed.triedAgain)}{' '}
              <RelativeTime value={table.nextLoadAt} />
            </Text>
          )}
        </>
      )}
    </Stack>
  )
}

function TurnOnForm({ workspaceId, connectionId }: Omit<WarehouseFeedProps, 'canManage'>) {
  const { t } = useTranslation()
  const options = useIntervalOptions()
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
    <SaveForm form={form} pending={turnOn.isPending}>
      <Stack>
        <Text size="sm">{t(($) => $.settings.warehouseFeed.ownDatabase)}</Text>
        <form.AppField name="interval">
          {(field) => (
            <field.SelectField
              required
              allowDeselect={false}
              label={t(($) => $.settings.warehouseFeed.interval)}
              data={options}
            />
          )}
        </form.AppField>
        <Group>
          <Button type="submit" loading={turnOn.isPending}>
            {t(($) => $.settings.warehouseFeed.turnOn)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
