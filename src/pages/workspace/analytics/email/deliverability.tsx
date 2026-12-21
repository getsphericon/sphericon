import { EmptyState, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../../../components/DataTable.tsx'
import { MailboxProviderTable } from '../../../../components/MailboxProviderTable.tsx'
import { PageHeader } from '../../../../components/PageHeader.tsx'
import { getSiteAnalyticsDeliverabilitySuspenseQueryOptions } from '../../../../generated/site-orval/site-analytics/site-analytics.ts'
import { useAnalyticsRange } from '../../../../hooks/useAnalyticsRange.ts'
import { useFormat } from '../../../../hooks/useFormat.ts'
import { Route as deliverabilityRoute } from '../../../../routes/workspaces/$workspaceId/analytics/email/deliverability.tsx'
import { ReportBoundary } from '../ReportBoundary.tsx'

// DeliverabilityPage is the Deliverability page of the email report: each Sending domain's
// Complaint and Bounce rate over the section's window, with the counts they are made of and the
// share of the deliveries the Complaint rate counts (ADR 0185). Numbers only: the core sets no limit
// on them, so no rate is coloured as good or bad.
export function DeliverabilityPage() {
  const { t } = useTranslation()
  return (
    <>
      <PageHeader title={t(($) => $.analytics.nav.deliverability)} />
      <ReportBoundary errorTitle={t(($) => $.analytics.deliverability.loadError)}>
        <Stack>
          <DeliverabilityReport />
          <DeliverabilityByProvider />
        </Stack>
      </ReportBoundary>
    </>
  )
}

function DeliverabilityReport() {
  const { t } = useTranslation()
  const { formatRate } = useFormat()
  const { workspaceId } = deliverabilityRoute.useParams()
  const range = useAnalyticsRange()

  const options = getSiteAnalyticsDeliverabilitySuspenseQueryOptions(workspaceId, { range })
  const domains = useSuspenseQuery(options).data.domains

  return (
    <Stack gap="xs">
      {domains.length > 0 && (
        <Text size="sm" c="dimmed">
          {t(($) => $.analytics.deliverability.note)}
        </Text>
      )}
      <DataTable
        searchPlaceholder={t(($) => $.table.searchDomain)}
        refreshQueryKey={options.queryKey}
        emptyState={<EmptyState title={t(($) => $.analytics.deliverability.empty)} />}
        rowClick="none"
        withTableBorder
        data={domains}
        getRowId={(record) => record.sendingDomainId}
        columns={[
          {
            accessorKey: 'domain',
            header: t(($) => $.analytics.deliverability.domain),
          },
          {
            id: 'sent',
            header: t(($) => $.analytics.deliverability.sent),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => record.bounceRate.denominator,
          },
          {
            id: 'delivered',
            header: t(($) => $.analytics.deliverability.delivered),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => record.complaintCoverage.denominator,
          },
          {
            id: 'hardBounces',
            header: t(($) => $.analytics.deliverability.hardBounces),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => record.bounceRate.numerator,
          },
          {
            id: 'senderRejections',
            header: t(($) => $.analytics.deliverability.senderRejections),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => record.senderRejectionRate.numerator,
          },
          {
            id: 'complaints',
            header: t(($) => $.analytics.deliverability.complaints),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => record.complaintRate.numerator,
          },
          {
            id: 'complaintRate',
            header: t(($) => $.analytics.deliverability.complaintRate),
            meta: { align: 'end' },
            // Undefined over some delivered mail is under the volume floor of counted deliveries,
            // none counted included: too little to judge.
            cell: ({ row: { original: record } }) =>
              record.complaintRate.rate === null && record.complaintCoverage.denominator > 0
                ? t(($) => $.analytics.deliverability.tooFew)
                : formatRate(record.complaintRate.rate),
          },
          {
            id: 'complaintCoverage',
            header: t(($) => $.analytics.deliverability.complaintCoverage),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => formatRate(record.complaintCoverage.rate),
          },
          {
            id: 'bounceRate',
            header: t(($) => $.analytics.deliverability.bounceRate),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => formatRate(record.bounceRate.rate),
          },
          {
            id: 'senderRejectionRate',
            header: t(($) => $.analytics.deliverability.senderRejectionRate),
            meta: { align: 'end' },
            cell: ({ row: { original: record } }) => formatRate(record.senderRejectionRate.rate),
          },
        ]}
      />
    </Stack>
  )
}

// The window's email messages split by Mailbox provider (ADR 0185): a send cohort of the messages
// themselves, beside the domains' rates, shown whether or not a domain had traffic. Its rows are
// the messages sent in the window, which the note under them sets apart from those rates.
function DeliverabilityByProvider() {
  const { t } = useTranslation()
  const { workspaceId } = deliverabilityRoute.useParams()
  const range = useAnalyticsRange()

  const rows = useSuspenseQuery(
    getSiteAnalyticsDeliverabilitySuspenseQueryOptions(workspaceId, { range }),
  ).data.mailboxProviders

  // With no message sent the table shows nothing, and so does its note.
  if (rows.every((row) => row.delivered.denominator === 0)) {
    return null
  }
  return (
    <Stack gap="xs">
      <MailboxProviderTable rows={rows} />
      <Text size="sm" c="dimmed">
        {t(($) => $.mailboxProviders.windowNote)}
      </Text>
    </Stack>
  )
}
