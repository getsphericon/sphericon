import { Card, Group, Progress, SimpleGrid, Table, Text, VisuallyHidden } from '@mantine/core'
import type { TFunction } from 'i18next'
import { isValidElement, useId } from 'react'
import type { ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { MachineOpensLine } from '../../components/openFigure/MachineOpensLine.tsx'
import { OpenFigure } from '../../components/openFigure/OpenFigure.tsx'
import { OpenFigureBar } from '../../components/openFigure/OpenFigureBar.tsx'
import { OutcomeLines } from '../../components/OutcomeCounts.tsx'
import { RevenuePerRecipientFigure } from '../../components/RevenuePerRecipientFigure.tsx'
import type {
  BroadcastStatus,
  OpenCount,
  OpenRate,
  SiteBroadcastDetailStats,
} from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'

// The figures every Channel reports (ADR 0210).
type SharedFigure =
  | 'recipientsTotal'
  | 'sentCount'
  | 'skippedCount'
  | 'skippedByReason'
  | 'waitingByCause'
  | 'failedCount'
  | 'pendingCount'
  | 'cancelledCount'
  | 'clickedCount'
  | 'untrackedCount'
  | 'unsubscribedCount'
  | 'clickRate'
  | 'unsubscribeRate'
  | 'failureRate'
  | 'revenue'
  | 'revenuePerRecipient'

// A Broadcast's figures as its report reads them, whatever its Channel: those every Channel reports,
// and those only some do, which a Channel's figures leave out (undefined) or report as none (null).
// A figure left out or none has no row and no card.
export type BroadcastFigures = Pick<SiteBroadcastDetailStats, SharedFigure> &
  Partial<SiteBroadcastDetailStats>

// What a share is over, named in its row.
type Base = 'recipients' | 'sent' | 'delivered' | 'tracked' | 'opened'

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

// The share of a count over its base: none over a base of zero, never a rate over nothing.
function shareOf(count: number, base: number): number | null {
  return base === 0 ? null : count / base
}

// A count the Channel reports becomes a row; one it does not (null) has no row, not a zero.
function reported(label: string, count: number | null, rest: Omit<Row, 'label' | 'count'>) {
  return count === null ? [] : [{ label, count, ...rest }]
}

function sendingRows(t: TFunction, status: BroadcastStatus, stats: BroadcastFigures): Row[] {
  const recipients = stats.recipientsTotal
  return [
    { label: t(($) => $.broadcasts.stats.recipients), count: recipients },
    {
      label: t(($) => $.broadcasts.stats.sent),
      count: stats.sentCount,
      rate: stats.deliveryRate ?? null,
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
    // The cancelled figure is a cancelled Broadcast's own: on any other it is zero, and has no row.
    ...reported(
      t(($) => $.broadcasts.stats.cancelled),
      status === 'cancelled' ? stats.cancelledCount : null,
      { rate: shareOf(stats.cancelledCount, recipients), base: 'recipients' },
    ),
    ...reported(
      t(($) => $.broadcasts.stats.singleZone),
      stats.singleZoneCount ?? null,
      {
        rate: shareOf(stats.singleZoneCount ?? 0, stats.sentCount),
        base: 'sent',
      },
    ),
  ]
}

function deliveryRows(t: TFunction, stats: BroadcastFigures): Row[] {
  const sent = stats.sentCount
  const overSent = (count: number | null | undefined, adverse = false) => ({
    rate: shareOf(count ?? 0, sent),
    base: 'sent' as const,
    adverse,
  })
  return [
    ...reported(
      t(($) => $.broadcasts.stats.delivered),
      stats.deliveredCount ?? null,
      overSent(stats.deliveredCount),
    ),
    ...reported(
      t(($) => $.broadcasts.stats.captured),
      stats.capturedCount ?? null,
      overSent(stats.capturedCount),
    ),
    ...reported(
      t(($) => $.broadcasts.stats.undelivered),
      stats.undeliveredCount ?? null,
      overSent(stats.undeliveredCount, true),
    ),
    ...reported(
      t(($) => $.broadcasts.stats.bounced),
      stats.bouncedCount ?? null,
      overSent(stats.bouncedCount, true),
    ),
    // Complaints are over the messages delivered, as a mailbox provider counts its spam rate.
    ...reported(
      t(($) => $.broadcastReport.spamComplaints),
      stats.complainedCount ?? null,
      {
        rate: shareOf(stats.complainedCount ?? 0, stats.deliveredCount ?? 0),
        base: 'delivered',
        adverse: true,
      },
    ),
  ]
}

function engagementRows(t: TFunction, stats: BroadcastFigures): Row[] {
  const rows: Row[] = []
  const opened = stats.openedCount ?? null
  if (opened !== null && stats.eventsRetentionDays !== undefined) {
    rows.push({
      label: t(($) => $.broadcasts.stats.opened),
      count: opened,
      rate: stats.openRate ?? null,
      base: 'tracked',
      details: (
        <MachineOpensLine
          figure={stats.machineOpenedCount ?? null}
          eventsRetentionDays={stats.eventsRetentionDays}
        />
      ),
    })
  }
  rows.push({
    label: t(($) => $.broadcasts.stats.clicked),
    count: stats.clickedCount,
    rate: stats.clickRate,
    base: 'tracked',
  })
  const clickToOpen = stats.clickToOpenRate ?? null
  if (clickToOpen !== null) {
    rows.push({
      label: t(($) => $.broadcasts.stats.clickToOpenRate),
      count: undefined,
      rate: clickToOpen,
      base: 'opened',
    })
  }
  rows.push(
    {
      label: t(($) => $.broadcasts.stats.untracked),
      count: stats.untrackedCount,
      rate: shareOf(stats.untrackedCount, stats.sentCount),
      base: 'sent',
    },
    {
      label: t(($) => $.broadcasts.stats.unsubscribed),
      count: stats.unsubscribedCount,
      rate: stats.unsubscribeRate,
      base: 'sent',
      adverse: true,
    },
  )
  return rows
}

function rowGroups(
  t: TFunction,
  { status, stats }: { status: BroadcastStatus; stats: BroadcastFigures },
  locale: string,
): RowGroup[] {
  const groups: RowGroup[] = [
    { title: t(($) => $.broadcastReport.groups.sending), rows: sendingRows(t, status, stats) },
    { title: t(($) => $.broadcastReport.groups.delivery), rows: deliveryRows(t, stats) },
    { title: t(($) => $.broadcastReport.groups.engagement), rows: engagementRows(t, stats) },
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
// apart. A figure the Channel does not report has no row (Telegram has no delivered, opened,
// bounced or complained count; only SMS has an undelivered one).
export function BroadcastFigureTable({
  status,
  stats,
}: {
  status: BroadcastStatus
  stats: BroadcastFigures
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
        {rowGroups(t, { status, stats }, locale).map((group) => (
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

interface Headline {
  label: string
  rate: number | OpenRate | null
  count: number | OpenCount | null
  base: string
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
function HeadlineCard({
  headline,
}: {
  headline: Headline & { rate: number | OpenRate; count: number | OpenCount }
}) {
  const labelId = useId()
  return (
    <Card component="article" withBorder padding="md" aria-labelledby={labelId}>
      <Text id={labelId} size="sm" c="dimmed">
        {headline.label}
      </Text>
      <Text component="div" fz={32} fw={700} lh={1.2}>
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

// The key figures above the table, a block each: the rate large, its count and base under it. A
// rate the Channel does not report has no block (no delivery rate off email, no open rate off
// email).
export function BroadcastHeadline({ stats }: { stats: BroadcastFigures }) {
  const { t } = useTranslation()
  const tracked = stats.sentCount - stats.untrackedCount
  const headlines: Headline[] = [
    {
      label: t(($) => $.broadcasts.stats.sent),
      rate: stats.deliveryRate ?? null,
      count: stats.sentCount,
      base: t(($) => $.broadcastReport.headlineBase.recipients, {
        count: stats.recipientsTotal,
      }),
    },
    {
      label: t(($) => $.broadcasts.stats.openRate),
      rate: stats.openRate ?? null,
      count: stats.openedCount ?? null,
      base: t(($) => $.broadcastReport.headlineBase.tracked, { count: tracked }),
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
  ]
  const shown = headlines.flatMap((headline) =>
    headline.rate === null || headline.count === null
      ? []
      : [{ ...headline, rate: headline.rate, count: headline.count }],
  )
  return (
    <SimpleGrid cols={{ base: 2, md: shown.length }}>
      {shown.map((headline) => (
        <HeadlineCard key={headline.label} headline={headline} />
      ))}
    </SimpleGrid>
  )
}
