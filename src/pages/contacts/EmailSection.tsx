import { Button, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { StatusType } from '../../components/StatusIndicator.tsx'
import type {
  ChannelConsent,
  ChannelState,
  StandingOptOut,
} from '../../generated/site-orval/models.ts'
import {
  getSiteContactConsentsGetSuspenseQueryOptions,
  useSiteConfirmationRequestsCreate,
} from '../../generated/site-orval/site-consent/site-consent.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useOptOutVias } from '../../hooks/useConsentLabels.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { channelConsent } from './channelConsent.ts'
import { ConfirmationList } from './ConfirmationList.tsx'
import { ConsentHistory, PastConsent } from './ConsentHistory.tsx'
import type { ConsentNames } from './consentNames.tsx'
import { OptOutMessageLink, SendingSourceName } from './consentNames.tsx'
import { RecordOptOut } from './RecordOptOut.tsx'

interface Props {
  workspaceId: string
  contactId: string
}

// The Contact's email address as a Broadcast meets it (ADR 0141, ADR 0213), from the email entry of
// the Contact's consent read: its Channel state, with why in a popover; its Confirmation; the
// opt-outs that stand on it; the actions on the address, in the section's header; and its Consent
// history, closed, last. A Contact without an email address has no entry, and no section, unless the
// facts of an address it had are kept: then the section shows that history alone. Each part is a
// block of its own, stacked.
export function EmailSection(props: Props) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.contacts.emailLoadError)}>
      <EmailConsent {...props} />
    </QueryBoundary>
  )
}

function EmailConsent({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const consent = useSuspenseQuery(
    getSiteContactConsentsGetSuspenseQueryOptions(workspaceId, contactId),
  ).data
  const email = channelConsent(consent, 'email')
  if (!email) {
    return null
  }
  if (email.destination === null) {
    return (
      <PastConsent
        title={t(($) => $.contacts.emailTitle)}
        workspaceId={workspaceId}
        names={consent}
        history={email.history}
      />
    )
  }
  return (
    <Stack>
      <PageHeader order={2} title={t(($) => $.contacts.emailTitle)}>
        <Group gap="xs">
          <ConfirmationRequestButton
            workspaceId={workspaceId}
            contactId={contactId}
            address={email.destination}
          />
          <RecordOptOut workspaceId={workspaceId} contactId={contactId} entry={email} />
        </Group>
      </PageHeader>
      <EmailState email={email} />
      {email.confirmation ? (
        <ConfirmationList
          confirmation={email.confirmation}
          confirmedAtLabel={t(($) => $.contacts.emailConfirmedAt)}
        />
      ) : (
        <Text c="dimmed" size="sm">
          {t(($) => $.contacts.emailNoConfirmation)}
        </Text>
      )}
      <OptOutTable workspaceId={workspaceId} names={consent} optOuts={email.optOuts} />
      <ConsentHistory workspaceId={workspaceId} names={consent} history={email.history} />
    </Stack>
  )
}

function ConfirmationRequestButton({
  workspaceId,
  contactId,
  address,
}: Props & { address: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  // A confirmation email of double opt-in (ADR 0013): sent by a job, or nothing when the address is
  // confirmed already, which the answer says.
  const confirmationRequest = useSiteConfirmationRequestsCreate({
    mutation: {
      meta: { invalidates: false },
      onSuccess: (data) =>
        actionFeedback.success(
          data.outcome === 'alreadyConfirmed'
            ? t(($) => $.contacts.confirmationRequestConfirmed)
            : t(($) => $.contacts.confirmationRequestSent),
        ),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contacts.confirmationRequestError),
        ),
    },
  })

  return (
    <Button
      variant="default"
      loading={confirmationRequest.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.contacts.confirmationRequestConfirmTitle),
          name: address,
          description: t(($) => $.contacts.confirmationRequestConfirmDescription),
          confirmLabel: t(($) => $.contacts.confirmationRequest),
          onConfirm: () => confirmationRequest.mutate({ workspaceId, contactId }),
        })
      }
    >
      {t(($) => $.contacts.confirmationRequest)}
    </Button>
  )
}

const CHANNEL_STATE_TYPES: Record<ChannelState, StatusType> = {
  none: 'notStarted',
  may_receive: 'success',
  needs_confirmation: 'pending',
  opted_out: 'error',
  suppressed: 'error',
}

// EmailState is the address's one status, and in its popover why it holds.
function EmailState({ email }: { email: ChannelConsent }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const since = (at: string) => t(($) => $.contacts.emailStateSince, { at: formatDateTime(at) })
  // The opt-out that keeps mail away, as the consent read names it.
  const { optedOutBy: optOut, suppression } = email
  const details: Record<ChannelState, string[]> = {
    none: [t(($) => $.contacts.emailStateNoneDetails)],
    may_receive: [t(($) => $.contacts.emailStateMayReceiveDetails)],
    needs_confirmation: [t(($) => $.contacts.emailStateNeedsConfirmationDetails)],
    opted_out: optOut
      ? [
          optOut.sendingSource.kind === 'everything'
            ? t(($) => $.contacts.emailOptedOutOfEverything)
            : t(($) => $.contacts.emailOptedOutOfBroadcasts),
          since(optOut.optedOutAt),
        ]
      : [],
    suppressed: suppression
      ? [
          t(($) => $.contacts.emailSuppressedCause, {
            cause: t(($) => $.suppressions.reasons[suppression.reason]),
          }),
          since(suppression.suppressedAt),
        ]
      : [],
  }
  return (
    <Group>
      <StatusIndicator type={CHANNEL_STATE_TYPES[email.state]} details={details[email.state]}>
        {t(($) => $.channelStates[email.state])}
      </StatusIndicator>
    </Group>
  )
}

// OptOutTable lists every opt-out standing on the address, one row per Sending source: what the
// person left, when, how and the message they answered. An opt-out of one Automation is listed
// though the address can still receive. While one stands, a line says that only the person can
// undo it (ADR 0121): there is no way to lift it here.
function OptOutTable({
  optOuts,
  ...named
}: {
  workspaceId: string
  names: ConsentNames
  optOuts: StandingOptOut[]
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const vias = useOptOutVias()
  if (optOuts.length === 0) {
    return null
  }
  return (
    <Stack gap="xs">
      <DataTable
        rowClick="none"
        withTableBorder
        data={optOuts}
        getRowId={({ sendingSource: source }) =>
          `${source.kind}:${source.automationId ?? source.topicId ?? ''}`
        }
        columns={[
          {
            id: 'sendingSource',
            header: t(($) => $.contacts.emailOptOutSource),
            cell: ({ row: { original: record } }) => (
              <SendingSourceName {...named} source={record.sendingSource} />
            ),
          },
          {
            id: 'optedOutAt',
            header: t(($) => $.contacts.emailOptOutAt),
            cell: ({ row: { original: record } }) => formatDateTime(record.optedOutAt),
          },
          ...(optOuts.some((optOut) => optOut.returnedByCapture)
            ? [
                {
                  id: 'returnedByCapture',
                  header: t(($) => $.contacts.emailReturned),
                  cell: ({ row: { original: record } }: { row: { original: StandingOptOut } }) =>
                    record.returnedByCapture ? t(($) => $.contacts.capturedOnly) : '-',
                },
              ]
            : []),
          {
            id: 'via',
            header: t(($) => $.contacts.emailOptOutVia),
            cell: ({ row: { original: record } }) => (record.via ? vias[record.via] : '-'),
          },
          {
            id: 'message',
            header: t(($) => $.contacts.emailOptOutMessage),
            cell: ({ row: { original: record } }) =>
              record.message ? <OptOutMessageLink {...named} message={record.message} /> : '-',
          },
        ]}
      />
      <Text c="dimmed" size="sm">
        {t(($) => $.contacts.emailOnlyThePerson)}
      </Text>
    </Stack>
  )
}
