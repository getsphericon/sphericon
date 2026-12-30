import { LineChart } from '@mantine/charts'
import { Modal, SimpleGrid, Skeleton, Stack, Table, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ChartFigure } from '../../components/ChartFigure.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import type {
  SiteOnsiteFormPurpose,
  SiteOnsiteFormStatus,
} from '../../generated/site-orval/models.ts'
import { getSiteOnsiteFormReportsGetSuspenseQueryOptions } from '../../generated/site-orval/site-on-site-forms/site-on-site-forms.ts'
import { useFormat } from '../../hooks/useFormat.ts'

export function OnsiteFormReportModal({
  form,
  workspaceId,
  onClose,
}: {
  form: SiteOnsiteFormStatus | null
  workspaceId: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  return (
    <Modal
      opened={form !== null}
      onClose={onClose}
      size="xl"
      title={t(($) => $.onsiteForms.reportTitle, { name: form?.name ?? '' })}
    >
      {form && <OnsiteFormReport workspaceId={workspaceId} id={form.id} purpose={form.purpose} />}
    </Modal>
  )
}

interface ReportProps {
  workspaceId: string
  id: string
  // A banner asks for nothing, so its report has no figures of submits.
  purpose: SiteOnsiteFormPurpose
}

export function OnsiteFormReport({ workspaceId, id, purpose }: ReportProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary errorTitle={t(($) => $.onsiteForms.reportError)} fallback={<Skeleton h={360} />}>
      <Report workspaceId={workspaceId} id={id} purpose={purpose} />
    </QueryBoundary>
  )
}

function Report({ workspaceId, id, purpose }: ReportProps) {
  const captures = purpose === 'capture'
  const { t } = useTranslation()
  const { formatDay, formatNumber, formatPercent } = useFormat()
  const { data } = useSuspenseQuery(
    getSiteOnsiteFormReportsGetSuspenseQueryOptions(workspaceId, id),
  )
  const views = t(($) => $.onsiteForms.views)
  const closes = t(($) => $.onsiteForms.closes)
  const clicks = t(($) => $.onsiteForms.urlClicks)
  const submitRate = t(($) => $.onsiteForms.submitRate)
  const unavailable = t(($) => $.onsiteForms.submitRateUnavailable)
  const submits = t(($) => $.onsiteForms.submits)
  const newContacts = t(($) => $.onsiteForms.newContacts)
  const emailConfirmations = t(($) => $.onsiteForms.emailConfirmations)
  const spam = t(($) => $.onsiteForms.spam)

  return (
    <Stack>
      <Text c="dimmed" size="sm">
        {t(($) => $.onsiteForms.reportPeriod)}
      </Text>
      <SimpleGrid cols={{ base: 2, sm: 3 }}>
        <StatCard label={views} value={data.totals.views} />
        {captures && (
          <>
            <StatCard label={submits} value={data.totals.submits} />
            <StatCard label={spam} value={data.totals.spam} />
            <StatCard label={submitRate} value={data.totals.submitRate ?? unavailable} percent />
          </>
        )}
        <StatCard label={closes} value={data.totals.closes} />
        <StatCard label={clicks} value={data.totals.clicks} />
        {captures && (
          <>
            <StatCard label={newContacts} value={data.totals.newContacts} />
            <StatCard label={emailConfirmations} value={data.totals.emailConfirmations} />
          </>
        )}
      </SimpleGrid>
      {captures && (
        <Text c="dimmed" size="sm">
          {t(($) => $.onsiteForms.submitRateExplanation)}
        </Text>
      )}
      <ChartFigure label={t(($) => $.onsiteForms.visitorsChart)}>
        <LineChart
          h={260}
          data={data.daily}
          dataKey="day"
          xAxisProps={{ tickFormatter: formatDay }}
          yAxisProps={{ allowDecimals: false }}
          valueFormatter={formatNumber}
          withLegend
          series={[
            { name: 'views', label: views, color: 'violet.6' },
            { name: 'closes', label: closes, color: 'orange.6' },
            { name: 'clicks', label: clicks, color: 'cyan.6' },
          ]}
        />
      </ChartFigure>
      {captures && (
        <>
          <ChartFigure label={t(($) => $.onsiteForms.outcomesChart)}>
            <LineChart
              h={260}
              data={data.daily}
              dataKey="day"
              xAxisProps={{ tickFormatter: formatDay }}
              yAxisProps={{ allowDecimals: false }}
              valueFormatter={formatNumber}
              withLegend
              series={[
                { name: 'submits', label: submits, color: 'blue.6' },
                { name: 'newContacts', label: newContacts, color: 'teal.6' },
                { name: 'emailConfirmations', label: emailConfirmations, color: 'grape.6' },
                { name: 'spam', label: spam, color: 'red.6' },
              ]}
            />
          </ChartFigure>
          <ChartFigure label={submitRate}>
            <LineChart
              h={180}
              data={data.daily}
              dataKey="day"
              xAxisProps={{ tickFormatter: formatDay }}
              yAxisProps={{ tickFormatter: formatPercent }}
              valueFormatter={formatPercent}
              connectNulls={false}
              withLegend
              series={[{ name: 'submitRate', label: submitRate, color: 'blue.6' }]}
            />
          </ChartFigure>
        </>
      )}
      <details>
        <summary>{t(($) => $.onsiteForms.dailyCounts)}</summary>
        <Table.ScrollContainer minWidth={680}>
          <Table>
            <Table.Thead>
              <Table.Tr>
                <Table.Th>{t(($) => $.onsiteForms.reportDay)}</Table.Th>
                <Table.Th>{views}</Table.Th>
                <Table.Th>{closes}</Table.Th>
                <Table.Th scope="col">{clicks}</Table.Th>
                {captures && <Table.Th>{submitRate}</Table.Th>}
                {captures && <Table.Th>{submits}</Table.Th>}
                {captures && <Table.Th scope="col">{spam}</Table.Th>}
                {captures && <Table.Th>{newContacts}</Table.Th>}
                {captures && <Table.Th scope="col">{emailConfirmations}</Table.Th>}
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {data.daily.map((day) => (
                <Table.Tr key={day.day}>
                  <Table.Th scope="row">{formatDay(day.day)}</Table.Th>
                  <Table.Td>{formatNumber(day.views)}</Table.Td>
                  <Table.Td>{formatNumber(day.closes)}</Table.Td>
                  <Table.Td>{formatNumber(day.clicks)}</Table.Td>
                  {captures && (
                    <>
                      <Table.Td>
                        {day.submitRate === null ? unavailable : formatPercent(day.submitRate)}
                      </Table.Td>
                      <Table.Td>{formatNumber(day.submits)}</Table.Td>
                      <Table.Td>{formatNumber(day.spam)}</Table.Td>
                      <Table.Td>{formatNumber(day.newContacts)}</Table.Td>
                      <Table.Td>{formatNumber(day.emailConfirmations)}</Table.Td>
                    </>
                  )}
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Table.ScrollContainer>
      </details>
    </Stack>
  )
}
