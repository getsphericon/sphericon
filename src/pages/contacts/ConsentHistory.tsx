import { Badge, Button, Collapse, Group, Stack, Text, Timeline } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconChevronDown, IconChevronUp } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import type {
  ConfirmationProvenance,
  ConsentHistoryEntry,
  ConsentHistoryKind,
  DestinationConsentHistory,
  EngagementTrackingProvenance,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { OptOutMessageLink, SendingSourceName } from './consentNames.tsx'
import { useOptOutVias } from './optOutVias.ts'

interface Props {
  workspaceId: string
  history: DestinationConsentHistory[]
}

// ConsentHistory is a Channel's Consent history (ADR 0141), closed until asked for: per Destination,
// the current one first and past ones marked, a timeline of its facts in the order they occurred.
// An observation that changed nothing is shown at its own time as such (ADR 0154). A Channel with
// no kept fact shows nothing.
export function ConsentHistory({ workspaceId, history }: Props) {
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
          rightSection={<Chevron size={14} aria-hidden />}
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
      <PageHeader order={5} title={title} />
      <ConsentHistory {...props} />
    </Stack>
  )
}

function DestinationHistory({
  workspaceId,
  destination,
}: {
  workspaceId: string
  destination: DestinationConsentHistory
}) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Group gap="xs">
        <Text size="sm" fw={500}>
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
            <EntryDetails workspaceId={workspaceId} entry={entry} />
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
function EntryDetails({ workspaceId, entry }: { workspaceId: string; entry: ConsentHistoryEntry }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const vias = useOptOutVias()
  const provenances: Record<ConfirmationProvenance, string> = {
    double_opt_in: t(($) => $.contacts.emailProvenanceDoubleOptIn),
    keyword: t(($) => $.contacts.emailProvenanceKeyword),
    imported: t(($) => $.contacts.emailProvenanceImported),
    grandfathered: t(($) => $.contacts.emailProvenanceGrandfathered),
  }
  const trackingProvenances: Record<EngagementTrackingProvenance, string> = {
    page: t(($) => $.contacts.trackingProvenancePage),
    manual: t(($) => $.contacts.trackingProvenanceManual),
    imported: t(($) => $.contacts.trackingProvenanceImported),
    onsite_form: t(($) => $.contacts.trackingProvenanceOnsiteForm),
  }
  const reason = entry.suppressionReason
  const lines: { id: string; label: string; value: ReactNode }[] = [
    {
      id: 'provenance',
      label: t(($) => $.contacts.emailProvenance),
      value: entry.provenance ? provenances[entry.provenance] : null,
    },
    { id: 'wording', label: t(($) => $.contacts.emailWording), value: entry.wording },
    { id: 'source', label: t(($) => $.contacts.emailSource), value: entry.source },
    { id: 'brand', label: t(($) => $.contacts.emailBrand), value: entry.brand },
    {
      id: 'sendingSource',
      label: t(($) => $.contacts.historySendingSource),
      value: entry.sendingSource ? (
        <SendingSourceName workspaceId={workspaceId} source={entry.sendingSource} />
      ) : null,
    },
    {
      id: 'via',
      label: t(($) => $.contacts.emailOptOutVia),
      value: entry.via ? vias[entry.via] : null,
    },
    {
      id: 'message',
      label: t(($) => $.contacts.emailOptOutMessage),
      value: entry.message ? (
        <OptOutMessageLink workspaceId={workspaceId} message={entry.message} />
      ) : null,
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
