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
  SiteWarehouseFeedTable,
  SyncRunErrorCode,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteWarehouseFeedsGetSuspenseQueryOptions,
  useSiteWarehouseFeedsTurnOn,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { WarehouseFeedActions, WarehouseFeedIntervalSetting } from './WarehouseFeedControls.tsx'
import { useIntervalOptions } from './warehouseFeedIntervals.ts'

// How often the page asks how far a load is: the server goes on by itself.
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

function FeedState({ workspaceId, connectionId, canManage }: WarehouseFeedProps) {
  const { t } = useTranslation()
  const {
    data: { feed },
  } = useSuspenseQuery({
    ...getSiteWarehouseFeedsGetSuspenseQueryOptions(workspaceId, connectionId),
    refetchInterval: (query) => (query.state.data?.feed?.loading ? PROGRESS_REFETCH_MS : false),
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

function TableState({ table, paused }: { table: SiteWarehouseFeedTable; paused: boolean }) {
  const { t } = useTranslation()
  const errors: Record<SyncRunErrorCode, string> = {
    authorization_rejected: t(($) => $.settings.warehouseFeed.errors.authorizationRejected),
    permission_denied: t(($) => $.settings.warehouseFeed.errors.permissionDenied),
    setup_required: t(($) => $.settings.warehouseFeed.errors.setupRequired),
    settings_rejected: t(($) => $.settings.warehouseFeed.errors.settingsRejected),
    records_rejected: t(($) => $.settings.warehouseFeed.errors.recordsRejected),
    stream_unsupported: t(($) => $.settings.warehouseFeed.errors.unsupported),
    service_unavailable: t(($) => $.settings.warehouseFeed.errors.unavailable),
    request_refused: t(($) => $.settings.warehouseFeed.errors.requestRefused),
  }
  return (
    <Stack gap="xs">
      {table.state === 'first' && (
        <StatusIndicator type={paused ? 'stopped' : 'inProgress'}>
          {paused
            ? t(($) => $.settings.warehouseFeed.firstLoadPaused)
            : t(($) => $.settings.warehouseFeed.firstLoad)}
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
            {t(($) => $.settings.warehouseFeed.lastLoadFailed)}
          </StatusIndicator>
          <Text size="sm">{errors[table.error]}</Text>
          <Text size="sm" c="dimmed">
            {t(($) => $.settings.warehouseFeed.triedAgain)}
          </Text>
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
