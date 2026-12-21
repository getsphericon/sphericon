import { Button, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import type {
  EngagementTrackingChannel,
  EngagementTrackingConsent,
} from '../../generated/site-orval/models.ts'
import { getSiteContactConsentsGetSuspenseQueryOptions } from '../../generated/site-orval/site-consent/site-consent.ts'
import {
  useSiteEngagementTrackingGrantsCreate,
  useSiteEngagementTrackingRefusalsCreate,
} from '../../generated/site-orval/site-engagement-tracking/site-engagement-tracking.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useTrackingProvenances } from '../../hooks/useConsentLabels.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

interface Props {
  workspaceId: string
  contactId: string
}

// Whether the opens and clicks of the contact's messages are tracked, per Destination (ADR 0120):
// the consent recorded with who recorded it, or the Workspace's default and what it means now.
// A member records a refusal the person made by another route (a call, a reply) or a grant; a
// refusal can be lifted only by the person (ADR 0121), so Grant is disabled over one, with the
// reason beside it. The Destinations come from the read, never from the contact's fields: the
// consent is keyed by the Destination. They are the Engagement tracking entries of each Channel of
// the contact's consent read.
export function TrackingSection({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.contacts.trackingLoadError)}>
      <TrackingTable workspaceId={workspaceId} contactId={contactId} />
    </QueryBoundary>
  )
}

function TrackingTable({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const path = { workspaceId, contactId }
  const consentOptions = getSiteContactConsentsGetSuspenseQueryOptions(
    path.workspaceId,
    path.contactId,
  )
  const { channels } = useSuspenseQuery(consentOptions).data
  const destinations = channels.flatMap((channel) => channel.engagementTracking)

  const channelLabels: Record<EngagementTrackingChannel, string> = {
    email: t(($) => $.contacts.trackingChannelEmail),
    sms: t(($) => $.contacts.trackingChannelSms),
    telegram: t(($) => $.contacts.trackingChannelTelegram),
  }

  if (destinations.length === 0) {
    return null
  }

  return (
    <Stack>
      <Title order={5}>{t(($) => $.contacts.trackingTitle)}</Title>
      <Text c="dimmed" size="sm">
        {t(($) => $.contacts.trackingHint)}
      </Text>
      <DataTable
        searchPlaceholder={t(($) => $.table.searchDestination)}
        refreshQueryKey={consentOptions.queryKey}
        data={destinations}
        rowClick="none"
        getRowId={(consent) => `${consent.channel}:${consent.destination}`}
        columns={[
          {
            accessorKey: 'destination',
            header: t(($) => $.contacts.trackingDestination),
            cell: ({ row: { original: consent } }) => (
              <>
                <Text size="sm">{consent.destination}</Text>
                <Text c="dimmed" size="xs">
                  {channelLabels[consent.channel]}
                </Text>
              </>
            ),
          },
          {
            accessorKey: 'state',
            header: t(($) => $.contacts.trackingState),
            cell: ({ row: { original: consent } }) => <TrackingStatus consent={consent} />,
          },
          {
            id: 'actions',
            header: '',
            meta: { align: 'end' },
            cell: ({ row: { original: consent } }) => (
              <TrackingActions consent={consent} path={path} />
            ),
          },
        ]}
      />
    </Stack>
  )
}

// The color of each reading's badge, beside its word: a refusal red, a grant teal, the default gray.
const stateColors: Record<EngagementTrackingConsent['state'], string> = {
  granted: 'teal',
  denied: 'red',
  default: 'gray',
}

function TrackingActions({
  path,
  consent,
}: {
  path: { workspaceId: string; contactId: string }
  consent: EngagementTrackingConsent
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirmRefusal = useConfirmation()

  // A refused observation, the grant's or the refusal's (a grant over a refusal recorded meanwhile),
  // says why; the QueryClient reads the consent again, so the row shows what stands.
  const grant = useSiteEngagementTrackingGrantsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.contacts.trackingGrantedRecorded)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.trackingError),
        ),
    },
  })
  const refuse = useSiteEngagementTrackingRefusalsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.contacts.trackingRefused)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.trackingError),
        ),
    },
  })
  const body = { channel: consent.channel, destination: consent.destination }
  const onRefuse = () =>
    confirmRefusal({
      title: t(($) => $.contacts.trackingRefuseConfirmTitle),
      description: t(($) => $.contacts.trackingRefuseConfirmDescription, {
        destination: consent.destination,
      }),
      confirmLabel: t(($) => $.contacts.trackingRefuse),
      // Irreversible for a member and cascading (what was recorded is deleted): the typed tier.
      typedName: consent.destination,
      onConfirm: () =>
        refuse.mutate({ workspaceId: path.workspaceId, contactId: path.contactId, data: body }),
    })

  const denied = consent.state === 'denied'

  return (
    <Group gap="xs" justify="flex-end" wrap="nowrap">
      {denied ? (
        <Text c="dimmed" size="sm">
          {t(($) => $.contacts.trackingOnlyThePerson)}
        </Text>
      ) : null}
      {denied ? null : (
        <Button variant="default" size="xs" loading={refuse.isPending} onClick={onRefuse}>
          {t(($) => $.contacts.trackingRefuse)}
        </Button>
      )}
      {consent.state === 'granted' ? null : (
        <Button
          variant="default"
          size="xs"
          disabled={denied}
          loading={grant.isPending}
          onClick={() =>
            grant.mutate({ workspaceId: path.workspaceId, contactId: path.contactId, data: body })
          }
        >
          {t(($) => $.contacts.trackingGrant)}
        </Button>
      )}
    </Group>
  )
}

function TrackingStatus({ consent }: { consent: EngagementTrackingConsent }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const provenances = useTrackingProvenances()
  const status = {
    granted: t(($) => $.contacts.trackingGranted),
    denied: t(($) => $.contacts.trackingDenied),
    default:
      consent.effective === 'track'
        ? t(($) => $.contacts.trackingDefaultTrack)
        : t(($) => $.contacts.trackingDefaultDontTrack),
  }[consent.state]
  const details = consent.provenance
    ? [
        provenances[consent.provenance],
        consent.updatedAt
          ? t(($) => $.contacts.trackingSince, { at: formatDateTime(consent.updatedAt) })
          : null,
      ]
    : [t(($) => $.contacts.trackingDefaultDetails)]
  return (
    <DetailsBadge variant="light" color={stateColors[consent.state]} details={details}>
      {status}
    </DetailsBadge>
  )
}
