import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { siteEmailBroadcastsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEmailBroadcastResource } from '../../../generated/site/types.gen.ts'
import { Route as emailReportRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/email/$broadcastId/report.tsx'
import { BroadcastPreviewButton } from '../BroadcastPreview.tsx'
import { BroadcastReportView } from '../report.tsx'
import { EmailMessage } from './EmailMessage.tsx'

// The subject, when it tells more than the name above it: none when it is the name or starts with
// it, which only repeats the title.
function subjectLine(broadcast: SiteEmailBroadcastResource): string | null {
  const subject = broadcast.content.subject.trim()
  return subject.toLowerCase().startsWith(broadcast.name.trim().toLowerCase()) ? null : subject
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
  const { workspaceId, broadcastId } = emailReportRoute.useParams()
  const broadcast = useSuspenseQuery(
    siteEmailBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  ).data
  return (
    <BroadcastReportView
      broadcast={broadcast}
      subject={subjectLine(broadcast)}
      preview={
        <BroadcastPreviewButton mergeTags>
          <EmailMessage content={broadcast.content} />
        </BroadcastPreviewButton>
      }
    />
  )
}
