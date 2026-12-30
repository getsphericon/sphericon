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
import { SiteWarehouseFeedInterval } from '../../../../generated/site-orval/models.ts'
import type {
  SiteTurnOnWarehouseFeedInput,
  SiteWarehouseFeedSettings,
  SiteWarehouseFeedTable,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteWarehouseFeedsGetSuspenseQueryOptions,
  useSiteWarehouseFeedsTurnOn,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { useWarehouseFeedErrors } from './useWarehouseFeedErrors.ts'
import { WarehouseFeedRuns } from './WarehouseFeedRuns.tsx'

// How often the page asks how far a first load is, or whether a failing table goes on: the server does both
// by itself.
const PROGRESS_REFETCH_MS = 10_000

interface WarehouseFeedProps {
  workspaceId: string
  connectionId: string
  /** Whether the Member may turn the feed on; the rest only see its state. */
  canManage: boolean
}

// The block of a Connection's page whose Provider takes a Warehouse feed (ADR 0417): the state of the
// feed, and turning it on.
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

function FeedState({ workspaceId, connectionId, canManage }: WarehouseFeedProps) {
  const { t } = useTranslation()
  const {
    data: { feed },
  } = useSuspenseQuery({
    ...getSiteWarehouseFeedsGetSuspenseQueryOptions(workspaceId, connectionId),
    refetchInterval: (query) =>
      query.state.data?.feed?.tables.some(
        (table) => table.state === 'first' || table.error !== null,
      )
        ? PROGRESS_REFETCH_MS
        : false,
  })
  if (feed) {
    return <TurnedOnFeed workspaceId={workspaceId} connectionId={connectionId} feed={feed} />
  }
  return canManage ? (
    <TurnOnForm workspaceId={workspaceId} connectionId={connectionId} />
  ) : (
    <Text size="sm">{t(($) => $.settings.warehouseFeed.off)}</Text>
  )
}

function useIntervalLabels(): Record<SiteWarehouseFeedInterval, string> {
  const { t } = useTranslation()
  const hours = (count: number) => t(($) => $.settings.warehouseFeed.everyHours, { count })
  return {
    '30m': t(($) => $.settings.warehouseFeed.every30Minutes),
    '1h': hours(1),
    '3h': hours(3),
    '6h': hours(6),
    '12h': hours(12),
    '24h': hours(24),
  }
}

function TurnedOnFeed({
  workspaceId,
  connectionId,
  feed,
}: Omit<WarehouseFeedProps, 'canManage'> & { feed: SiteWarehouseFeedSettings }) {
  const { t } = useTranslation()
  const intervals = useIntervalLabels()
  const [first, ...rest] = feed.tables.map((table) => table.name)
  return (
    <Stack>
      <DataList>
        <SettingItem label={t(($) => $.settings.warehouseFeed.interval)}>
          {intervals[feed.interval]}
        </SettingItem>
        {feed.tables.map((table) => (
          <SettingItem
            key={table.name}
            label={t(($) => $.settings.warehouseFeed.table, { name: table.name })}
          >
            <TableState table={table} />
          </SettingItem>
        ))}
      </DataList>
      {first && (
        <WarehouseFeedRuns
          workspaceId={workspaceId}
          connectionId={connectionId}
          tables={[first, ...rest]}
        />
      )}
    </Stack>
  )
}

function TableState({ table }: { table: SiteWarehouseFeedTable }) {
  const { t } = useTranslation()
  const errors = useWarehouseFeedErrors()
  return (
    <Stack gap="xs">
      {table.state === 'first' && (
        <StatusIndicator type="inProgress">
          {t(($) => $.settings.warehouseFeed.firstLoad)}
        </StatusIndicator>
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
          {table.nextLoadAt && (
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
  const intervals = useIntervalLabels()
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
              data={Object.values(SiteWarehouseFeedInterval).map((value) => ({
                value,
                label: intervals[value],
              }))}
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
