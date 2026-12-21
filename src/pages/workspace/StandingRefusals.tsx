import { EmptyState } from '@mantine/core'
import type { QueryKey } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import type {
  SendingSourceKind,
  SiteContactHoldings,
  SiteHeldOptOut,
} from '../../generated/site-orval/models.ts'
import { useAnalyticsChannelNames } from '../../hooks/useAnalyticsChannelNames.ts'
import { useOptOutVias, useTrackingProvenances } from '../../hooks/useConsentLabels.ts'
import { useFormat } from '../../hooks/useFormat.ts'

// A refusal that stands for a looked-up address, whatever its kind: what it refuses, on which
// Channel, how it was made and since when (a dash where its kind does not say).
interface Row {
  id: string
  refusal: string
  channel: string
  how: string
  since: string
}

// StandingRefusals lists what still stands for a looked-up address or number (ADR 0141): its
// opt-outs, each with what it is of and how the person stopped, its active Suppressions with their
// cause, and its Engagement tracking refusals. They outlive an Erasure, so this is the one place
// an opt-out no Contact holds is seen. No row names the address: a phone number is never shown.
export function StandingRefusals({
  held,
  refreshQueryKey,
}: {
  held: SiteContactHoldings
  refreshQueryKey: QueryKey
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()

  const channels = useAnalyticsChannelNames()
  const vias = useOptOutVias()
  const provenances = useTrackingProvenances()
  // What an opt-out is of, by the Workspace's name for its Sending source.
  const sources: Record<SendingSourceKind, (optOut: SiteHeldOptOut) => string> = {
    everything: () => t(($) => $.settings.privacy.optedOutOfEverything),
    broadcasts: () => t(($) => $.settings.privacy.optedOutOfBroadcasts),
    automation: (optOut) =>
      t(($) => $.settings.privacy.optedOutOfAutomation, { name: optOut.automationName ?? '-' }),
    topic: (optOut) =>
      t(($) => $.settings.privacy.optedOutOfTopic, { name: optOut.topicName ?? '-' }),
  }

  const rows: Row[] = [
    ...held.standingOptOuts.map((optOut, i) => ({
      id: `opt-out-${i}`,
      refusal: sources[optOut.sendingSource.kind](optOut),
      channel: channels[optOut.channel],
      how: optOut.via === null ? '-' : vias[optOut.via],
      since: formatDateTime(optOut.optedOutAt),
    })),
    ...held.activeSuppressions.map((suppression, i) => ({
      id: `suppression-${i}`,
      refusal: t(($) => $.settings.privacy.suppressed, {
        reason: t(($) => $.suppressions.reasons[suppression.reason]),
      }),
      channel: channels[suppression.channel],
      how: '-',
      since: formatDateTime(suppression.suppressedAt),
    })),
    ...held.trackingRefusals.map((refusal, i) => ({
      id: `tracking-${i}`,
      refusal: t(($) => $.settings.privacy.trackingRefused),
      channel: channels[refusal.channel],
      how: provenances[refusal.provenance],
      // A tracking refusal carries no time of its own (its row is rewritten by an Erasure).
      since: '-',
    })),
  ]

  return (
    <DataTable
      refreshQueryKey={refreshQueryKey}
      rowClick="none"
      striped
      data={rows}
      columns={[
        { accessorKey: 'refusal', header: t(($) => $.settings.privacy.refusalColumn) },
        { accessorKey: 'channel', header: t(($) => $.settings.privacy.channelColumn) },
        { accessorKey: 'how', header: t(($) => $.settings.privacy.howColumn) },
        { accessorKey: 'since', header: t(($) => $.settings.privacy.sinceColumn) },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.privacy.standingEmpty)} />}
    />
  )
}
