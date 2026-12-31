import { LineChart } from '@mantine/charts'
import { Modal, Select, SimpleGrid, Skeleton, Stack, Table, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { startTransition, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ChartFigure } from '../../components/ChartFigure.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import type {
  OnsiteFormFigures,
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
  const { formatDay, formatNumber, formatPercent, formatMoney } = useFormat()
  const [version, setVersion] = useState('all')
  const { data } = useSuspenseQuery(
    getSiteOnsiteFormReportsGetSuspenseQueryOptions(
      workspaceId,
      id,
      version !== 'all' ? { version: Number(version) } : undefined,
    ),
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
  const revenue = t(($) => $.onsiteForms.capturedRevenue)
  const daily = t(($) => $.onsiteForms.dailyCounts)
  const deviceLabel = t(($) => $.onsiteForms.reportDevice)
  const devices = {
    desktop: t(($) => $.onsiteForms.desktop),
    mobile: t(($) => $.onsiteForms.reportMobile),
    unknown: t(($) => $.onsiteForms.reportUnknown),
  }
  const amount = (value: string) =>
    data.reportingCurrency === null ? unavailable : formatMoney(value, data.reportingCurrency)
  function table(
    label: string,
    column: string,
    rows: (OnsiteFormFigures & { label: string; capturedRevenue: string })[],
  ) {
    return (
      <Table.ScrollContainer minWidth={680}>
        <Table aria-label={label}>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{column}</Table.Th>
              <Table.Th ta="right">{views}</Table.Th>
              <Table.Th ta="right">{closes}</Table.Th>
              <Table.Th ta="right" scope="col">
                {clicks}
              </Table.Th>
              {captures && <Table.Th ta="right">{submitRate}</Table.Th>}
              {captures && <Table.Th ta="right">{submits}</Table.Th>}
              {captures && (
                <Table.Th ta="right" scope="col">
                  {spam}
                </Table.Th>
              )}
              {captures && <Table.Th ta="right">{newContacts}</Table.Th>}
              {captures && (
                <Table.Th ta="right" scope="col">
                  {emailConfirmations}
                </Table.Th>
              )}
              {captures && (
                <Table.Th ta="right" scope="col">
                  {revenue}
                </Table.Th>
              )}
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {rows.map((row) => (
              <Table.Tr key={row.label}>
                <Table.Th scope="row">{row.label}</Table.Th>
                <Table.Td ta="right">{formatNumber(row.views)}</Table.Td>
                <Table.Td ta="right">{formatNumber(row.closes)}</Table.Td>
                <Table.Td ta="right">{formatNumber(row.clicks)}</Table.Td>
                {captures && (
                  <>
                    <Table.Td ta="right">
                      {row.submitRate === null ? unavailable : formatPercent(row.submitRate)}
                    </Table.Td>
                    <Table.Td ta="right">{formatNumber(row.submits)}</Table.Td>
                    <Table.Td ta="right">{formatNumber(row.spam)}</Table.Td>
                    <Table.Td ta="right">{formatNumber(row.newContacts)}</Table.Td>
                    <Table.Td ta="right">{formatNumber(row.emailConfirmations)}</Table.Td>
                    <Table.Td ta="right">{amount(row.capturedRevenue)}</Table.Td>
                  </>
                )}
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    )
  }

  return (
    <Stack>
      <Text variant="description" c="dimmed" size="sm">
        {t(($) => $.onsiteForms.reportPeriod)}
      </Text>
      {data.versions.length > 0 && (
        <Select
          label={t(($) => $.onsiteForms.reportVersion)}
          value={version}
          allowDeselect={false}
          onChange={(value) => startTransition(() => setVersion(value ?? 'all'))}
          data={[
            { value: 'all', label: t(($) => $.onsiteForms.allVersions) },
            ...data.versions.map(String),
          ]}
        />
      )}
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
            <StatCard label={revenue} value={amount(data.capturedRevenue)} />
            <StatCard label={newContacts} value={data.totals.newContacts} />
            <StatCard label={emailConfirmations} value={data.totals.emailConfirmations} />
          </>
        )}
      </SimpleGrid>
      {captures && (
        <Text variant="description" c="dimmed" size="sm">
          {t(($) => $.onsiteForms.submitRateExplanation)}
        </Text>
      )}
      {captures && (
        <Text variant="description" c="dimmed" size="sm">
          {t(($) => $.onsiteForms.capturedExplanation)}
        </Text>
      )}
      {data.byDevice.length > 0 &&
        table(
          deviceLabel,
          deviceLabel,
          data.byDevice.map(({ device, figures, capturedRevenue }) => ({
            ...figures,
            label: devices[device],
            capturedRevenue,
          })),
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
        <summary>{daily}</summary>
        {table(
          daily,
          t(($) => $.onsiteForms.reportDay),
          data.daily.map((row) => ({ ...row, label: formatDay(row.day) })),
        )}
      </details>
    </Stack>
  )
}
