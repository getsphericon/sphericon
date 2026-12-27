import { Group, SimpleGrid, Text } from '@mantine/core'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { FigureTable } from '../../components/figures/FigureTable.tsx'
import type { FigureGroup, FigureRow } from '../../components/figures/FigureTable.tsx'
import { HeadlineCard } from '../../components/figures/HeadlineCard.tsx'
import { OpenFigure } from '../../components/openFigure/OpenFigure.tsx'
import { OutcomeLines } from '../../components/OutcomeCounts.tsx'
import { StillCounting } from '../../components/results/StillCounting.tsx'
import { RevenuePerRecipientFigure } from '../../components/RevenuePerRecipientFigure.tsx'
import { UnsubscribesLink } from '../../components/UnsubscribesLink.tsx'
import type {
  BroadcastChannel,
  BroadcastSendState,
  EntityId,
  OpenCount,
  OpenRate,
  SiteBroadcastFigures,
} from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { shareOf } from '../../utils/shareOf.ts'

// What a share is over, named in its row.
type Base = 'recipients' | 'sent' | 'delivered' | 'tracked' | 'opened'

// A stage of the table a row is in: the Revenue group is every Channel's alone.
type Stage = 'sending' | 'delivery' | 'engagement'

// A row of the shared figure table, its base named by a key the table words.
interface Row extends Omit<FigureRow, 'base'> {
  base?: Base
}

// A key figure as a card: the rate large, its count and base under it; a card whose rate is over
// nothing (null) is left out.
interface Headline {
  label: string
  rate: number | OpenRate | null
  count: number | OpenCount
  base: string
}

// What a Channel's report adds to the figures every Channel has (ADR 0210): its own key figures,
// after those every Channel has, and its own rows of each stage, after the shared rows of that
// stage. A Channel's page reads them from its own figures model and names them all, none or some,
// so a Channel added later states what it adds instead of losing it.
export interface ChannelFigures {
  headlines: Headline[]
  rows: Record<Stage, Row[]>
}

// The Broadcast a report is of and its Channel, whose unsubscribe Events its count links to.
interface Send {
  broadcastId: EntityId
  channel: BroadcastChannel
}

// The unsubscribe count, a link to the people who unsubscribed while there are any.
function UnsubscribedCount({ send, count }: { send: Send; count: number }) {
  const { formatNumber } = useFormat()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <UnsubscribesLink
      workspaceId={workspaceId}
      channel={send.channel}
      send={{ broadcastId: send.broadcastId }}
    >
      {formatNumber(count)}
    </UnsubscribesLink>
  )
}

// The rows every Channel has, by stage, in the same place on every report.
function sharedRows(
  t: TFunction,
  {
    sendState,
    stats,
    send,
  }: { sendState: BroadcastSendState; stats: SiteBroadcastFigures; send: Send },
) {
  const recipients = stats.recipientsTotal
  const ofRecipients = (count: number) => ({
    count,
    rate: shareOf(count, recipients),
    base: 'recipients' as const,
  })
  const sending: Row[] = [
    { label: t(($) => $.broadcasts.stats.recipients), count: recipients },
    {
      label: t(($) => $.broadcasts.stats.sent),
      ...ofRecipients(stats.sentCount),
    },
    {
      label: t(($) => $.broadcasts.stats.pending),
      ...ofRecipients(stats.pendingCount),
      details: <OutcomeLines waitingByCause={stats.waitingByCause} />,
    },
    {
      label: t(($) => $.broadcasts.stats.skipped),
      ...ofRecipients(stats.skippedCount),
      details: <OutcomeLines skippedByReason={stats.skippedByReason} />,
    },
    {
      label: t(($) => $.broadcasts.stats.failed),
      count: stats.failedCount,
      rate: stats.failureRate,
      base: 'recipients',
      adverse: true,
    },
  ]
  // An Unconfirmed message was handed to the provider and never answered: it may or may not have
  // gone out, so it is its own figure beside Sent and Failed, and has a row once there is one.
  if (stats.unconfirmedCount > 0) {
    sending.push({
      label: t(($) => $.broadcasts.stats.unconfirmed),
      ...ofRecipients(stats.unconfirmedCount),
    })
  }
  // The cancelled figure is a cancelled Broadcast's own: on any other it is zero, and has no row.
  if (sendState === 'cancelled') {
    sending.push({
      label: t(($) => $.broadcasts.stats.cancelled),
      ...ofRecipients(stats.cancelledCount),
    })
  }
  const engagement: Row[] = [
    {
      label: t(($) => $.broadcasts.stats.clicked),
      count: stats.clickedCount,
      rate: stats.clickRate,
      base: 'tracked',
    },
    {
      label: t(($) => $.broadcasts.stats.untracked),
      count: stats.untrackedCount,
      rate: shareOf(stats.untrackedCount, stats.sentCount),
      base: 'sent',
    },
    {
      label: t(($) => $.broadcasts.stats.unsubscribed),
      count:
        stats.unsubscribedCount > 0 ? (
          <UnsubscribedCount send={send} count={stats.unsubscribedCount} />
        ) : (
          stats.unsubscribedCount
        ),
      rate: stats.unsubscribeRate,
      base: 'sent',
      adverse: true,
    },
  ]
  return { sending, delivery: [], engagement } satisfies Record<Stage, Row[]>
}

function rowGroups(
  t: TFunction,
  {
    sendState,
    stats,
    channel,
    send,
  }: {
    sendState: BroadcastSendState
    stats: SiteBroadcastFigures
    channel: ChannelFigures
    send: Send
  },
  locale: string,
): { title: string; rows: Row[] }[] {
  const shared = sharedRows(t, { sendState, stats, send })
  const stage = (key: Stage) => [...shared[key], ...channel.rows[key]]
  const groups: { title: string; rows: Row[] }[] = [
    { title: t(($) => $.broadcastReport.groups.sending), rows: stage('sending') },
    { title: t(($) => $.broadcastReport.groups.delivery), rows: stage('delivery') },
    { title: t(($) => $.broadcastReport.groups.engagement), rows: stage('engagement') },
  ]
  // Every Result of the list, over the Events credited to a click of this Broadcast (ADR 0404);
  // no group while the list is empty.
  groups.push({
    title: t(($) => $.workspaceResults.afterClick),
    rows: stats.results.map((result) => ({
      label: result.name,
      count: result.count,
      rate: result.rate,
      base: 'tracked',
      details: <StillCounting counting={result.counting} />,
    })),
  })
  // Orders, Revenue and Revenue per recipient are left out while the Reporting currency is unset:
  // no figure, not a zero.
  const revenue = formatMessageRevenue(stats.revenue, locale)
  if (revenue !== null) {
    groups.push({
      title: t(($) => $.broadcastReport.groups.revenue),
      rows: [
        { label: t(($) => $.messageRevenue.orders), count: stats.revenue.orders },
        { label: t(($) => $.messageRevenue.revenue), count: revenue },
        {
          label: t(($) => $.messageRevenue.perRecipient),
          count: <RevenuePerRecipientFigure figure={stats.revenuePerRecipient} />,
        },
      ],
    })
  }
  return groups.filter((group) => group.rows.length > 0)
}

// Every figure of a Broadcast in one table, grouped by stage (sending, delivery, engagement,
// revenue): a row's count, its share and what the share is over, so a count and its rate are never
// apart. Each stage holds the rows every Channel has, then its Channel's own (`channel`); a stage
// with no row has no group (Telegram has no delivery figure). The unsubscribe count links to the
// Broadcast's unsubscribe Events of its Channel (`send`).
export function BroadcastFigureTable({
  sendState,
  stats,
  channel,
  send,
}: {
  sendState: BroadcastSendState
  stats: SiteBroadcastFigures
  channel: ChannelFigures
  send: Send
}) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const bases: Record<Base, string> = {
    recipients: t(($) => $.broadcastReport.base.recipients),
    sent: t(($) => $.broadcastReport.base.sent),
    delivered: t(($) => $.broadcastReport.base.delivered),
    tracked: t(($) => $.broadcastReport.base.tracked),
    opened: t(($) => $.broadcastReport.base.opened),
  }
  const groups: FigureGroup[] = rowGroups(t, { sendState, stats, channel, send }, locale).map(
    (group) => ({
      ...group,
      rows: group.rows.map(({ base, ...row }) =>
        base === undefined ? row : { ...row, base: bases[base] },
      ),
    }),
  )
  return <FigureTable groups={groups} />
}

function HeadlineFigure({
  figure,
  percent,
}: {
  figure: number | OpenCount | OpenRate
  percent: boolean
}) {
  const { formatNumber, formatPercent } = useFormat()
  if (typeof figure === 'object') {
    return <OpenFigure figure={figure} percent={percent} compact />
  }
  return percent ? formatPercent(figure) : formatNumber(figure)
}

// The key figures above the table, a block each: the rate large, its count and base under it. Those
// every Channel has come first (the sent share of the recipients, the click and unsubscribe rates),
// then its Channel's own (`channel`); a rate over nothing has no block.
export function BroadcastHeadline({
  stats,
  channel,
}: {
  stats: SiteBroadcastFigures
  channel: ChannelFigures
}) {
  const { t } = useTranslation()
  const tracked = stats.sentCount - stats.untrackedCount
  const headlines: Headline[] = [
    {
      label: t(($) => $.broadcasts.stats.sent),
      rate: shareOf(stats.sentCount, stats.recipientsTotal),
      count: stats.sentCount,
      base: t(($) => $.broadcastReport.headlineBase.recipients, {
        count: stats.recipientsTotal,
      }),
    },
    {
      label: t(($) => $.broadcasts.stats.clickRate),
      rate: stats.clickRate,
      count: stats.clickedCount,
      base: t(($) => $.broadcastReport.headlineBase.tracked, { count: tracked }),
    },
    {
      label: t(($) => $.broadcasts.stats.unsubscribeRate),
      rate: stats.unsubscribeRate,
      count: stats.unsubscribedCount,
      base: t(($) => $.broadcastReport.headlineBase.sent, { count: stats.sentCount }),
    },
    ...channel.headlines,
  ]
  const shown = headlines.flatMap((headline) =>
    headline.rate === null ? [] : [{ ...headline, rate: headline.rate }],
  )
  return (
    <SimpleGrid cols={{ base: 2, md: shown.length }}>
      {shown.map((headline) => (
        <HeadlineCard
          key={headline.label}
          label={headline.label}
          value={<HeadlineFigure figure={headline.rate} percent />}
        >
          <Group gap={4}>
            <Text component="div" size="sm" variant="strong">
              <HeadlineFigure figure={headline.count} percent={false} />
            </Text>
            <Text size="sm" c="dimmed">
              {headline.base}
            </Text>
          </Group>
        </HeadlineCard>
      ))}
    </SimpleGrid>
  )
}
