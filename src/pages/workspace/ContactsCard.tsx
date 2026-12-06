import { BarChart } from '@mantine/charts'
import { Badge, Card, Grid, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { siteAnalyticsNewPeopleOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteAnalyticsOverview, SiteAnalyticsRange } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as newPeopleRoute } from '../../routes/workspaces/$workspaceId/analytics/new-people.tsx'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts/index.tsx'
import { useNewPeopleSeries } from './analytics/newPeopleSeries.ts'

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
      <Text size="xs" c="dimmed" tt="uppercase">
        {label}
      </Text>
      <Text fw={700} size="xl">
        {value}
      </Text>
      {children}
    </Stack>
  )
}

// ContactsCard is the period's audience, which every Channel shares (ADR 0211): how many Contacts
// the Workspace has and how many the period added, against the previous period, and the period's
// new Contacts per day by source from the New people report, drawn as the report draws them. It
// is absent until the first Contact, and its chart until the period adds one.
export function ContactsCard({
  workspaceId,
  range,
  overview,
}: {
  workspaceId: string
  range: SiteAnalyticsRange
  overview: SiteAnalyticsOverview
}) {
  const { t } = useTranslation()
  const { formatChange, formatDay, formatNumber } = useFormat()
  const series = useNewPeopleSeries()
  const people = useSuspenseQuery(
    siteAnalyticsNewPeopleOptions({ path: { workspaceId }, query: { range } }),
  ).data
  const { contacts, current, previous } = overview
  if (contacts.total === 0) {
    return null
  }
  const change = formatChange(current.newContacts, previous.newContacts)
  const bySource = series
    .map((s) => ({ ...s, count: people.timeseries.reduce((sum, p) => sum + p[s.name], 0) }))
    .filter((s) => s.count > 0)

  return (
    <Card withBorder padding="lg">
      <Stack gap="sm">
        <PageHeader order={4} title={t(($) => $.overview.contacts.title)}>
          <AnchorLink to={newPeopleRoute.to} params={{ workspaceId }} search={{ range }} size="sm">
            {t(($) => $.overview.contacts.report)}
          </AnchorLink>
        </PageHeader>
        <Grid gap="xl">
          <Grid.Col span={{ base: 12, md: 4 }}>
            <Stack gap="md">
              <Figure
                label={t(($) => $.overview.contacts.total)}
                value={
                  <AnchorLink to={contactsRoute.to} params={{ workspaceId }} inherit>
                    {formatNumber(contacts.total)}
                  </AnchorLink>
                }
              />
              <Figure
                label={t(($) => $.overview.contacts.new)}
                value={formatNumber(current.newContacts)}
              >
                <Text size="xs" c="dimmed">
                  {t(($) => $.overview.previous[range])}: {formatNumber(previous.newContacts)}
                  {change === null ? null : ` (${change})`}
                </Text>
              </Figure>
              {bySource.length > 0 && (
                <Stack gap={4}>
                  {bySource.map((s) => (
                    <Group key={s.name} justify="space-between" gap="xs">
                      <Badge variant="dot" color={s.color} size="sm" tt="none" fw={400}>
                        {s.label}
                      </Badge>
                      <Text size="sm">{formatNumber(s.count)}</Text>
                    </Group>
                  ))}
                </Stack>
              )}
            </Stack>
          </Grid.Col>
          {current.newContacts > 0 && (
            <Grid.Col span={{ base: 12, md: 8 }}>
              <BarChart
                h={180}
                data={people.timeseries}
                dataKey="date"
                type="stacked"
                xAxisProps={{ tickFormatter: formatDay }}
                valueFormatter={formatNumber}
                series={series}
              />
            </Grid.Col>
          )}
        </Grid>
      </Stack>
    </Card>
  )
}
