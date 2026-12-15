import { Alert, Skeleton, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import {
  siteBroadcastsOutsideWindowOptions,
  siteBroadcastsReviewOptions,
  siteSegmentsGetOptions,
  siteSegmentsPreviewOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  BroadcastChannel,
  SiteBroadcastFields,
  SiteBroadcastOutsideWindowInput,
  SiteBroadcastScheduleInput,
  SiteBroadcastState,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { hasSendingWindow } from '../../utils/sendingRules.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

// What the confirmation reads of a Broadcast of any Channel (ADR 0210): its audience and Integration.
type ConfirmedBroadcast = Pick<SiteBroadcastState, 'id'> &
  Pick<SiteBroadcastFields, 'segmentId' | 'integrationId'>

// What Schedule or Send now arms, shown before it does: the Recipients the saved Broadcast would
// take now (ADR 0149), whether or not a Send cap applies, and on SMS how many of them the Sending
// window would hold when it goes out (ADR 0134): at the schedule Schedule names, a local date and
// time on the Workspace's clock (ADR 0206), which it repeats with the zone, or a local time in each
// Recipient's zone (ADR 0157), whose start and end the server answers and it shows in the User's
// zone, or now for Send now (null); its review, who wrote it
// and where it links (ADR 0132); and what its Channel's page adds under them (`notes`: email's lint
// warnings of the saved message, ADR 0188). The count and the review are two reads, each under its
// own boundary, and neither holds the confirm button back: the review and the notes warn. Nothing
// is armed until the person confirms.
export function DeliveryConfirmation({
  broadcast,
  channel,
  notes,
  schedule,
  consequence,
  confirmLabel,
  pending,
  refusal,
  onConfirm,
  onCancel,
}: {
  broadcast: ConfirmedBroadcast
  channel: BroadcastChannel
  notes: ReactNode
  schedule: SiteBroadcastScheduleInput | null
  // What confirming does, when the title does not say it all (Send now starts at once).
  consequence?: string
  confirmLabel: string
  // The delivery is under way: the confirm button waits.
  pending: boolean
  // Why the delivery was refused, shown here and not as a toast behind the dialog (a local time
  // that has passed); null while nothing was.
  refusal: string | null
  onConfirm: () => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  return (
    <ReviewConfirmation
      {...(consequence !== undefined && { consequence })}
      pending={pending}
      summary={
        <QueryBoundary
          fallback={<Skeleton height={40} />}
          errorTitle={t(($) => $.broadcasts.scheduleConfirm.countError)}
        >
          {schedule?.kind === 'moment' && <Moment at={schedule.at} />}
          {broadcast.segmentId ? (
            <Recipients
              broadcast={broadcast}
              channel={channel}
              segmentId={broadcast.segmentId}
              schedule={schedule}
            />
          ) : null}
        </QueryBoundary>
      }
      review={<Review broadcastId={broadcast.id} />}
      confirmLabel={confirmLabel}
      onConfirm={onConfirm}
      onCancel={onCancel}
    >
      {refusal !== null && (
        <Alert color="red" title={t(($) => $.alerts.broadcastSendErrorTitle)}>
          {refusal}
        </Alert>
      )}
      {notes}
    </ReviewConfirmation>
  )
}

// The review of the stored Broadcast, read afresh just before the confirmation opens.
function Review({ broadcastId }: { broadcastId: string }) {
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    siteBroadcastsReviewOptions({ path: { workspaceId, id: broadcastId } }),
  )
  return (
    <ReviewBlock authors={data.authors} segmentAuthor={data.segmentAuthor} hosts={data.hosts} />
  )
}

// The count is the segment preview's recipients on the Broadcast's Channel and Integration, by its
// Segment's condition as it is now (the one Schedule copies): the figure Schedule answers too. It is
// the count at Schedule; who receives it is settled when it sends.
function Recipients({
  broadcast,
  channel,
  segmentId,
  schedule,
}: {
  broadcast: ConfirmedBroadcast
  channel: BroadcastChannel
  segmentId: string
  schedule: SiteBroadcastScheduleInput | null
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: segment } = useSuspenseQuery(
    siteSegmentsGetOptions({ path: { workspaceId, id: segmentId } }),
  )
  const audience = {
    condition: segment.condition,
    channel,
    ...(broadcast.integrationId ? { integrationId: broadcast.integrationId } : {}),
  }
  const { data } = useSuspenseQuery(
    siteSegmentsPreviewOptions({ path: { workspaceId }, body: audience }),
  )
  const recipients = data.recipients ?? data.count
  return (
    <>
      <Text>{t(($) => $.broadcasts.scheduleConfirm.recipients, { count: recipients })}</Text>
      {asksTheServer(channel, schedule) && (
        <QueryBoundary
          fallback={<Skeleton height={24} />}
          errorTitle={t(($) => $.broadcasts.scheduleConfirm.outsideWindowError)}
        >
          <OutsideWindow audience={audience} schedule={schedule} recipients={recipients} />
        </QueryBoundary>
      )}
    </>
  )
}

// Whether the confirmation asks the server about the schedule: a Channel with a Sending window asks
// at any time, now included, and a local time asks on any Channel, for the server alone knows when
// its send starts and ends.
function asksTheServer(channel: BroadcastChannel, schedule: SiteBroadcastScheduleInput | null) {
  return hasSendingWindow(channel) || schedule?.kind === 'localTime'
}

// When a moment goes out, as the Workspace's clock reads it, with the zone (ADR 0206).
function Moment({ at }: { at: string }) {
  const { t } = useTranslation()
  const { formatLocalDateTime } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <Text>
      {t(($) => $.broadcasts.scheduleConfirm.moment, {
        at: formatLocalDateTime(at),
        zone: workspace?.timezone ?? 'UTC',
      })}
    </Text>
  )
}

// What the server answers of the schedule: when a local time's send starts and ends, in the User's
// zone, whatever the Channel and whoever is held; then, on a Channel with a Sending window, the
// share of the recipients the window would hold at the time chosen, asked of the same audience as the
// count, and when the last of them is reached, nothing while none is held.
function OutsideWindow({
  audience,
  schedule,
  recipients,
}: {
  audience: Omit<SiteBroadcastOutsideWindowInput, 'schedule'>
  schedule: SiteBroadcastScheduleInput | null
  recipients: number
}) {
  const { t } = useTranslation()
  const { formatDateTime, formatPercent } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    siteBroadcastsOutsideWindowOptions({
      path: { workspaceId },
      body: { ...audience, ...(schedule !== null && { schedule }) },
    }),
  )
  const answered = data.schedule
  return (
    <>
      {answered?.kind === 'localTime' && (
        <Text>
          {t(($) => $.broadcasts.scheduleConfirm.span, {
            startsAt: formatDateTime(answered.startsAt),
            endsAt: formatDateTime(answered.endsAt),
          })}
        </Text>
      )}
      {data.held > 0 && data.reachedAt !== undefined && (
        <Text>
          {t(($) => $.broadcasts.scheduleConfirm.outsideWindow, {
            count: data.held,
            share: formatPercent(recipients > 0 ? data.held / recipients : 1),
            reachedAt: formatDateTime(data.reachedAt),
          })}
        </Text>
      )}
    </>
  )
}
