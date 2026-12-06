// PROTOTYPE, throwaway: pieces the overview variants share. Not production code.
import { CompositeChart } from '@mantine/charts'
import {
  Alert,
  Group,
  SegmentedControl,
  Stack,
  Table,
  Text,
  ThemeIcon,
  Tooltip,
} from '@mantine/core'
import { IconAlertCircle, IconBrandTelegram, IconMail, IconMessage } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteSetupChecklistGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteAnalyticsOverview,
  SiteAnalyticsRange,
} from '../../../generated/site/types.gen.ts'
import { zSiteAnalyticsRange } from '../../../generated/site/zod.gen.ts'
import { useAttentionRows } from '../../../hooks/useAttentionRows.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as attentionRoute } from '../../../routes/workspaces/$workspaceId/attention.tsx'
import { Route as overviewRoute } from '../../../routes/workspaces/$workspaceId/index.tsx'
import { SetupChecklist } from '../SetupChecklist.tsx'

export type Channel = 'email' | 'sms' | 'telegram'

export const CHANNELS = {
  email: { label: 'Email', color: 'blue.6', Icon: IconMail },
  sms: { label: 'SMS', color: 'grape.6', Icon: IconMessage },
  telegram: { label: 'Telegram', color: 'cyan.6', Icon: IconBrandTelegram },
} as const satisfies Record<Channel, unknown>

export function ChannelIcon({
  channel,
  size = 'sm',
}: {
  channel: Channel
  size?: 'xs' | 'sm' | 'md'
}) {
  const { color, Icon } = CHANNELS[channel]
  return (
    <ThemeIcon color={color} variant="light" size={size} radius="sm">
      <Icon size={size === 'xs' ? 10 : 14} />
    </ThemeIcon>
  )
}

// QuietChannelIcon is the Channel as a dimmed icon with no background, its name on hover, so a
// column of Channels does not pull the eye from what the row is about.
export function QuietChannelIcon({ channel }: { channel: Channel }) {
  const { label, Icon } = CHANNELS[channel]
  return (
    <Tooltip label={label} withArrow>
      <ThemeIcon variant="transparent" c="dimmed" size="sm" aria-label={label}>
        <Icon size={16} stroke={1.5} />
      </ThemeIcon>
    </Tooltip>
  )
}

export interface ChannelPeriod {
  sent: number
  tracked: number
  clicked: number
  unsubscribed: number
}
export interface ChannelRow {
  channel: Channel
  current: ChannelPeriod
  previous: ChannelPeriod
}
export interface ChannelPoint {
  date: string
  email: number
  sms: number
  telegram: number
  clicked: number
}

// STUB: the per-Channel overview (#2213, ADR 0211) has no contract yet. The email row is the
// real figures of today's contract (every message sent, the tracked Broadcast cohort and its
// clicks); SMS and Telegram are invented, scaled to the period's length.
export function channelFigures(o: SiteAnalyticsOverview): {
  rows: ChannelRow[]
  series: ChannelPoint[]
} {
  const days = Math.max(o.timeseries.length, 1)
  const sentAll = (s: SiteAnalyticsOverview['current']['sending']) =>
    s.broadcast + s.automation + s.transactional
  const email = (p: SiteAnalyticsOverview['current']): ChannelPeriod => ({
    sent: sentAll(p.sending),
    tracked: p.email.sentCount - p.email.untrackedCount,
    clicked: p.email.clickedCount,
    unsubscribed: Math.round(p.email.clickedCount / 9),
  })
  const sms = (scale: number): ChannelPeriod => {
    const sent = Math.round((days * 1.6 + 6) * scale)
    const tracked = Math.round(sent * 0.8)
    return {
      sent,
      tracked,
      clicked: Math.round(tracked * 0.07),
      unsubscribed: Math.round(sent / 40),
    }
  }
  const telegram = (scale: number): ChannelPeriod => {
    const sent = Math.round((days * 0.7 + 3) * scale)
    return {
      sent,
      tracked: sent,
      clicked: Math.round(sent * 0.12),
      unsubscribed: Math.round(sent / 60),
    }
  }
  return {
    rows: [
      { channel: 'email', current: email(o.current), previous: email(o.previous) },
      { channel: 'sms', current: sms(1), previous: sms(0.75) },
      { channel: 'telegram', current: telegram(1), previous: telegram(1.2) },
    ],
    series: o.timeseries.map((p, i) => ({
      date: p.date,
      email: p.sent,
      sms: (i * 7) % 5 === 0 ? 0 : (i * 7) % 4,
      telegram: (i * 3) % 4 === 0 ? 2 : 0,
      clicked: p.clicked + ((i * 5) % 3 === 0 ? 1 : 0),
    })),
  }
}

export const clickRate = (p: ChannelPeriod) => (p.tracked > 0 ? p.clicked / p.tracked : null)

export function sumRows(rows: ChannelRow[], period: 'current' | 'previous') {
  return rows.reduce(
    (acc, r) => ({
      sent: acc.sent + r[period].sent,
      clicked: acc.clicked + r[period].clicked,
      unsubscribed: acc.unsubscribed + r[period].unsubscribed,
    }),
    { sent: 0, clicked: 0, unsubscribed: 0 },
  )
}

// PeriodControl picks the overview's period, keeping the other search params (the variant).
export function PeriodControl({ range }: { range: SiteAnalyticsRange }) {
  const { t } = useTranslation()
  const navigate = useNavigate({ from: overviewRoute.fullPath })
  return (
    <SegmentedControl<SiteAnalyticsRange>
      size="xs"
      value={range}
      // A new period is the same page: the router's default scroll to the top would lose the
      // place, so the navigation keeps it.
      onChange={(next) =>
        void navigate({ search: (prev) => ({ ...prev, range: next }), resetScroll: false })
      }
      data={zSiteAnalyticsRange.options.map((r) => ({
        value: r,
        label: t(($) => $.analytics.range[r]),
      }))}
    />
  )
}

function UnfinishedChecklist({ workspaceId }: { workspaceId: string }) {
  const checklist = useSuspenseQuery(siteSetupChecklistGetOptions({ path: { workspaceId } })).data
  return checklist.completedAt ? null : (
    <SetupChecklist workspaceId={workspaceId} checklist={checklist} />
  )
}

export function Checklist({ workspaceId }: { workspaceId: string }) {
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle="The setup checklist did not load">
      <UnfinishedChecklist workspaceId={workspaceId} />
    </QueryBoundary>
  )
}

// Figure is a count or rate with the previous period and the change under it.
export function Figure({
  now,
  before,
  rate = false,
  size = 'sm',
}: {
  now: number | null
  before: number | null
  rate?: boolean
  size?: 'sm' | 'md' | 'lg' | 'xl'
}) {
  const { formatNumber, formatRate, formatChange, formatPointChange } = useFormat()
  const show = (v: number | null) => (rate ? formatRate(v) : v === null ? '–' : formatNumber(v))
  let change: string | null = null
  if (now !== null && before !== null) {
    change = rate ? `${formatPointChange(now, before)} pt` : formatChange(now, before)
  }
  return (
    <Stack gap={0}>
      <Text size={size} fw={600}>
        {show(now)}
      </Text>
      <Text size="xs" c="dimmed">
        was {show(before)}
        {change ? ` (${change})` : ''}
      </Text>
    </Stack>
  )
}

// ChannelTable is a row per Channel and a totals row of counts with no rate (ADR 0211).
export function ChannelTable({ rows, compact = false }: { rows: ChannelRow[]; compact?: boolean }) {
  const now = sumRows(rows, 'current')
  const before = sumRows(rows, 'previous')
  return (
    <Table verticalSpacing={compact ? 4 : 'sm'} highlightOnHover>
      <Table.Thead>
        <Table.Tr>
          <Table.Th>Channel</Table.Th>
          <Table.Th ta="right">Sent</Table.Th>
          <Table.Th ta="right">Clicked</Table.Th>
          <Table.Th ta="right">Click rate</Table.Th>
          {compact ? null : <Table.Th ta="right">Unsubscribed</Table.Th>}
        </Table.Tr>
      </Table.Thead>
      <Table.Tbody>
        {rows.map((r) => (
          <Table.Tr key={r.channel}>
            <Table.Td>
              <Group gap="xs" wrap="nowrap">
                <QuietChannelIcon channel={r.channel} />
                <Text size="sm">{CHANNELS[r.channel].label}</Text>
              </Group>
            </Table.Td>
            <Table.Td ta="right">
              <Figure now={r.current.sent} before={r.previous.sent} />
            </Table.Td>
            <Table.Td ta="right">
              <Figure now={r.current.clicked} before={r.previous.clicked} />
            </Table.Td>
            <Table.Td ta="right">
              <Figure now={clickRate(r.current)} before={clickRate(r.previous)} rate />
            </Table.Td>
            {compact ? null : (
              <Table.Td ta="right">
                <Figure now={r.current.unsubscribed} before={r.previous.unsubscribed} />
              </Table.Td>
            )}
          </Table.Tr>
        ))}
      </Table.Tbody>
      <Table.Tfoot>
        <Table.Tr>
          <Table.Th>Total</Table.Th>
          <Table.Td ta="right">
            <Figure now={now.sent} before={before.sent} />
          </Table.Td>
          <Table.Td ta="right">
            <Figure now={now.clicked} before={before.clicked} />
          </Table.Td>
          <Table.Td ta="right">
            <Text size="sm" c="dimmed">
              –
            </Text>
          </Table.Td>
          {compact ? null : (
            <Table.Td ta="right">
              <Figure now={now.unsubscribed} before={before.unsubscribed} />
            </Table.Td>
          )}
        </Table.Tr>
      </Table.Tfoot>
    </Table>
  )
}

export function ChannelSeries({ series, h = 180 }: { series: ChannelPoint[]; h?: number }) {
  const { formatDay } = useFormat()
  return (
    <CompositeChart
      h={h}
      data={series}
      dataKey="date"
      barProps={{ stackId: 'sent' }}
      xAxisProps={{ tickFormatter: (d: string) => formatDay(d) }}
      withLegend
      series={[
        ...(['email', 'sms', 'telegram'] as const).map((c) => ({
          name: c,
          label: `${CHANNELS[c].label} sent`,
          color: CHANNELS[c].color,
          type: 'bar' as const,
        })),
        { name: 'clicked', label: 'Clicked', color: 'orange.6', type: 'line' as const },
      ]}
    />
  )
}

// AttentionAlert is the overview's pointer to Needs attention as an alert rather than a bare line:
// still one neutral sentence with the count and no item named (ADR 0209), and nothing while the
// count is zero, while it loads or when its read fails.
function AttentionAlertBody({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const count = useAttentionRows(workspaceId).length
  if (count === 0) {
    return null
  }
  return (
    <Alert variant="light" color="blue" icon={<IconAlertCircle size={18} />} py="sm">
      <Group justify="space-between" wrap="nowrap">
        <Text size="sm">{t(($) => $.overview.attention, { count })}</Text>
        <AnchorLink to={attentionRoute.to} params={{ workspaceId }} size="sm" fw={500}>
          Review
        </AnchorLink>
      </Group>
    </Alert>
  )
}

export function AttentionAlert({ workspaceId }: { workspaceId: string }) {
  return (
    <QueryBoundary
      fallback={null}
      errorTitle="Needs attention did not load"
      renderError={() => null}
    >
      <AttentionAlertBody workspaceId={workspaceId} />
    </QueryBoundary>
  )
}
