// PROTOTYPE, variant C: the page leads with time. Four weeks of sends (two past, this one, the
// next) as a calendar, every Broadcast on its day in its Channel's colour: sent ones filled,
// scheduled ones outlined. Planning is the primary action. The period's figures sit under it, small.
import {
  Badge,
  Card,
  Grid,
  Group,
  Paper,
  SimpleGrid,
  Stack,
  Text,
  Title,
  Tooltip,
} from '@mantine/core'
import { IconPlus } from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'

import { PageHeader } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteAnalyticsOverviewOptions,
  siteBroadcastsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAnalyticsRange, SiteBroadcastSummary } from '../../../generated/site/types.gen.ts'
import { useFormat, useTimeZone } from '../../../hooks/useFormat.ts'
import { Route as automationsRoute } from '../../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as broadcastsRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/index.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { dayOf, daysBefore, nextDay } from '../../../utils/datetime.ts'
import { AttentionSummary } from '../AttentionSummary.tsx'
import { CHANNELS, ChannelTable, Checklist, PeriodControl, channelFigures } from './shared.tsx'

interface Props {
  workspaceId: string
  range: SiteAnalyticsRange
}

const WEEKDAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']

// weekdayIndex is 0 for Monday … 6 for Sunday, of a `YYYY-MM-DD` day.
const weekdayIndex = (day: string) => (new Date(`${day}T00:00:00Z`).getUTCDay() + 6) % 7

function DayItem({ workspaceId, b }: { workspaceId: string; b: SiteBroadcastSummary }) {
  const { formatDateTime, formatRate } = useFormat()
  const sent = b.status === 'sent'
  const when = sent ? b.sentAt : b.scheduledAt
  return (
    <Tooltip
      label={`${b.name} · ${when ? formatDateTime(when) : ''}${sent ? ` · ${formatRate(b.stats.clickRate)} clicked` : ''}`}
      withArrow
    >
      <AnchorLink
        to={broadcastRoutes[b.channel].report}
        params={{ workspaceId, broadcastId: b.id }}
        underline="never"
      >
        <Badge
          color={CHANNELS[b.channel].color}
          variant={sent ? 'light' : 'outline'}
          size="sm"
          radius="sm"
          fullWidth
          tt="none"
          fw={500}
          styles={{ label: { textAlign: 'left' } }}
        >
          {b.name}
        </Badge>
      </AnchorLink>
    </Tooltip>
  )
}

function Schedule({ workspaceId }: { workspaceId: string }) {
  const timeZone = useTimeZone()
  const [sent, upcoming] = useSuspenseQueries({
    queries: [
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sent'], order: 'sentLatest', pageSize: 50 },
      }),
      siteBroadcastsListOptions({
        path: { workspaceId },
        query: { status: ['sending', 'scheduled'], order: 'scheduledSoonest', pageSize: 50 },
      }),
    ],
  })
  const today = dayOf(new Date(), timeZone)
  const start = daysBefore(today, weekdayIndex(today) + 14)
  const days: string[] = []
  for (let d = start, i = 0; i < 28; i++, d = nextDay(d)) {
    days.push(d)
  }
  const byDay = Map.groupBy(
    [...sent.data.items, ...upcoming.data.items].filter((b) => b.sentAt ?? b.scheduledAt),
    (b) => dayOf((b.sentAt ?? b.scheduledAt)!, timeZone),
  )
  return (
    <Stack gap={4}>
      <SimpleGrid cols={7} spacing={4}>
        {WEEKDAYS.map((w) => (
          <Text key={w} size="xs" c="dimmed" ta="center" fw={600}>
            {w}
          </Text>
        ))}
      </SimpleGrid>
      <SimpleGrid cols={7} spacing={4}>
        {days.map((d) => {
          const isToday = d === today
          const past = d < today
          return (
            <Paper
              key={d}
              withBorder
              p={6}
              mih={92}
              radius="sm"
              {...(isToday
                ? { bg: 'var(--mantine-primary-color-light)' }
                : past
                  ? { bg: 'var(--mantine-color-default-hover)' }
                  : {})}
            >
              <Stack gap={4}>
                <Text size="xs" fw={isToday ? 700 : 400} {...(past ? { c: 'dimmed' } : {})}>
                  {Number(d.slice(8))}
                  {d.slice(8) === '01' || d === start
                    ? ` ${new Date(`${d}T00:00:00Z`).toLocaleString('en', { month: 'short', timeZone: 'UTC' })}`
                    : ''}
                  {isToday ? ' · today' : ''}
                </Text>
                {(byDay.get(d) ?? []).map((b) => (
                  <DayItem key={b.id} workspaceId={workspaceId} b={b} />
                ))}
              </Stack>
            </Paper>
          )
        })}
      </SimpleGrid>
      <Group gap="md" mt={4}>
        {(['email', 'sms', 'telegram'] as const).map((c) => (
          <Badge key={c} color={CHANNELS[c].color} variant="dot" size="sm" tt="none">
            {CHANNELS[c].label}
          </Badge>
        ))}
        <Text size="xs" c="dimmed">
          Filled: sent · Outlined: scheduled
        </Text>
      </Group>
    </Stack>
  )
}

function Figures({ workspaceId, range }: Props) {
  const o = useSuspenseQuery(
    siteAnalyticsOverviewOptions({ path: { workspaceId }, query: { range } }),
  ).data
  const { rows } = channelFigures(o)
  return (
    <Grid gap="lg">
      <Grid.Col span={{ base: 12, md: 8 }}>
        <ChannelTable rows={rows} compact />
      </Grid.Col>
      <Grid.Col span={{ base: 12, md: 4 }}>
        <Stack gap="sm">
          <Group justify="space-between">
            <Text size="sm">Contacts</Text>
            <Text size="sm" fw={600}>
              {o.contacts.total}
            </Text>
          </Group>
          <Group justify="space-between">
            <Text size="sm">New in the period</Text>
            <Text size="sm" fw={600}>
              {o.current.newContacts}
            </Text>
          </Group>
          <Group justify="space-between">
            <Text size="sm">Live automations</Text>
            <AnchorLink to={automationsRoute.to} params={{ workspaceId }} size="sm" fw={600}>
              {o.automations.active} · {o.automations.runsActive} in progress
            </AnchorLink>
          </Group>
        </Stack>
      </Grid.Col>
    </Grid>
  )
}

export function VariantCalendar({ workspaceId, range }: Props) {
  return (
    <Stack>
      <PageHeader title="Overview">
        <ButtonLink
          to={broadcastsRoute.to}
          params={{ workspaceId }}
          size="sm"
          leftSection={<IconPlus size={14} />}
        >
          Plan a broadcast
        </ButtonLink>
      </PageHeader>
      <AttentionSummary workspaceId={workspaceId} />
      <Checklist workspaceId={workspaceId} />
      <Card withBorder padding="lg">
        <Stack gap="sm">
          <Group justify="space-between">
            <Title order={4}>Sends</Title>
            <AnchorLink to={broadcastsRoute.to} params={{ workspaceId }} size="sm">
              All broadcasts
            </AnchorLink>
          </Group>
          <QueryBoundary fallback={<BlockSkeleton />} errorTitle="Sends did not load">
            <Schedule workspaceId={workspaceId} />
          </QueryBoundary>
        </Stack>
      </Card>
      <Card withBorder padding="lg">
        <Stack gap="sm">
          <Group justify="space-between">
            <Title order={4}>Results</Title>
            <PeriodControl range={range} />
          </Group>
          <QueryBoundary key={range} fallback={<BlockSkeleton />} errorTitle="Figures did not load">
            <Figures workspaceId={workspaceId} range={range} />
          </QueryBoundary>
        </Stack>
      </Card>
    </Stack>
  )
}
