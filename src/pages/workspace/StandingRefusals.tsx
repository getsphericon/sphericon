import { EmptyState } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import type {
  ChannelStateChannel,
  EngagementTrackingProvenance,
  OptOutVia,
  SendingSourceKind,
  SiteContactHoldings,
  SiteHeldOptOut,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'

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
export function StandingRefusals({ held }: { held: SiteContactHoldings }) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()

  const channels: Record<ChannelStateChannel, string> = {
    email: t(($) => $.settings.privacy.channels.email),
    sms: t(($) => $.settings.privacy.channels.sms),
    telegram: t(($) => $.settings.privacy.channels.telegram),
  }
  const vias: Record<OptOutVia, string> = {
    keyword: t(($) => $.settings.privacy.vias.keyword),
    button: t(($) => $.settings.privacy.vias.button),
    block: t(($) => $.settings.privacy.vias.block),
    link: t(($) => $.settings.privacy.vias.link),
    one_click: t(($) => $.settings.privacy.vias.one_click),
    refused_send: t(($) => $.settings.privacy.vias.refused_send),
    manual: t(($) => $.settings.privacy.vias.manual),
    imported: t(($) => $.settings.privacy.vias.imported),
  }
  const provenances: Record<EngagementTrackingProvenance, string> = {
    page: t(($) => $.settings.privacy.trackingProvenances.page),
    manual: t(($) => $.settings.privacy.trackingProvenances.manual),
    imported: t(($) => $.settings.privacy.trackingProvenances.imported),
    onsite_form: t(($) => $.settings.privacy.trackingProvenances.onsite_form),
  }
  // What an opt-out is of, by the Workspace's name for its Sending source.
  const sources: Record<SendingSourceKind, (optOut: SiteHeldOptOut) => string> = {
    everything: () => t(($) => $.settings.privacy.optedOutOfEverything),
    broadcasts: () => t(($) => $.settings.privacy.optedOutOfBroadcasts),
    automation: (optOut) =>
      t(($) => $.settings.privacy.optedOutOfAutomation, { name: optOut.automationName ?? '-' }),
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
      minHeight={rows.length > 0 ? 0 : 150}
      withTableBorder
      striped
      records={rows}
      idAccessor="id"
      columns={[
        {
          accessor: 'refusal',
          title: t(($) => $.settings.privacy.refusalColumn),
        } satisfies FieldColumn<Row>,
        {
          accessor: 'channel',
          title: t(($) => $.settings.privacy.channelColumn),
        } satisfies FieldColumn<Row>,
        {
          accessor: 'how',
          title: t(($) => $.settings.privacy.howColumn),
        } satisfies FieldColumn<Row>,
        {
          accessor: 'since',
          title: t(($) => $.settings.privacy.sinceColumn),
        } satisfies FieldColumn<Row>,
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.privacy.standingEmpty)} />}
    />
  )
}
