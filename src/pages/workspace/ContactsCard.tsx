import { SimpleGrid, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { sumBy } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type { SiteAnalyticsOverview } from '../../generated/site-orval/models.ts'
import { getSiteAnalyticsNewPeopleSuspenseQueryOptions } from '../../generated/site-orval/site-analytics/site-analytics.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as newPeopleRoute } from '../../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import type { ReportPeriod } from '../../utils/reportPeriod.ts'
import { useNewPeopleSeries } from './analytics/newPeopleSeries.ts'
import { usePeriodComparison } from './analytics/periodChange.ts'

// Figure is one labelled figure of the card, with what is under it.
function Figure({
  label,
  value,
  children,
}: {
  label: string
  value: ReactNode
  children?: ReactNode
}) {
  return (
    <Stack gap={0}>
      <Text size="xs" c="dimmed">
        {label}
      </Text>
      <Text fw="bold" size="xl">
        {value}
      </Text>
      {children}
    </Stack>
  )
}

// ContactsCard is the period's audience, which every Channel shares (ADR 0211): how many Contacts
// the Workspace has and how many the period added, against the previous period, then the period's
// new Contacts by source from the New people report, each with its share of them. The figures fill
// one row; the per-day chart is the report's, one link away. It is absent until the first Contact.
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
  const { comparisonOf } = usePeriodComparison(period)
  const series = useNewPeopleSeries()
  const people = useSuspenseQuery(
    getSiteAnalyticsNewPeopleSuspenseQueryOptions(workspaceId, period),
  ).data
  const { contacts, current, previous } = overview
  if (contacts.total === 0) {
    return null
  }
  const { label, change } = comparisonOf({
    current: current.newContacts,
    previous: previous.newContacts,
  })
  const bySource = series
    .map((s) => ({ ...s, count: sumBy(people.timeseries, (p) => p[s.name]) }))
    .filter((s) => s.count > 0)

  return (
    <Stack component="section" gap="sm">
      <PageHeader order={2} title={t(($) => $.overview.contacts.title)}>
        <AnchorLink to={newPeopleRoute.to} params={{ workspaceId }} search={period} size="sm">
          {t(($) => $.overview.contacts.report)}
        </AnchorLink>
      </PageHeader>
      <SimpleGrid cols={{ base: 2, md: 2 + bySource.length }} spacing="xl" verticalSpacing="lg">
        <Figure
          label={t(($) => $.overview.contacts.total)}
          value={
            <AnchorLink to={contactsRoute.to} params={{ workspaceId }} inherit>
              {formatNumber(contacts.total)}
            </AnchorLink>
          }
        />
        <Figure label={t(($) => $.overview.contacts.new)} value={formatNumber(current.newContacts)}>
          <Text size="xs" c="dimmed">
            {label}: {formatNumber(previous.newContacts)}
            {change === null ? null : ` (${change})`}
          </Text>
        </Figure>
        {bySource.map((s) => (
          <Figure key={s.name} label={s.label} value={formatNumber(s.count)}>
            <Text size="xs" c="dimmed">
              {t(($) => $.overview.contacts.share, {
                share: formatPercent(s.count / current.newContacts),
              })}
            </Text>
          </Figure>
        ))}
      </SimpleGrid>
    </Stack>
  )
}
