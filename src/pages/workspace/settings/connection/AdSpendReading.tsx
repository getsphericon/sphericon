import { Alert, Button, DataList, Group, Stack, Text, Title } from '@mantine/core'
import { useQuery, useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { RelativeTime } from '../../../../components/RelativeTime.tsx'
import { SettingItem } from '../../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../../components/Skeletons.tsx'
import { SpendPlaces } from '../../../../components/SpendPlaces.tsx'
import { StatusIndicator } from '../../../../components/StatusIndicator.tsx'
import type {
  SiteAdSpendDefinition,
  SiteAdSpendOverlapChoice,
  SiteAdSpendReadingSettings,
} from '../../../../generated/site-orval/models.ts'
import {
  getSiteAdSpendReadingsGetQueryKey,
  getSiteAdSpendReadingsGetQueryOptions,
  getSiteAdSpendReadingsGetSuspenseQueryOptions,
  useSiteAdSpendReadingsRead,
  useSiteAdSpendReadingsSettleOverlap,
  useSiteAdSpendReadingsTurnOff,
  useSiteAdSpendReadingsTurnOn,
} from '../../../../generated/site-orval/site-ad-spend/site-ad-spend.ts'
import { getSiteConnectionsGetQueryOptions } from '../../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { AdSpendReadingRuns } from './AdSpendReadingRuns.tsx'
import { useAdSpendErrors } from './useAdSpendErrors.ts'

// How often the page asks about a reading: the server reads, fails and goes on by itself.
const PROGRESS_REFETCH_MS = 10_000

interface AdSpendReadingProps {
  workspaceId: string
  connectionId: string
  /** What the Provider says of its spend, undefined when the catalog no longer lists it: a reading turned on before stays in reach. */
  adSpend: SiteAdSpendDefinition | undefined
  /** Whether the Member may turn the reading on and change it; the rest only see its state. */
  canManage: boolean
}

// The block of a Connection's page whose Provider tells ad spend (ADR 0427): the state of the reading, turning it on
// and off, the choice about spend given before, and the recent reads.
export function AdSpendReading(props: AdSpendReadingProps) {
  const { t } = useTranslation()
  const { workspaceId, connectionId, adSpend } = props
  const { data } = useQuery({
    ...getSiteAdSpendReadingsGetQueryOptions(workspaceId, connectionId),
    enabled: !adSpend,
  })
  if (!adSpend && !data?.reading) {
    return null
  }
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.adSpendReading.title)}</Title>
      <Text variant="description">{t(($) => $.settings.adSpendReading.description)}</Text>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.adSpendReading.loadError)}
      >
        <ReadingState {...props} />
      </QueryBoundary>
    </Stack>
  )
}

// One that waits or is paused is asked about too: the read that ended so, and the status of the Connection, may
// come in after the state did, and another Member may have it go on.
const refetchWhile = (reading: SiteAdSpendReadingSettings | null | undefined) =>
  reading ? PROGRESS_REFETCH_MS : false

function ReadingState(props: AdSpendReadingProps) {
  const { t } = useTranslation()
  const { workspaceId, connectionId, adSpend, canManage } = props
  const {
    data: { reading },
  } = useSuspenseQuery({
    ...getSiteAdSpendReadingsGetSuspenseQueryOptions(workspaceId, connectionId),
    refetchInterval: (query) => refetchWhile(query.state.data?.reading),
  })
  // A reading that fails, or goes on, changes the status of the Connection, which the head of the page shows.
  useQuery({
    ...getSiteConnectionsGetQueryOptions(workspaceId, connectionId),
    refetchInterval: refetchWhile(reading),
  })
  if (reading) {
    return <TurnedOnReading {...props} reading={reading} />
  }
  return canManage && adSpend ? (
    <TurnOn workspaceId={workspaceId} connectionId={connectionId} adSpend={adSpend} />
  ) : (
    <Text size="sm">{t(($) => $.settings.adSpendReading.off)}</Text>
  )
}

function TurnOn({
  workspaceId,
  connectionId,
  adSpend,
}: {
  workspaceId: string
  connectionId: string
  adSpend: SiteAdSpendDefinition
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const turnOn = useSiteAdSpendReadingsTurnOn({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.adSpendReading.turnedOn)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.adSpendReading.turnOnError),
        ),
    },
  })
  return (
    <>
      <Text size="sm">
        {adSpend.historyDays > 0
          ? t(($) => $.settings.adSpendReading.firstRead, { count: adSpend.historyDays })
          : t(($) => $.settings.adSpendReading.firstReadWhole)}
      </Text>
      <Text size="sm">
        {t(($) => $.settings.adSpendReading.needsRight, { permission: adSpend.permission })}
      </Text>
      <Group>
        <Button
          loading={turnOn.isPending}
          onClick={() => turnOn.mutate({ workspaceId, connectionId })}
        >
          {t(($) => $.settings.adSpendReading.turnOn)}
        </Button>
      </Group>
    </>
  )
}

type TurnedOnProps = AdSpendReadingProps & { reading: SiteAdSpendReadingSettings }

function TurnedOnReading(props: TurnedOnProps) {
  const { t } = useTranslation()
  const { workspaceId, connectionId, adSpend, canManage, reading } = props
  const failure = useAdSpendErrors(adSpend?.permission)
  const failed = reading.error && failure[reading.error]
  return (
    <Stack>
      {reading.state === 'overlap' && <Overlap {...props} />}
      <DataList>
        <SettingItem label={t(($) => $.settings.adSpendReading.state)}>
          <Stack gap="xs">
            <ReadingStatus reading={reading} reason={failed?.reason} />
            {failed?.action && <Text size="sm">{failed.action}</Text>}
          </Stack>
        </SettingItem>
        <SettingItem label={t(($) => $.settings.adSpendReading.lastRead)}>
          {reading.lastReadAt ? (
            <RelativeTime ticking value={reading.lastReadAt} />
          ) : (
            t(($) => $.settings.adSpendReading.never)
          )}
        </SettingItem>
        {reading.nextReadAt && (
          <SettingItem label={t(($) => $.settings.adSpendReading.nextRead)}>
            <RelativeTime ticking value={reading.nextReadAt} />
          </SettingItem>
        )}
      </DataList>
      {canManage && <Actions {...props} />}
      <AdSpendReadingRuns
        workspaceId={workspaceId}
        connectionId={connectionId}
        permission={adSpend?.permission}
        refetchInterval={refetchWhile(reading)}
      />
    </Stack>
  )
}

function ReadingStatus({
  reading: { state, error },
  reason,
}: {
  reading: SiteAdSpendReadingSettings
  reason: string | undefined
}) {
  const { t } = useTranslation()
  if (state === 'paused') {
    return (
      <StatusIndicator type="stopped">
        {t(($) => $.settings.adSpendReading.states.paused)}
      </StatusIndicator>
    )
  }
  if (state === 'overlap') {
    return (
      <StatusIndicator type="warning">
        {t(($) => $.settings.adSpendReading.states.overlap)}
      </StatusIndicator>
    )
  }
  if (error) {
    return (
      <StatusIndicator type="error" details={reason ? [reason] : []}>
        {t(($) => $.settings.adSpendReading.states.failed)}
      </StatusIndicator>
    )
  }
  return state === 'history' ? (
    <StatusIndicator type="inProgress">
      {t(($) => $.settings.adSpendReading.states.history)}
    </StatusIndicator>
  ) : (
    <StatusIndicator type="success">
      {t(($) => $.settings.adSpendReading.states.following)}
    </StatusIndicator>
  )
}

// Spend that a person gave before for the same campaigns and days. Nothing of it is counted twice before the choice.
function Overlap({ workspaceId, connectionId, canManage, reading }: TurnedOnProps) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const confirm = useConfirmation()
  const client = useQueryClient()
  const settle = useSiteAdSpendReadingsSettleOverlap({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.adSpendReading.overlap.settled)),
      onError: (error) => {
        feedback.error(
          error,
          t(($) => $.settings.adSpendReading.overlap.error),
        )
        // Refused when the read waits for other places by now, which are shown then.
        void client.invalidateQueries({
          queryKey: getSiteAdSpendReadingsGetQueryKey(workspaceId, connectionId),
        })
      },
    },
  })
  // The choice is for the places on the screen when its button was pressed: the state is read anew while the
  // confirmation is open.
  const places = reading.overlap.map(({ origin, accountId }) => ({ origin, accountId }))
  const choose = (choice: SiteAdSpendOverlapChoice) =>
    settle.mutate({ workspaceId, connectionId, data: { places, choice } })
  return (
    <Alert color="yellow" title={t(($) => $.settings.adSpendReading.overlap.title)}>
      <Stack gap="xs">
        <Text size="sm">{t(($) => $.settings.adSpendReading.overlap.description)}</Text>
        <SpendPlaces places={reading.overlap} />
        {canManage && (
          <Group gap="xs">
            <Button
              variant="default"
              disabled={settle.isPending}
              onClick={() =>
                confirm({
                  title: t(($) => $.settings.adSpendReading.overlap.replaceTitle),
                  description: t(($) => $.settings.adSpendReading.overlap.replaceDescription),
                  confirmLabel: t(($) => $.settings.adSpendReading.overlap.replace),
                  onConfirm: () => choose('replace'),
                })
              }
            >
              {t(($) => $.settings.adSpendReading.overlap.replace)}
            </Button>
            <Button variant="default" disabled={settle.isPending} onClick={() => choose('add')}>
              {t(($) => $.settings.adSpendReading.overlap.add)}
            </Button>
          </Group>
        )}
      </Stack>
    </Alert>
  )
}

function Actions({ workspaceId, connectionId, reading }: TurnedOnProps) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const confirm = useConfirmation()
  const target = { workspaceId, connectionId }
  const read = useSiteAdSpendReadingsRead({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.adSpendReading.readStarted)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.adSpendReading.readError),
        ),
    },
  })
  const turnOff = useSiteAdSpendReadingsTurnOff({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.adSpendReading.turnedOff)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.adSpendReading.turnOffError),
        ),
    },
  })
  return (
    <Group gap="xs">
      {(reading.state === 'history' || reading.state === 'following') && (
        <Button variant="default" loading={read.isPending} onClick={() => read.mutate(target)}>
          {t(($) => $.settings.adSpendReading.readNow)}
        </Button>
      )}
      <Button
        variant="default"
        loading={turnOff.isPending}
        onClick={() =>
          confirm({
            title: t(($) => $.settings.adSpendReading.turnOffTitle),
            description: t(($) => $.settings.adSpendReading.turnOffDescription),
            confirmLabel: t(($) => $.settings.adSpendReading.turnOff),
            onConfirm: () => turnOff.mutate(target),
          })
        }
      >
        {t(($) => $.settings.adSpendReading.turnOff)}
      </Button>
    </Group>
  )
}
