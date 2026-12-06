import { Skeleton, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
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
  EntityId,
  LintFinding,
  SiteBroadcastOutsideWindowInput,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { hasSendingWindow } from '../../utils/sendingRules.ts'

// What the confirmation reads of a Broadcast of any Channel (ADR 0210): its audience, its Channel and
// Integration, and the lint's warnings of its saved message where the Channel has them.
export interface ConfirmedBroadcast {
  id: EntityId
  segmentId: EntityId | null
  integrationId: EntityId | null
  content: { channel: BroadcastChannel }
  warnings?: LintFinding[]
}

// What Schedule or Send now arms, shown before it does: the Recipients the saved Broadcast would
// take now (ADR 0149), whether or not a Send cap applies, and on SMS how many of them the Sending
// window would hold when it goes out (ADR 0134): at scheduledAt, the local date and time Schedule
// names on the Workspace's clock (ADR 0206), or now for Send now (null); its review, who wrote it
// and where it links (ADR 0132); and the lint's warnings of the saved message (ADR 0188). The count
// and the review are two reads, each under its own boundary, and neither holds the confirm button
// back: the review and the warnings warn. Nothing is armed until the person confirms.
export function DeliveryConfirmation({
  broadcast,
  scheduledAt,
  consequence,
  confirmLabel,
  onConfirm,
  onCancel,
}: {
  broadcast: ConfirmedBroadcast
  scheduledAt: string | null
  // What confirming does, when the title does not say it all (Send now starts at once).
  consequence?: string
  confirmLabel: string
  onConfirm: () => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  return (
    <ReviewConfirmation
      consequence={consequence}
      summary={
        <QueryBoundary
          fallback={<Skeleton height={40} />}
          errorTitle={t(($) => $.broadcasts.scheduleConfirm.countError)}
        >
          {broadcast.segmentId ? (
            <Recipients
              broadcast={broadcast}
              segmentId={broadcast.segmentId}
              scheduledAt={scheduledAt}
            />
          ) : null}
        </QueryBoundary>
      }
      review={<Review broadcastId={broadcast.id} />}
      confirmLabel={confirmLabel}
      onConfirm={onConfirm}
      onCancel={onCancel}
    >
      <LintWarnings warnings={broadcast.warnings} />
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
  segmentId,
  scheduledAt,
}: {
  broadcast: ConfirmedBroadcast
  segmentId: string
  scheduledAt: string | null
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: segment } = useSuspenseQuery(
    siteSegmentsGetOptions({ path: { workspaceId, id: segmentId } }),
  )
  const audience = {
    condition: segment.condition,
    channel: broadcast.content.channel,
    ...(broadcast.integrationId ? { integrationId: broadcast.integrationId } : {}),
  }
  const { data } = useSuspenseQuery(
    siteSegmentsPreviewOptions({ path: { workspaceId }, body: audience }),
  )
  const recipients = data.recipients ?? data.count
  return (
    <>
      <Text>{t(($) => $.broadcasts.scheduleConfirm.recipients, { count: recipients })}</Text>
      {hasSendingWindow(broadcast.content.channel) && (
        <QueryBoundary
          fallback={<Skeleton height={24} />}
          errorTitle={t(($) => $.broadcasts.scheduleConfirm.outsideWindowError)}
        >
          <OutsideWindow audience={audience} scheduledAt={scheduledAt} recipients={recipients} />
        </QueryBoundary>
      )}
    </>
  )
}

// The share of the recipients the Sending window would hold at the time chosen, asked of the same
// audience as the count, and when the last of them is reached; nothing while none is held.
function OutsideWindow({
  audience,
  scheduledAt,
  recipients,
}: {
  audience: Omit<SiteBroadcastOutsideWindowInput, 'scheduledAt'>
  scheduledAt: string | null
  recipients: number
}) {
  const { t } = useTranslation()
  const { formatDateTime, formatPercent } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    siteBroadcastsOutsideWindowOptions({
      path: { workspaceId },
      body: { ...audience, ...(scheduledAt !== null && { scheduledAt }) },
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
