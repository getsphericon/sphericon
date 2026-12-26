import { Badge, Card, Grid, Group, Progress, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useId } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { conditionText } from '../../components/segments/conditionText.ts'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { BroadcastChannel as zBroadcastChannel } from '../../generated/site-orval/forms.ts'
import type { SegmentCondition, SiteSegmentResource } from '../../generated/site-orval/models.ts'
import {
  getSiteSegmentsPreviewSuspenseQueryOptions,
  getSiteSegmentUsesListSuspenseQueryOptions,
} from '../../generated/site-orval/site-segments/site-segments.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as segmentsDetailRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/index.tsx'
import { ContactSample } from './ContactSample.tsx'
import { UnknownEngagement } from './SegmentMatch.tsx'
import { segmentUseLink } from './segmentUseLink.ts'

// How many uses the overview names; its tab lists them all.
const USES_SHOWN = 5

interface OverviewProps {
  workspaceId: string
  segment: SiteSegmentResource
}

// What a Segment is at a glance: its Condition, how many Contacts it matches now and whom a
// Broadcast could reach, the first of them, and what uses it. The other tabs list each whole.
export function SegmentOverview({ workspaceId, segment }: OverviewProps) {
  const { t } = useTranslation()
  return (
    <Grid>
      <Grid.Col span={{ base: 12, md: 7 }}>
        <OverviewCard title={t(($) => $.segments.conditionLabel)}>
          <ConditionLines condition={segment.condition} />
        </OverviewCard>
      </Grid.Col>
      <Grid.Col span={{ base: 12, md: 5 }}>
        <OverviewCard title={t(($) => $.segments.overview.size)}>
          <SegmentSize workspaceId={workspaceId} segment={segment} />
        </OverviewCard>
      </Grid.Col>
      <Grid.Col span={{ base: 12, md: 7 }}>
        <OverviewCard
          title={t(($) => $.segments.matchingContacts)}
          more={
            <AnchorLink
              size="sm"
              to={segmentsDetailRoute.to}
              params={{ workspaceId, segmentId: segment.id }}
              search={{ tab: 'contacts' }}
            >
              {t(($) => $.segments.overview.allContacts)}
            </AnchorLink>
          }
        >
          <FirstContacts workspaceId={workspaceId} segment={segment} />
        </OverviewCard>
      </Grid.Col>
      <Grid.Col span={{ base: 12, md: 5 }}>
        <OverviewCard
          title={t(($) => $.segments.uses.title)}
          more={
            <AnchorLink
              size="sm"
              to={segmentsDetailRoute.to}
              params={{ workspaceId, segmentId: segment.id }}
              search={{ tab: 'uses' }}
            >
              {t(($) => $.segments.overview.allUses)}
            </AnchorLink>
          }
        >
          <FirstUses workspaceId={workspaceId} segment={segment} />
        </OverviewCard>
      </Grid.Col>
    </Grid>
  )
}

// One part of the overview, which loads and fails on its own.
function OverviewCard({
  title,
  more,
  children,
}: {
  title: string
  more?: ReactNode
  children: ReactNode
}) {
  const { t } = useTranslation()
  const titleId = useId()
  return (
    <Card component="section" withBorder h="100%" aria-labelledby={titleId}>
      <Stack>
        <Group justify="space-between">
          <Title order={2} id={titleId}>
            {title}
          </Title>
          {more}
        </Group>
        <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.alerts.loadErrorTitle)}>
          {children}
        </QueryBoundary>
      </Stack>
    </Card>
  )
}

// A Condition as a list: a test or a group a line, after the word that joins it. A negated one is
// a single line, as its "not" covers every test.
function ConditionLines({ condition }: { condition: SegmentCondition }) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const { formatDay, formatNumber, formatMoney } = useFormat()
  const words = { t, labelOf, formatDay, formatNumber, formatMoney }
  if (condition.entries.length === 0 || condition.not === true) {
    return <Text size="sm">{conditionText(words, condition)}</Text>
  }
  return (
    <Stack gap="xs">
      {condition.entries.map((entry, index) => (
        // oxlint-disable-next-line react/no-array-index-key -- an entry has no id, and the list is read only
        <Group key={index} gap="sm" wrap="nowrap" align="flex-start">
          <Badge variant="light" color="gray" miw={72}>
            {index === 0
              ? t(($) => $.segments.overview.where)
              : t(($) => $.segments.conditionText[condition.combinator])}
          </Badge>
          <Text size="sm">{conditionText(words, { ...condition, entries: [entry] })}</Text>
        </Group>
      ))}
    </Stack>
  )
}

function SegmentSize({ workspaceId, segment }: OverviewProps) {
  const { t } = useTranslation()
  const { formatNumber, formatPercent } = useFormat()
  const { condition } = segment
  const [{ data: match }, { data: everyone }] = useSuspenseQueries({
    queries: [
      getSiteSegmentsPreviewSuspenseQueryOptions(workspaceId, { condition }),
      getSiteSegmentsPreviewSuspenseQueryOptions(workspaceId, {}),
    ],
  })
  // Whom a Broadcast would take on each Channel, through its default Integration.
  const reach = useSuspenseQueries({
    queries: zBroadcastChannel.options.map((channel) =>
      getSiteSegmentsPreviewSuspenseQueryOptions(workspaceId, { condition, channel }),
    ),
  })
  return (
    <Stack>
      <Stack gap={4}>
        <Text size="xl" variant="strong">
          {t(($) => $.segments.previewCount, { count: match.count })}
        </Text>
        {everyone.count > 0 && (
          <Text size="sm" c="dimmed">
            {t(($) => $.segments.overview.share, {
              share: formatPercent(match.count / everyone.count),
            })}
          </Text>
        )}
        <UnknownEngagement count={match.unknownEngagement} />
      </Stack>
      <Stack gap="xs">
        <Text size="sm">{t(($) => $.segments.overview.reach)}</Text>
        {zBroadcastChannel.options.map((channel, index) => {
          const recipients = reach[index]?.data.recipients ?? 0
          const label = t(($) => $.broadcasts.channels[channel])
          return (
            <Stack key={channel} gap={4}>
              <Group justify="space-between">
                <Text size="sm" c="dimmed">
                  {label}
                </Text>
                <Text size="sm">{formatNumber(recipients)}</Text>
              </Group>
              <Progress
                aria-label={label}
                value={match.count > 0 ? (recipients / match.count) * 100 : 0}
              />
            </Stack>
          )
        })}
      </Stack>
    </Stack>
  )
}

function FirstContacts({ workspaceId, segment }: OverviewProps) {
  const { data } = useSuspenseQuery(
    getSiteSegmentsPreviewSuspenseQueryOptions(workspaceId, { condition: segment.condition }),
  )
  return <ContactSample workspaceId={workspaceId} contacts={data.contacts} />
}

function FirstUses({ workspaceId, segment }: OverviewProps) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteSegmentUsesListSuspenseQueryOptions(workspaceId, segment.id),
  )
  if (data.items.length === 0) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.segments.uses.empty)}
      </Text>
    )
  }
  return (
    <Stack gap="xs">
      {data.items.slice(0, USES_SHOWN).map((use) => (
        <Group key={`${use.kind}-${use.id}`} justify="space-between" wrap="nowrap">
          <AnchorLink size="sm" {...segmentUseLink(workspaceId, segment.id, use)}>
            {use.name}
          </AnchorLink>
          <Text size="sm" c="dimmed">
            {t(($) => $.usedByKind[use.kind])}
          </Text>
        </Group>
      ))}
    </Stack>
  )
}
