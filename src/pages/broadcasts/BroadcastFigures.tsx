import { Card, Group, Progress, SimpleGrid, Table, Text, VisuallyHidden } from '@mantine/core'
import type { TFunction } from 'i18next'
import { isValidElement, useId } from 'react'
import type { ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { OpenFigure } from '../../components/openFigure/OpenFigure.tsx'
import { OpenFigureBar } from '../../components/openFigure/OpenFigureBar.tsx'
import { OutcomeLines } from '../../components/OutcomeCounts.tsx'
import { RevenuePerRecipientFigure } from '../../components/RevenuePerRecipientFigure.tsx'
import { UnsubscribesLink } from '../../components/UnsubscribesLink.tsx'
import type {
  BroadcastChannel,
  BroadcastStatus,
  EntityId,
  OpenCount,
  OpenRate,
  SiteBroadcastFigures,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { shareOf } from './shareOf.ts'

// What a share is over, named in its row.
type Base = 'recipients' | 'sent' | 'delivered' | 'tracked' | 'opened'

// A stage of the table a row is in: the Revenue group is every Channel's alone.
type Stage = 'sending' | 'delivery' | 'engagement'

interface Row {
  label: string
  // An amount is a string formatted in its currency, or the element of a figure drawn by its own
  // component (Revenue per recipient); undefined is a figure with no count of its own
  // (click-to-open), shown as a hyphen.
  count: number | string | OpenCount | ReactElement | undefined
  // A rate of the contract, or a share of the count over its base the page works out (null where
  // the base is zero).
  rate?: number | OpenRate | null
  base?: Base
  // A share that counts against the Broadcast, drawn red while it is above zero.
  adverse?: boolean
  details?: ReactNode
}

interface RowGroup {
  title: string
  rows: Row[]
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
  { status, stats, send }: { status: BroadcastStatus; stats: SiteBroadcastFigures; send: Send },
) {
  const recipients = stats.recipientsTotal
  const sending: Row[] = [
    { label: t(($) => $.broadcasts.stats.recipients), count: recipients },
    {
      label: t(($) => $.broadcasts.stats.sent),
      count: stats.sentCount,
      rate: shareOf(stats.sentCount, recipients),
      base: 'recipients',
    },
    {
      label: t(($) => $.broadcasts.stats.pending),
      count: stats.pendingCount,
      rate: shareOf(stats.pendingCount, recipients),
      base: 'recipients',
      details: <OutcomeLines waitingByCause={stats.waitingByCause} />,
    },
    {
      label: t(($) => $.broadcasts.stats.skipped),
      count: stats.skippedCount,
      rate: shareOf(stats.skippedCount, recipients),
      base: 'recipients',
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
  // The cancelled figure is a cancelled Broadcast's own: on any other it is zero, and has no row.
  if (status === 'cancelled') {
    sending.push({
      label: t(($) => $.broadcasts.stats.cancelled),
      count: stats.cancelledCount,
      rate: shareOf(stats.cancelledCount, recipients),
      base: 'recipients',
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
    status,
    stats,
    channel,
    send,
  }: {
    status: BroadcastStatus
    stats: SiteBroadcastFigures
    channel: ChannelFigures
    send: Send
  },
  locale: string,
): RowGroup[] {
  const shared = sharedRows(t, { status, stats, send })
  const stage = (key: Stage) => [...shared[key], ...channel.rows[key]]
  const groups: RowGroup[] = [
    { title: t(($) => $.broadcastReport.groups.sending), rows: stage('sending') },
    { title: t(($) => $.broadcastReport.groups.delivery), rows: stage('delivery') },
    { title: t(($) => $.broadcastReport.groups.engagement), rows: stage('engagement') },
  ]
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

function CountCell({ count }: { count: Row['count'] }) {
  const { formatNumber } = useFormat()
  if (count === undefined) {
    return '–'
  }
  if (isValidElement(count)) {
    return count
  }
  if (typeof count === 'object') {
    return <OpenFigure figure={count} compact />
  }
  return typeof count === 'number' ? formatNumber(count) : count
}

function RateCell({ rate }: { rate: number | OpenRate | null }) {
  const { formatRate } = useFormat()
  return typeof rate === 'object' && rate !== null ? (
    <OpenFigure figure={rate} percent compact />
  ) : (
    formatRate(rate)
  )
}

// The bar beside a share: none for a share over nothing. It repeats the share beside it, so it is
// hidden from assistive technology.
function RateBar({ rate, adverse }: { rate: number | OpenRate | null; adverse: boolean }) {
  if (rate === null) {
    return null
  }
  if (typeof rate === 'object') {
    return <OpenFigureBar figure={rate} />
  }
  return (
    <Progress
      value={rate * 100}
      size="sm"
      color={adverse && rate > 0 ? 'red' : 'blue'}
      aria-hidden
    />
  )
}

// Every figure of a Broadcast in one table, grouped by stage (sending, delivery, engagement,
// revenue): a row's count, its share and what the share is over, so a count and its rate are never
// apart. Each stage holds the rows every Channel has, then its Channel's own (`channel`); a stage
// with no row has no group (Telegram has no delivery figure). The unsubscribe count links to the
// Broadcast's unsubscribe Events of its Channel (`send`).
export function BroadcastFigureTable({
  status,
  stats,
  channel,
  send,
}: {
  status: BroadcastStatus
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
  return (
    <Table.ScrollContainer minWidth={560}>
      <Table verticalSpacing={6} withTableBorder>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t(($) => $.broadcastReport.columns.figure)}</Table.Th>
            <Table.Th ta="right">{t(($) => $.broadcastReport.columns.count)}</Table.Th>
            <Table.Th ta="right">{t(($) => $.broadcastReport.columns.share)}</Table.Th>
            <Table.Th w="20%">
              <VisuallyHidden>{t(($) => $.broadcastReport.columns.bar)}</VisuallyHidden>
            </Table.Th>
            <Table.Th>{t(($) => $.broadcastReport.columns.base)}</Table.Th>
          </Table.Tr>
        </Table.Thead>
        {rowGroups(t, { status, stats, channel, send }, locale).map((group) => (
          <Table.Tbody key={group.title}>
            <Table.Tr bg="var(--mantine-color-default-hover)">
              <Table.Th colSpan={5} scope="colgroup">
                <Text size="xs" fw={700} tt="uppercase">
                  {group.title}
                </Text>
              </Table.Th>
            </Table.Tr>
            {group.rows.map((row) => (
              <Table.Tr key={row.label}>
                <Table.Td>
                  <Text size="sm">{row.label}</Text>
                  {row.details}
                </Table.Td>
                <Table.Td ta="right" fw={600}>
                  <CountCell count={row.count} />
                </Table.Td>
                <Table.Td ta="right">
                  {row.rate === undefined ? null : <RateCell rate={row.rate} />}
                </Table.Td>
                <Table.Td>
                  {row.rate === undefined ? null : (
                    <RateBar rate={row.rate} adverse={row.adverse === true} />
                  )}
                </Table.Td>
                <Table.Td>
                  <Text size="xs" c="dimmed">
                    {row.base === undefined ? null : bases[row.base]}
                  </Text>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        ))}
      </Table>
    </Table.ScrollContainer>
  )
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

// A key figure as a card: the rate large, its count and base under it. The card is an article named
// by its label, so the rates and bases that read alike on two cards are told apart.
function HeadlineCard({ headline }: { headline: Headline & { rate: number | OpenRate } }) {
  const labelId = useId()
  return (
    <Card component="article" withBorder padding="md" aria-labelledby={labelId}>
      <Text id={labelId} size="sm" c="dimmed">
        {headline.label}
      </Text>
      <Text component="div" fz="h1" fw={700} lh={1.2}>
        <HeadlineFigure figure={headline.rate} percent />
      </Text>
      <Group gap={4}>
        <Text component="div" size="sm" fw={600}>
          <HeadlineFigure figure={headline.count} percent={false} />
        </Text>
        <Text size="sm" c="dimmed">
          {headline.base}
        </Text>
      </Group>
    </Card>
  )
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
        <HeadlineCard key={headline.label} headline={headline} />
      ))}
    </SimpleGrid>
  )
}
