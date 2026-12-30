import { DataList } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { MailboxProviderTable } from '../../../components/MailboxProviderTable.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { whileCounting } from '../../../components/results/whileCounting.ts'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import type {
  SiteEmailBroadcastFigures,
  SiteEmailBroadcastResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteEmailBroadcastsGetSuspenseQueryOptions } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as emailReportRoute } from '../../../routes/workspaces/$workspaceId/email-broadcasts/$broadcastId/report.tsx'
import { variantOf } from '../../../utils/broadcastVariant.ts'
import { BroadcastPreviewButton } from '../BroadcastPreview.tsx'
import { BroadcastReportView } from '../report.tsx'
import type { ReportTab } from '../report.tsx'
import { VariantMessages } from '../VariantMessages.tsx'
import { useEmailFigures } from './EmailFigures.tsx'
import { EmailMessage } from './EmailMessage.tsx'

// The subject, when it tells more than the name above it: none when it is the name or starts with
// it, which only repeats the title.
function subjectLine(broadcast: SiteEmailBroadcastResource): string | null {
  const subject = variantOf(broadcast).subject.trim()
  return subject.toLowerCase().startsWith(broadcast.name.trim().toLowerCase()) ? null : subject
}

// The split by Mailbox provider as a tab of its own: none while no message is sent to any provider,
// as MailboxProviderTable has no table for it: a row of zeros says nothing.
function useProviderTabs(stats: SiteEmailBroadcastFigures): ReportTab[] {
  const { t } = useTranslation()
  const rows = stats.mailboxProviders
  if (!rows.some((row) => row.delivered.denominator > 0)) {
    return []
  }
  return [
    {
      value: 'providers',
      label: t(($) => $.mailboxProviders.title),
      panel: <MailboxProviderTable rows={rows} withTitle={false} />,
    },
  ]
}

// An email Broadcast's report (ADR 0210), read through email's endpoint: its figures (opens,
// deliveries, bounces, complaints, captured mail and the split by Mailbox provider), its subject
// and its mail as a preview.
export function EmailBroadcastReportPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      <EmailBroadcastReport />
    </QueryBoundary>
  )
}

function EmailBroadcastReport() {
  const { t } = useTranslation()
  const { workspaceId, broadcastId } = emailReportRoute.useParams()
  const broadcast = useSuspenseQuery({
    ...getSiteEmailBroadcastsGetSuspenseQueryOptions(workspaceId, broadcastId),
    refetchInterval: (query) => whileCounting(query.state.data?.stats.results),
  }).data
  const subject = subjectLine(broadcast)
  return (
    <BroadcastReportView
      broadcast={broadcast}
      channel="email"
      stats={broadcast.stats}
      hardBounces={broadcast.stats.hardBouncedCount}
      figures={useEmailFigures(broadcast.stats)}
      tabs={useProviderTabs(broadcast.stats)}
      details={
        subject === null ? null : (
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.broadcasts.subjectLabel)}</DataList.ItemLabel>
            <DataList.ItemValue>{subject}</DataList.ItemValue>
          </DataList.Item>
        )
      }
      preview={
        <BroadcastPreviewButton>
          <VariantMessages
            variants={broadcast.variants}
            render={(variant) => <EmailMessage content={variant} fromEmail={broadcast.fromEmail} />}
          />
        </BroadcastPreviewButton>
      }
    />
  )
}
