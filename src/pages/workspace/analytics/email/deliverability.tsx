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
import type { FieldColumn } from '../../../../utils/tableColumns.ts'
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
        withTableBorder
        highlightOnHover
        // A table wider than the page scrolls sideways; a keyboard reaches the scroll through its focus.
        records={domains}
        idAccessor="sendingDomainId"
        columns={[
          {
            accessor: 'domain',
            title: t(($) => $.analytics.deliverability.domain),
          } satisfies FieldColumn<(typeof domains)[number]>,
          {
            accessor: 'sent',
            title: t(($) => $.analytics.deliverability.sent),
            textAlign: 'right',
            render: (record) => record.bounceRate.denominator,
          },
          {
            accessor: 'delivered',
            title: t(($) => $.analytics.deliverability.delivered),
            textAlign: 'right',
            render: (record) => record.complaintCoverage.denominator,
          },
          {
            accessor: 'hardBounces',
            title: t(($) => $.analytics.deliverability.hardBounces),
            textAlign: 'right',
            render: (record) => record.bounceRate.numerator,
          },
          {
            accessor: 'complaints',
            title: t(($) => $.analytics.deliverability.complaints),
            textAlign: 'right',
            render: (record) => record.complaintRate.numerator,
          },
          {
            accessor: 'complaintRate',
            title: t(($) => $.analytics.deliverability.complaintRate),
            textAlign: 'right',
            // Undefined over some delivered mail is under the volume floor of counted deliveries,
            // none counted included: too little to judge.
            render: (record) =>
              record.complaintRate.rate === null && record.complaintCoverage.denominator > 0
                ? t(($) => $.analytics.deliverability.tooFew)
                : formatRate(record.complaintRate.rate),
          },
          {
            accessor: 'complaintCoverage',
            title: t(($) => $.analytics.deliverability.complaintCoverage),
            textAlign: 'right',
            render: (record) => formatRate(record.complaintCoverage.rate),
          },
          {
            accessor: 'bounceRate',
            title: t(($) => $.analytics.deliverability.bounceRate),
            textAlign: 'right',
            render: (record) => formatRate(record.bounceRate.rate),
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
