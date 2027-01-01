import { Badge, Button, Collapse, Group, Stack, Text, Timeline } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconChevronDown, IconChevronUp } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import type {
  ConsentHistoryEntry,
  ConsentHistoryKind,
  DestinationConsentHistory,
} from '../../generated/site-orval/models.ts'
import {
  useConfirmationProvenances,
  useOptOutVias,
  useTrackingProvenances,
} from '../../hooks/useConsentLabels.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import type { ConsentNames } from './consentNames.tsx'
import { OptOutMessageLink, SendingSourceName } from './consentNames.tsx'

interface Props {
  workspaceId: string
  // The consent read's names of the Automations and Broadcasts the facts name.
  names: ConsentNames
  history: DestinationConsentHistory[]
}

// ConsentHistory is a Channel's Consent history (ADR 0141), closed until asked for: per Destination,
// the current one first and past ones marked, a timeline of its facts in the order they occurred.
// An observation that changed nothing is shown at its own time as such (ADR 0154). A Channel with
// no kept fact shows nothing.
export function ConsentHistory({ workspaceId, names, history }: Props) {
  const { t } = useTranslation()
  const [opened, { toggle }] = useDisclosure(false)
  if (history.length === 0) {
    return null
  }
  const Chevron = opened ? IconChevronUp : IconChevronDown
  return (
    <Stack gap="xs">
      <Group>
        <Button
          variant="subtle"
          size="compact-sm"
          aria-expanded={opened}
          rightSection={<Icon icon={Chevron} />}
          onClick={toggle}
        >
          {t(($) => $.contacts.historyTitle)}
        </Button>
      </Group>
      <Collapse expanded={opened}>
        <Stack>
          {history.map((destination) => (
            <DestinationHistory
              key={`${destination.destination ?? ''}:${String(destination.current)}`}
              workspaceId={workspaceId}
              names={names}
              destination={destination}
            />
          ))}
        </Stack>
      </Collapse>
    </Stack>
  )
}

// PastConsent is the section of a Channel the Contact has no Destination on now but had one whose
// facts are kept: its title and the history alone, with no state and no action.
export function PastConsent({ title, ...props }: Props & { title: string }) {
  return (
    <Stack>
      <PageHeader order={2} title={title} />
      <ConsentHistory {...props} />
    </Stack>
  )
}

function DestinationHistory({
  destination,
  ...named
}: Omit<Props, 'history'> & { destination: DestinationConsentHistory }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Group gap="xs">
        <Text size="sm" variant="strong">
          {destination.destination ?? t(($) => $.contacts.historyUnknownTelegramUser)}
        </Text>
        {destination.current ? null : (
          <Badge variant="light" color="gray">
            {t(($) => $.contacts.historyPast)}
          </Badge>
        )}
      </Group>
      <Timeline bulletSize={12} lineWidth={2}>
        {destination.entries.map((entry, index) => (
          // oxlint-disable-next-line react/no-array-index-key -- the facts are only read, in the server's order, and two may be alike
          <Timeline.Item key={index} title={<EntryTitle entry={entry} />}>
            <EntryDetails {...named} entry={entry} />
          </Timeline.Item>
        ))}
      </Timeline>
    </Stack>
  )
}

function EntryTitle({ entry }: { entry: ConsentHistoryEntry }) {
  const { t } = useTranslation()
  const titles: Record<ConsentHistoryKind, string> = {
    confirmed: t(($) => $.contacts.historyConfirmed),
    opted_out: t(($) => $.contacts.historyOptedOut),
    returned: t(($) => $.contacts.historyReturned),
    suppressed: t(($) => $.contacts.historySuppressed),
    suppression_lifted: t(($) => $.contacts.historySuppressionLifted),
    tracking_granted: t(($) => $.contacts.historyTrackingGranted),
    tracking_denied: t(($) => $.contacts.historyTrackingDenied),
  }
  return titles[entry.kind]
}

// EntryDetails is what a fact says beside its kind: when, and the parts its kind carries.
function EntryDetails({
  entry,
  ...named
}: Omit<Props, 'history'> & { entry: ConsentHistoryEntry }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const vias = useOptOutVias()
  const provenances = useConfirmationProvenances()
  const trackingProvenances = useTrackingProvenances()
  const reason = entry.suppressionReason
  const returnVias = {
    account: t(($) => $.contacts.historyReturnVia.account),
    api: t(($) => $.contacts.historyReturnVia.api),
    confirmation: t(($) => $.contacts.historyReturnVia.confirmation),
    page: t(($) => $.contacts.historyReturnVia.page),
    start: t(($) => $.contacts.historyReturnVia.start),
    unblock: t(($) => $.contacts.historyReturnVia.unblock),
  }
  const liftedRefusalLabel = entry.liftedRefusal
    ? t(($) => $.contacts.historyLiftedSmsOptOutYes)
    : t(($) => $.contacts.historyLiftedSmsOptOutNo)
  const lines: { id: string; label: string; value: ReactNode }[] = [
    {
      id: 'provenance',
      label: t(($) => $.contacts.emailProvenance),
      value: entry.provenance ? provenances[entry.provenance] : null,
    },
    {
      id: 'liftedRefusal',
      label: t(($) => $.contacts.historyLiftedSmsOptOut),
      value: entry.liftedRefusal === null ? null : liftedRefusalLabel,
    },
    { id: 'wording', label: t(($) => $.contacts.emailWording), value: entry.wording },
    { id: 'source', label: t(($) => $.contacts.emailSource), value: entry.source },
    { id: 'brand', label: t(($) => $.contacts.emailBrand), value: entry.brand },
    {
      id: 'sendingSource',
      label: t(($) => $.contacts.historySendingSource),
      value: entry.sendingSource ? (
        <SendingSourceName {...named} source={entry.sendingSource} />
      ) : null,
    },
    {
      id: 'via',
      label: t(($) => $.contacts.emailOptOutVia),
      value: entry.via && !entry.returnVia ? vias[entry.via] : null,
    },
    {
      id: 'returnVia',
      label: t(($) => $.contacts.historyReturnOrigin),
      value: entry.returnVia ? returnVias[entry.returnVia] : null,
    },
    {
      id: 'message',
      label: t(($) => $.contacts.emailOptOutMessage),
      value: entry.message ? <OptOutMessageLink {...named} message={entry.message} /> : null,
    },
    {
      id: 'reason',
      label: t(($) => $.contacts.historySuppressionReason),
      value: reason ? t(($) => $.suppressions.reasons[reason]) : null,
    },
    {
      id: 'trackingProvenance',
      label: t(($) => $.contacts.emailProvenance),
      value: entry.trackingProvenance ? trackingProvenances[entry.trackingProvenance] : null,
    },
  ]
  return (
    <Stack gap={0}>
      <Text c="dimmed" size="xs">
        {formatDateTime(entry.occurredAt)}
      </Text>
      {entry.captured ? (
        <Text c="dimmed" size="sm">
          {t(($) => $.contacts.capturedOnly)}
        </Text>
      ) : null}
      {entry.changedNothing ? (
        <Text c="dimmed" size="sm">
          {t(($) => $.contacts.historyChangedNothing)}
        </Text>
      ) : null}
      {lines.flatMap(({ id, label, value }) =>
        value ? (
          <Text key={id} size="sm">
            {label}: {value}
          </Text>
        ) : (
          []
        ),
      )}
    </Stack>
  )
}
