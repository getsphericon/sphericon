import { Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CenteredEmptyState } from '../../../../components/CenteredEmptyState.tsx'
import { DataTable } from '../../../../components/DataTable.tsx'
import { MailboxProviderTable } from '../../../../components/MailboxProviderTable.tsx'
import {
  siteAnalyticsDeliverabilityOptions,
  siteAnalyticsDeliverabilityQueryKey,
} from '../../../../generated/site/@tanstack/react-query.gen.ts'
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
    <ReportBoundary
      tableQueryKeyFor={siteAnalyticsDeliverabilityQueryKey}
      errorTitle={t(($) => $.analytics.deliverability.loadError)}
    >
      <Stack>
        <DeliverabilityReport />
        <DeliverabilityByProvider />
      </Stack>
    </ReportBoundary>
  )
}

function DeliverabilityReport() {
  const { t } = useTranslation()
  const { formatRate } = useFormat()
  const { workspaceId } = deliverabilityRoute.useParams()
  const range = useAnalyticsRange()

  const domains = useSuspenseQuery(
    siteAnalyticsDeliverabilityOptions({ path: { workspaceId }, query: { range } }),
  ).data.domains

  if (domains.length === 0) {
    return <CenteredEmptyState title={t(($) => $.analytics.deliverability.empty)} />
  }

  return (
    <Stack gap="xs">
      <Text size="sm" c="dimmed">
        {t(($) => $.analytics.deliverability.note)}
      </Text>
      <DataTable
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
    siteAnalyticsDeliverabilityOptions({ path: { workspaceId }, query: { range } }),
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
