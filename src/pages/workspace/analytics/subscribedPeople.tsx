import { BarChart } from '@mantine/charts'
import { SimpleGrid, Stack, Table, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ChartFigure } from '../../../components/ChartFigure.tsx'
import { TabbedPage } from '../../../components/PageTabs.tsx'
import { usePeopleReportTabs } from '../../../components/pageTabSets.ts'
import { StatCard } from '../../../components/StatCard.tsx'
import type { SiteAnalyticsChannelSubscribers } from '../../../generated/site-orval/models.ts'
import { getSiteAnalyticsSubscribedPeopleSuspenseQueryOptions } from '../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsChannelNames } from '../../../hooks/useAnalyticsChannelNames.ts'
import { useAnalyticsPeriod } from '../../../hooks/useAnalyticsPeriod.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useReportSteps } from '../../../hooks/useReportSteps.ts'
import { Route as subscribedPeopleRoute } from '../../../routes/workspaces/$workspaceId/analytics/subscribed-people.tsx'
import { ReportBoundary } from './ReportBoundary.tsx'
import { ReportEmptyState } from './ReportEmptyState.tsx'

// signed is a net with its sign spelled out, so a step that lost people reads at a glance.
function signed(net: number) {
  return net > 0 ? `+${net}` : `${net}`
}

// SubscribedPeoplePage is the Subscribed people report: a section per Channel, its current number
// beside its flow, and no number of the people reachable on any Channel (ADR 0211).
export function SubscribedPeoplePage() {
  const tabs = usePeopleReportTabs()
  return (
    <TabbedPage tabs={tabs}>
      <ReportBoundary>
        <SubscribedPeopleReport />
      </ReportBoundary>
    </TabbedPage>
  )
}

function SubscribedPeopleReport() {
  const { workspaceId } = subscribedPeopleRoute.useParams()
  const period = useAnalyticsPeriod()
  const channelNames = useAnalyticsChannelNames()

  const report = useSuspenseQuery(
    getSiteAnalyticsSubscribedPeopleSuspenseQueryOptions(workspaceId, period),
  ).data

  return (
    <Stack gap="xl">
      {report.channels.map((part) => (
        <ChannelSubscribersSection
          key={part.channel}
          name={channelNames[part.channel]}
          part={part}
        />
      ))}
    </Stack>
  )
}

// ChannelSubscribersSection is one Channel's Subscribed people: its current number beside its
// flow. It names no Channel of its own: the report hands it the part and the Channel's name.
function ChannelSubscribersSection({
  name,
  part,
}: {
  name: string
  part: SiteAnalyticsChannelSubscribers
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { axis, nameOf } = useReportSteps()
  const changed = part.series.filter((p) => p.subscribed > 0 || p.unsubscribed > 0)

  return (
    <Stack gap="md" component="section" aria-label={name}>
      <Title order={2}>{name}</Title>
      <SimpleGrid cols={{ base: 1, sm: 3 }}>
        <StatCard label={t(($) => $.analytics.subscribedPeople.current)} value={part.current} />
      </SimpleGrid>

      <Stack gap="xs">
        <Title order={3}>{t(($) => $.analytics.subscribedPeople.flow)}</Title>
        {changed.length === 0 ? (
          <ReportEmptyState title={t(($) => $.analytics.subscribedPeople.empty)} />
        ) : (
          <>
            <ChartFigure label={t(($) => $.analytics.subscribedPeople.chart, { channel: name })}>
              <BarChart
                h={260}
                data={part.series}
                {...axis}
                valueFormatter={formatNumber}
                withLegend
                series={[
                  {
                    name: 'subscribed',
                    label: t(($) => $.analytics.subscribedPeople.subscribed),
                    color: 'teal.6',
                  },
                  {
                    name: 'unsubscribed',
                    label: t(($) => $.analytics.subscribedPeople.unsubscribed),
                    color: 'gray.5',
                  },
                ]}
              />
            </ChartFigure>
            <Table>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>{t(($) => $.analytics.subscribedPeople.date)}</Table.Th>
                  <Table.Th>{t(($) => $.analytics.subscribedPeople.subscribed)}</Table.Th>
                  <Table.Th>{t(($) => $.analytics.subscribedPeople.unsubscribed)}</Table.Th>
                  <Table.Th>{t(($) => $.analytics.subscribedPeople.net)}</Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {changed.toReversed().map((p) => (
                  <Table.Tr key={p.from}>
                    <Table.Td>{nameOf(p)}</Table.Td>
                    <Table.Td>{formatNumber(p.subscribed)}</Table.Td>
                    <Table.Td>{formatNumber(p.unsubscribed)}</Table.Td>
                    <Table.Td>
                      <Text c={p.net < 0 ? 'red' : 'inherit'}>{signed(p.net)}</Text>
                    </Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          </>
        )}
      </Stack>
    </Stack>
  )
}
