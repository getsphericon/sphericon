// PROTOTYPE, variant D: no cards and no grid of figures. The overview reads as a short briefing in
// one narrow column: a handful of sentences with the figures in bold, each with a link to the
// report behind it, then a timeline of what is coming and what went out.
import { Container, Divider, Group, Stack, Text, Timeline, Title } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteAnalyticsOverviewOptions,
  siteAnalyticsRevenueOptions,
  siteBroadcastsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAnalyticsRange } from '../../../generated/site/types.gen.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { Route as emailMetricsRoute } from '../../../routes/workspaces/$workspaceId/analytics/email-metrics.tsx'
import { Route as automationsRoute } from '../../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as broadcastsRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { Route as contactsRoute } from '../../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { AttentionSummary } from '../AttentionSummary.tsx'
import {
  CHANNELS,
  ChannelIcon,
  Checklist,
  PeriodControl,
  channelFigures,
  clickRate,
  sumRows,
} from './shared.tsx'

interface Props {
  workspaceId: string
  range: SiteAnalyticsRange
}

const B = ({ children }: { children: ReactNode }) => (
  <Text span fw={700} inherit>
    {children}
  </Text>
)

function Line({ children, link }: { children: ReactNode; link?: ReactNode }) {
  return (
    <Text size="lg" lh={1.6}>
      {children}{' '}
      {link ? (
        <Text span size="sm">
          {link}
        </Text>
      ) : null}
    </Text>
  )
}

function Briefing({ workspaceId, range }: Props) {
  const { t } = useTranslation()
  const { formatNumber, formatChange, formatRate, formatMoney, formatDateTime, formatRelative } =
    useFormat()
  const [overview, revenue, upcoming, sent] = useSuspenseQueries({
    queries: [
      siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range } }),
      siteAnalyticsRevenueOptions({ path: { workspaceId }, query: { range } }),
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sending', 'scheduled'], order: 'scheduledSoonest', pageSize: 3 },
      }),
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sent'], order: 'sentLatest', pageSize: 4 },
      }),
    ],
  })
  const o = overview.data
  const { rows } = channelFigures(o)
  const now = sumRows(rows, 'current')
  const before = sumRows(rows, 'previous')
  const period = t(($) => $.analytics.range[range]).toLowerCase()
  const rev = revenue.data
  const report = (
    <AnchorLink to={emailMetricsRoute.to} params={{ workspaceId }} search={{ range }}>
      Reports
    </AnchorLink>
  )

  return (
    <Stack gap="xl">
      <Stack gap="sm">
        <Line link={report}>
          In the {period} you sent <B>{formatNumber(now.sent)}</B> messages:{' '}
          {rows.map((r, i) => (
            <span key={r.channel}>
              {i > 0 ? (i === rows.length - 1 ? ' and ' : ', ') : ''}
              <B>{formatNumber(r.current.sent)}</B> {CHANNELS[r.channel].label}
            </span>
          ))}
          . That is <B>{formatChange(now.sent, before.sent)}</B> on the period before.
        </Line>
        <Line>
          Clicked:{' '}
          {rows.map((r, i) => (
            <span key={r.channel}>
              {i > 0 ? ', ' : ''}
              <B>{formatRate(clickRate(r.current))}</B> of tracked {CHANNELS[r.channel].label}
            </span>
          ))}
          . <B>{formatNumber(now.unsubscribed)}</B> people unsubscribed.
        </Line>
        <Line
          link={
            <AnchorLink to={contactsRoute.to} params={{ workspaceId }}>
              Contacts
            </AnchorLink>
          }
        >
          <B>{formatNumber(o.current.newContacts)}</B> new contacts joined; there are{' '}
          <B>{formatNumber(o.contacts.total)}</B> in all.
        </Line>
        <Line
          link={
            <AnchorLink to={automationsRoute.to} params={{ workspaceId }}>
              Automations
            </AnchorLink>
          }
        >
          <B>{o.automations.active}</B> automations are live with <B>{o.automations.runsActive}</B>{' '}
          people in progress.
        </Line>
        {rev.firstOrderAt && rev.reportingCurrency ? (
          <Line>
            Orders brought <B>{formatMoney(rev.current.total, rev.reportingCurrency)}</B>
            {rev.current.total > 0 ? (
              <>
                , <B>{formatRate(rev.current.credited / rev.current.total)}</B> of it credited to
                messages
              </>
            ) : null}
            .
          </Line>
        ) : null}
      </Stack>

      <Divider />

      <Stack gap="sm">
        <Group justify="space-between">
          <Title order={4}>Coming up and just sent</Title>
          <ButtonLink to={broadcastsRoute.to} params={{ workspaceId }} variant="default" size="xs">
            New broadcast
          </ButtonLink>
        </Group>
        <Timeline active={upcoming.data.items.length - 1} bulletSize={24} lineWidth={2}>
          {[...upcoming.data.items].reverse().map((b) => (
            <Timeline.Item
              key={b.id}
              bullet={<ChannelIcon channel={b.channel} size="sm" />}
              title={
                <AnchorLink
                  to={broadcastRoutes[b.channel].report}
                  params={{ workspaceId, broadcastId: b.id }}
                  fw={500}
                >
                  {b.name}
                </AnchorLink>
              }
            >
              <Text size="xs" c="dimmed">
                {b.status === 'sending'
                  ? `Sending now: ${b.stats.sentCount} of ${b.stats.recipientsTotal}`
                  : b.scheduledAt
                    ? `Scheduled ${formatRelative(b.scheduledAt)}, ${formatDateTime(b.scheduledAt)}`
                    : ''}
              </Text>
            </Timeline.Item>
          ))}
          {sent.data.items.map((b) => (
            <Timeline.Item
              key={b.id}
              bullet={<ChannelIcon channel={b.channel} size="sm" />}
              title={
                <AnchorLink
                  to={broadcastRoutes[b.channel].report}
                  params={{ workspaceId, broadcastId: b.id }}
                  fw={500}
                >
                  {b.name}
                </AnchorLink>
              }
            >
              <Text size="xs" c="dimmed">
                Sent {b.sentAt ? formatRelative(b.sentAt) : ''} to {formatNumber(b.stats.sentCount)}
                , {formatRate(b.stats.clickRate)} clicked
              </Text>
            </Timeline.Item>
          ))}
        </Timeline>
      </Stack>
    </Stack>
  )
}

export function VariantBriefing({ workspaceId, range }: Props) {
  return (
    <Container size="sm" px={0} w="100%">
      <Stack gap="lg">
        <Group justify="space-between" align="center">
          <Title order={1}>Overview</Title>
          <PeriodControl range={range} />
        </Group>
        <AttentionSummary workspaceId={workspaceId} />
        <Checklist workspaceId={workspaceId} />
        <QueryBoundary
          key={range}
          fallback={<BlockSkeleton />}
          errorTitle="The overview did not load"
        >
          <Briefing workspaceId={workspaceId} range={range} />
        </QueryBoundary>
      </Stack>
    </Container>
  )
}
