import { Button, Group, Stack, Text } from '@mantine/core'
import { IconSend } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import { headerControl } from '../../components/headerControl.ts'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import {
  siteConfirmationRequestsCreateMutation,
  siteContactConsentsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ChannelConsent,
  ChannelState,
  ConfirmationProvenance,
  DestinationConfirmation,
  StandingOptOut,
} from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { AttributeTable } from './AttributeTable.tsx'
import { ConsentHistory, PastConsent } from './ConsentHistory.tsx'
import { OptOutMessageLink, SendingSourceName } from './consentNames.tsx'
import { useOptOutVias } from './optOutVias.ts'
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
  const { channels } = useSuspenseQuery(
    siteContactConsentsGetOptions({ path: { workspaceId, contactId } }),
  ).data
  const email = channels.find((entry) => entry.channel === 'email')
  if (!email) {
    return null
  }
  if (email.destination === null) {
    return (
      <PastConsent
        title={t(($) => $.contacts.emailTitle)}
        workspaceId={workspaceId}
        history={email.history}
      />
    )
  }
  return (
    <Stack>
      <PageHeader order={5} title={t(($) => $.contacts.emailTitle)}>
        <Button.Group>
          <ConfirmationRequestButton workspaceId={workspaceId} contactId={contactId} />
          <RecordOptOut workspaceId={workspaceId} contactId={contactId} channel="email" />
        </Button.Group>
      </PageHeader>
      <EmailState email={email} />
      <EmailConfirmation confirmation={email.confirmation} />
      <OptOutTable workspaceId={workspaceId} optOuts={email.optOuts} />
      <ConsentHistory workspaceId={workspaceId} history={email.history} />
    </Stack>
  )
}

function ConfirmationRequestButton({ workspaceId, contactId }: Props) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  // A confirmation email of double opt-in (ADR 0013): sent by a job, or nothing when the address is
  // confirmed already, which the answer says.
  const confirmationRequest = useResourceMutation({
    mutation: siteConfirmationRequestsCreateMutation(),
    invalidate: false,
    successMessage: (data) =>
      data.status === 'confirmed'
        ? t(($) => $.contacts.confirmationRequestConfirmed)
        : t(($) => $.contacts.confirmationRequestSent),
    errorTitle: t(($) => $.contacts.confirmationRequestError),
  })

  return (
    <Button
      {...headerControl}
      leftSection={<IconSend size={14} aria-hidden />}
      loading={confirmationRequest.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.contacts.confirmationRequestConfirmTitle),
          description: t(($) => $.contacts.confirmationRequestConfirmDescription),
          confirmLabel: t(($) => $.contacts.confirmationRequest),
          onConfirm: () => confirmationRequest.mutate({ path: { workspaceId, contactId } }),
        })
      }
    >
      {t(($) => $.contacts.confirmationRequest)}
    </Button>
  )
}

// The color of each state's badge, beside its word: what keeps mail away red, what waits yellow.
const stateColors: Record<ChannelState, string> = {
  none: 'gray',
  may_receive: 'teal',
  needs_confirmation: 'yellow',
  opted_out: 'red',
  suppressed: 'red',
}

// EmailState is the address's one status, and in its popover why it holds.
function EmailState({ email }: { email: ChannelConsent }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const since = (at: string) => t(($) => $.contacts.emailStateSince, { at: formatDateTime(at) })
  // An opted-out address left everything or every Broadcast; with both standing, everything is what
  // keeps mail away.
  const optOut =
    email.optOuts.find((entry) => entry.sendingSource.kind === 'everything') ??
    email.optOuts.find((entry) => entry.sendingSource.kind === 'broadcasts')
  const { suppression } = email
  const labels: Record<ChannelState, string> = {
    none: t(($) => $.contacts.emailStateNone),
    may_receive: t(($) => $.contacts.emailStateMayReceive),
    needs_confirmation: t(($) => $.contacts.emailStateNeedsConfirmation),
    opted_out: t(($) => $.contacts.emailStateOptedOut),
    suppressed: t(($) => $.contacts.emailStateSuppressed),
  }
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
      <DetailsBadge variant="light" color={stateColors[email.state]} details={details[email.state]}>
        {labels[email.state]}
      </DetailsBadge>
    </Group>
  )
}

// EmailConfirmation is the address's Confirmation: how and when it was given, and the evidence an
// import or the API brought with it, only when it brought some.
function EmailConfirmation({ confirmation }: { confirmation: DestinationConfirmation | null }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const provenances: Record<ConfirmationProvenance, string> = {
    double_opt_in: t(($) => $.contacts.emailProvenanceDoubleOptIn),
    // An SMS-only way; the type covers every Channel, so the email section names it too.
    keyword: t(($) => $.contacts.emailProvenanceKeyword),
    imported: t(($) => $.contacts.emailProvenanceImported),
    grandfathered: t(($) => $.contacts.emailProvenanceGrandfathered),
  }
  if (!confirmation) {
    return (
      <Text c="dimmed" size="sm">
        {t(($) => $.contacts.emailNoConfirmation)}
      </Text>
    )
  }
  const evidence = [
    { label: t(($) => $.contacts.emailWording), value: confirmation.wording },
    { label: t(($) => $.contacts.emailSource), value: confirmation.source },
    { label: t(($) => $.contacts.emailBrand), value: confirmation.brand },
  ].flatMap(({ label, value }) => (value ? [{ label, value }] : []))
  return (
    <AttributeTable
      rows={[
        {
          label: t(($) => $.contacts.emailConfirmedAt),
          value: formatDateTime(confirmation.confirmedAt),
        },
        {
          label: t(($) => $.contacts.emailProvenance),
          value: provenances[confirmation.provenance],
        },
        ...evidence,
      ]}
    />
  )
}

// OptOutTable lists every opt-out standing on the address, one row per Sending source: what the
// person left, when, how and the message they answered. An opt-out of one Automation is listed
// though the address can still receive. While one stands, a line says that only the person can
// undo it (ADR 0121): there is no way to lift it here.
function OptOutTable({ workspaceId, optOuts }: { workspaceId: string; optOuts: StandingOptOut[] }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const vias = useOptOutVias()
  if (optOuts.length === 0) {
    return null
  }
  const records = optOuts.map((optOut) => ({
    ...optOut,
    id: `${optOut.sendingSource.kind}:${optOut.sendingSource.automationId ?? ''}`,
  }))
  return (
    <Stack gap="xs">
      <DataTable
        withTableBorder
        records={records}
        columns={[
          {
            accessor: 'sendingSource',
            title: t(($) => $.contacts.emailOptOutSource),
            render: (record) => (
              <SendingSourceName workspaceId={workspaceId} source={record.sendingSource} />
            ),
          },
          {
            accessor: 'optedOutAt',
            title: t(($) => $.contacts.emailOptOutAt),
            render: (record) => formatDateTime(record.optedOutAt),
          },
          {
            accessor: 'via',
            title: t(($) => $.contacts.emailOptOutVia),
            render: (record) => (record.via ? vias[record.via] : '—'),
          },
          {
            accessor: 'message',
            title: t(($) => $.contacts.emailOptOutMessage),
            render: (record) =>
              record.message ? (
                <OptOutMessageLink workspaceId={workspaceId} message={record.message} />
              ) : (
                '—'
              ),
          },
        ]}
      />
      <Text c="dimmed" size="sm">
        {t(($) => $.contacts.emailOnlyThePerson)}
      </Text>
    </Stack>
  )
}
