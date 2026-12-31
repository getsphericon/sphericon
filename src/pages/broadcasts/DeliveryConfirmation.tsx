import { Alert, List, Skeleton, Text } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Trans, useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SegmentAudience } from '../../components/segments/SegmentAudience.tsx'
import { SiteErrorCode } from '../../generated/site-orval/models.ts'
import type {
  BroadcastChannel,
  SiteReviewRefusal,
  ReviewWarning,
  SiteBroadcastFields,
  SiteSendingWindowForecastInput,
  SplitTestSampleSize,
  SiteBroadcastScheduleInput,
  SiteBroadcastState,
} from '../../generated/site-orval/models.ts'
import {
  getSiteBroadcastsReviewSuspenseQueryOptions,
  getSiteSendingWindowForecastsCreateSuspenseQueryOptions,
} from '../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as segmentRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { Route as privacyRoute } from '../../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { formatDateTime as formatInZone } from '../../utils/datetime.ts'
import { hasSendingWindow } from '../../utils/sendingRules.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { plannedStartOf } from './broadcastValues.ts'

// What the confirmation reads of a Broadcast of any Channel (ADR 0210): its audience and Integration.
type ConfirmedBroadcast = Pick<SiteBroadcastState, 'id' | 'segmentVersion'> &
  Pick<SiteBroadcastFields, 'integrationId'>

// What Schedule or Send now arms, shown before it does: the Recipients the saved Broadcast would
// take now (ADR 0149) and every refusal Schedule would answer it with, both from its review
// (ADR 0272, read afresh by the editor), and on SMS how many of them the Sending
// window would hold when it goes out (ADR 0134): at the schedule Schedule names, a local date and
// time on the Workspace's clock (ADR 0206), which it repeats with the zone, or a local time in each
// Recipient's zone (ADR 0157), whose start and end the server answers and it shows in the User's
// zone, or now for Send now (null); its review, who wrote it
// and where it links (ADR 0132); and what the review warns of (Content checks, the Send cap, a jump
// in volume, ADR 0272). The count and the review are two reads, each under its
// own boundary, and neither holds the confirm button back: the review and the warnings inform. Nothing
// is armed until the person confirms, and a review that lists refusals offers no confirm.
export function DeliveryConfirmation({
  broadcast,
  channel,
  segmentId,
  recipients,
  testRecipients,
  leftOutUnverified,
  sampleSize,
  refusals,
  warnings,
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
  // The Segment the review read the Broadcast to be sent to, which the counts are of: another
  // session may have changed it since the editor loaded. Undefined while none is chosen.
  segmentId: string | undefined
  // The Recipients the review counted; undefined while no audience is chosen.
  recipients: number | undefined
  // How many of them are in the test share of a Split test (ADR 0152); undefined without one.
  testRecipients: number | undefined
  // How many the audience leaves out for an unverified address alone (ADR 0428); undefined for none.
  leftOutUnverified: number | undefined
  // Each Variant's test group against the size needed; undefined without a Split test.
  sampleSize: SplitTestSampleSize | undefined
  // Every reason Schedule would refuse the Broadcast, which the editor also placed on their fields.
  refusals: readonly SiteReviewRefusal[]
  // What the review warns of; none of it blocks.
  warnings: readonly ReviewWarning[]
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
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <ReviewConfirmation
      {...(consequence !== undefined && { consequence })}
      pending={pending}
      confirmDisabled={refusals.length > 0}
      summary={
        <QueryBoundary
          fallback={<Skeleton height={40} />}
          errorTitle={t(($) => $.broadcasts.scheduleConfirm.countError)}
        >
          {schedule?.kind === 'moment' && <Moment at={schedule.at} />}
          <SegmentAudience
            workspaceId={workspaceId}
            segmentId={segmentId ?? null}
            segmentVersion={broadcast.segmentVersion}
          />
          {segmentId !== undefined && recipients !== undefined ? (
            <Recipients
              broadcast={broadcast}
              channel={channel}
              segmentId={segmentId}
              recipients={recipients}
              testRecipients={testRecipients}
              leftOutUnverified={leftOutUnverified}
              sampleSize={sampleSize}
              schedule={schedule}
            />
          ) : null}
        </QueryBoundary>
      }
      review={<Review broadcastId={broadcast.id} schedule={schedule} />}
      confirmLabel={confirmLabel}
      onConfirm={onConfirm}
      onCancel={onCancel}
    >
      {refusals.length > 0 && (
        <Alert color="red" title={t(($) => $.broadcasts.scheduleConfirm.refusals)}>
          <List>
            {refusals.map((r) => (
              <List.Item key={`${r.code}${r.field ?? ''}${r.message}`}>
                {r.message}
                {r.code === SiteErrorCode.consent_statement_required && (
                  <>
                    {' '}
                    <AnchorLink to={privacyRoute.to} params={{ workspaceId }}>
                      {t(($) => $.consentStatementNotice.link)}
                    </AnchorLink>
                  </>
                )}
              </List.Item>
            ))}
          </List>
        </Alert>
      )}
      <Warnings warnings={warnings} />
      {refusal !== null && (
        <Alert color="red" title={t(($) => $.alerts.broadcastSendErrorTitle)}>
          {refusal}
        </Alert>
      )}
    </ReviewConfirmation>
  )
}

// The review of the stored Broadcast for the start chosen, read afresh just before the confirmation
// opens.
function Review({
  broadcastId,
  schedule,
}: {
  broadcastId: string
  schedule: SiteBroadcastScheduleInput | null
}) {
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    getSiteBroadcastsReviewSuspenseQueryOptions(workspaceId, broadcastId, plannedStartOf(schedule)),
  )
  return (
    <ReviewBlock authors={data.authors} segmentAuthor={data.segmentAuthor} hosts={data.hosts} />
  )
}

// The count is the review's: the figure Schedule answers too. It is the count at Schedule; who
// receives it is settled when it sends. The Sending window question names the Segment and, once the
// Broadcast has pinned a version, that version; the server reads its condition (ADR 0316).
function Recipients({
  broadcast,
  channel,
  segmentId,
  recipients,
  testRecipients,
  leftOutUnverified,
  sampleSize,
  schedule,
}: {
  broadcast: ConfirmedBroadcast
  channel: BroadcastChannel
  segmentId: string
  recipients: number
  testRecipients: number | undefined
  leftOutUnverified: number | undefined
  sampleSize: SplitTestSampleSize | undefined
  schedule: SiteBroadcastScheduleInput | null
}) {
  const { t } = useTranslation()
  const audience = {
    segmentId,
    ...(broadcast.segmentVersion !== null ? { segmentVersion: broadcast.segmentVersion } : {}),
    channel,
    ...(broadcast.integrationId ? { integrationId: broadcast.integrationId } : {}),
  }
  return (
    <>
      <Text>{t(($) => $.broadcasts.scheduleConfirm.recipients, { count: recipients })}</Text>
      {leftOutUnverified !== undefined && leftOutUnverified > 0 && (
        <LeftOutUnverified segmentId={segmentId} count={leftOutUnverified} />
      )}
      {testRecipients !== undefined && (
        <Text>{t(($) => $.broadcasts.splitTest.testRecipients, { count: testRecipients })}</Text>
      )}
      {sampleSize !== undefined && <SampleSize size={sampleSize} />}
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

// Those of the Segment the audience leaves out as unverified (ADR 0428), with the way to them: the
// Segment's Contacts whose email is in that Channel state.
function LeftOutUnverified({ segmentId, count }: { segmentId: string; count: number }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <Text>
      <Trans
        t={t}
        i18nKey={($) => $.broadcasts.scheduleConfirm.leftOutUnverified}
        count={count}
        components={{
          contactsLink: (
            <AnchorLink
              to={segmentRoute.to}
              params={{ workspaceId, segmentId }}
              search={{ tab: 'contacts', channel: 'email', channelState: ['not_verified'] }}
            />
          ),
        }}
      />
    </Text>
  )
}

// A Split test's group per Variant against the size needed to see a lift on the recent click
// rate (ADR 0152): advice, which never holds the button back.
function SampleSize({ size }: { size: SplitTestSampleSize }) {
  const { t } = useTranslation()
  const { formatPercent } = useFormat()
  const { perVariant, needed, lift } = size
  return (
    <>
      <Text>{t(($) => $.broadcasts.scheduleConfirm.sampleSize, { count: perVariant })}</Text>
      {needed !== undefined && (
        <Text>
          {t(($) => $.broadcasts.scheduleConfirm.sampleSizeNeeded, {
            needed,
            lift: formatPercent(lift),
          })}
        </Text>
      )}
      {needed !== undefined && perVariant < needed && (
        <Text>{t(($) => $.broadcasts.scheduleConfirm.sampleSizeSmall)}</Text>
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
  audience: Omit<SiteSendingWindowForecastInput, 'schedule'>
  schedule: SiteBroadcastScheduleInput | null
  recipients: number
}) {
  const { t } = useTranslation()
  const { formatDateTime, formatPercent } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    getSiteSendingWindowForecastsCreateSuspenseQueryOptions(workspaceId, {
      ...audience,
      ...(schedule !== null && { schedule }),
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

// What the review warns of (ADR 0272), none of which blocks the move: each Content check as the
// lint words it, and the Send cap, the Provider limit and a jump in volume worded here from their figures, the time in
// the Workspace's time zone, as the server's message is worded for an agent. Nothing renders without
// a warning.
function Warnings({ warnings }: { warnings: readonly ReviewWarning[] }) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const content = warnings.flatMap((w) => (w.finding === undefined ? [] : [w.finding]))
  const others = warnings.flatMap((w): { code: string; text: string }[] => {
    if (w.code === 'send_cap') {
      const { perDay = 0, recipients = 0, finishesAt } = w.figures
      return [
        {
          code: w.code,
          text: t(($) => $.broadcasts.scheduleConfirm.sendCap, {
            perDay,
            recipients,
            finishesAt:
              finishesAt === undefined ? '' : formatInZone(finishesAt, locale, workspace?.timezone),
          }),
        },
      ]
    }
    if (w.code === 'provider_limit') {
      const { perDay = 0, recipients = 0, finishesAt, connection } = w.figures
      return [
        {
          code: w.code,
          text: t(($) => $.broadcasts.scheduleConfirm.providerLimit, {
            connection: connection?.name ?? '',
            perDay,
            recipients,
            finishesAt:
              finishesAt === undefined ? '' : formatInZone(finishesAt, locale, workspace?.timezone),
          }),
        },
      ]
    }
    if (w.code === 'split_test_variants') {
      return [
        {
          code: w.code,
          text: t(($) => $.broadcasts.scheduleConfirm.splitTestVariants, {
            variants: 0,
            recipients: 0,
            smallAudience: 0,
            ...w.figures,
          }),
        },
      ]
    }
    if (w.code === 'volume_jump') {
      const { recipients = 0, sendingDomain = '', busiestDay = 0 } = w.figures
      return [
        {
          code: w.code,
          text: t(($) => $.broadcasts.scheduleConfirm.volumeJump, {
            recipients,
            domain: sendingDomain,
            busiestDay,
          }),
        },
      ]
    }
    return [] // a Content check is listed by its lint finding
  })
  return (
    <>
      {others.length > 0 && (
        <Alert
          color="yellow"
          variant="light"
          title={t(($) => $.broadcasts.scheduleConfirm.warnings)}
        >
          <List>
            {others.map((w) => (
              <List.Item key={w.code}>{w.text}</List.Item>
            ))}
          </List>
        </Alert>
      )}
      <LintWarnings warnings={content} />
    </>
  )
}
