import { Skeleton, Text } from '@mantine/core'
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
import { localTimeSpan } from '../../utils/broadcastSchedule.ts'
import { hasSendingWindow } from '../../utils/sendingRules.ts'

// What the confirmation reads of a Broadcast of any Channel (ADR 0210): its audience and Integration.
type ConfirmedBroadcast = Pick<SiteBroadcastState, 'id'> &
  Pick<SiteBroadcastFields, 'segmentId' | 'integrationId'>

// What Schedule or Send now arms, shown before it does: the Recipients the saved Broadcast would
// take now (ADR 0149), whether or not a Send cap applies, and on SMS how many of them the Sending
// window would hold when it goes out (ADR 0134): at the schedule Schedule names, a local date and
// time on the Workspace's clock (ADR 0206) or a local time in each Recipient's zone (ADR 0157), whose
// start and end it shows in the User's zone, or now for Send now (null); its review, who wrote it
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
  onConfirm: () => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  // A local time starts and ends being reached around the world: UTC+14 is the first time zone to
  // reach it and UTC-12 the last. The span is shown in the User's zone.
  const span = schedule?.kind === 'localTime' ? localTimeSpan(schedule.date, schedule.time) : null
  return (
    <ReviewConfirmation
      consequence={
        span === null
          ? consequence
          : t(($) => $.broadcasts.scheduleConfirm.span, {
              startsAt: formatDateTime(span.startsAt),
              endsAt: formatDateTime(span.endsAt),
            })
      }
      summary={
        <QueryBoundary
          fallback={<Skeleton height={40} />}
          errorTitle={t(($) => $.broadcasts.scheduleConfirm.countError)}
        >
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
      {hasSendingWindow(channel) && (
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

// The share of the recipients the Sending window would hold at the time chosen, asked of the same
// audience as the count, and when the last of them is reached; nothing while none is held.
function OutsideWindow({
  audience,
  schedule,
  recipients,
}: {
  audience: Omit<SiteBroadcastOutsideWindowInput, 'scheduledAt' | 'localTime'>
  schedule: SiteBroadcastScheduleInput | null
  recipients: number
}) {
  const { t } = useTranslation()
  const { formatDateTime, formatPercent } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    siteBroadcastsOutsideWindowOptions({
      path: { workspaceId },
      body: { ...audience, ...windowMoment(schedule) },
    }),
  )
  if (data.held === 0 || data.reachedAt === undefined) {
    return null
  }
  return (
    <Text>
      {t(($) => $.broadcasts.scheduleConfirm.outsideWindow, {
        count: data.held,
        share: formatPercent(recipients > 0 ? data.held / recipients : 1),
        reachedAt: formatDateTime(data.reachedAt),
      })}
    </Text>
  )
}

// The moment a Sending window is asked at: the Workspace-local date and time of a moment, the date
// and time of day of a local time (each Recipient is judged at its own due moment, ADR 0157), or none
// for now.
function windowMoment(
  schedule: SiteBroadcastScheduleInput | null,
): Pick<SiteBroadcastOutsideWindowInput, 'scheduledAt' | 'localTime'> {
  if (schedule === null) {
    return {}
  }
  return schedule.kind === 'moment'
    ? { scheduledAt: schedule.at }
    : { localTime: { date: schedule.date, time: schedule.time } }
}
