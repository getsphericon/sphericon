import { BarChart } from '@mantine/charts'
import { Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { sumBy } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { ChartFigure } from '../../components/ChartFigure.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type { SiteAnalyticsOverview } from '../../generated/site-orval/models.ts'
import { getSiteAnalyticsNewPeopleSuspenseQueryOptions } from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useReportSteps } from '../../hooks/useReportSteps.ts'
import { Route as newPeopleRoute } from '../../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import type { ReportPeriod } from '../../utils/reportPeriod.ts'
import { useNewPeopleSeries } from './analytics/newPeopleSeries.ts'
import { usePeriodComparison } from './analytics/periodChange.ts'
import { Figure, FigureCard, ShareBars } from './FigureCard.tsx'

// ContactsCard is the period's audience, which every Channel shares (ADR 0211): how many Contacts
// the period added, against the previous period and over its days, then the same Contacts by Created via,
// the largest first. The number of all the Contacts, a snapshot with no previous period, is the
// link to them. The card is absent until the first Contact.
export function ContactsCard({
  workspaceId,
  period,
  overview,
}: {
  workspaceId: string
  period: ReportPeriod
  overview: SiteAnalyticsOverview
}) {
  const { t } = useTranslation()
  const { formatNumber, formatPercent } = useFormat()
  const { axis } = useReportSteps()
  const { comparisonOf } = usePeriodComparison(period)
  const series = useNewPeopleSeries()
  const people = useSuspenseQuery(
    getSiteAnalyticsNewPeopleSuspenseQueryOptions(workspaceId, period),
  ).data
  const { contacts, current, previous } = overview
  if (contacts.total === 0) {
    return null
  }
  const bySource = series
    .map((s) => ({ ...s, count: sumBy(people.timeseries, (p) => p[s.name]) }))
    .filter((s) => s.count > 0)
    .toSorted((a, b) => b.count - a.count)
  const counted = sumBy(bySource, (s) => s.count)
  const days = people.timeseries.map((p) => ({
    from: p.from,
    to: p.to,
    count: sumBy(series, (s) => p[s.name]),
  }))

  return (
    <FigureCard
      title={t(($) => $.overview.contacts.title)}
      link={
        <AnchorLink to={contactsRoute.to} params={{ workspaceId }} size="sm">
          {t(($) => $.overview.contacts.total, { total: contacts.total })}
        </AnchorLink>
      }
      figure={
        <>
          <Figure
            size="md"
            label={t(($) => $.overview.contacts.new)}
            value={formatNumber(current.newContacts)}
            comparison={{
              ...comparisonOf({ current: current.newContacts, previous: previous.newContacts }),
              value: formatNumber(previous.newContacts),
            }}
          />
          {/* One Contact has no course to draw. */}
          {counted > 1 && (
            <ChartFigure label={t(($) => $.overview.contacts.daily)}>
              <BarChart
                h={120}
                data={days}
                {...axis}
                withYAxis={false}
                gridAxis="none"
                valueFormatter={formatNumber}
                series={[
                  { name: 'count', label: t(($) => $.overview.contacts.new), color: 'blue.6' },
                ]}
              />
            </ChartFigure>
          )}
        </>
      }
      breakdown={
        counted > 0 && (
          <Stack gap="md" align="stretch">
            <ShareBars
              shares={bySource.map((s) => ({
                key: s.name,
                label: s.label,
                value: formatNumber(s.count),
                share: s.count / counted,
                percent: formatPercent(s.count / counted),
                color: 'blue.6',
              }))}
            />
            <AnchorLink to={newPeopleRoute.to} params={{ workspaceId }} search={period} size="sm">
              {t(($) => $.overview.contacts.report)}
            </AnchorLink>
          </Stack>
        )
      }
    />
  )
}
