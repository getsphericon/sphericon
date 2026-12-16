import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { SmsMessage } from '../../../components/sms/SmsMessage.tsx'
import { siteSmsBroadcastsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as smsReportRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report.tsx'
import { BroadcastPreviewButton } from '../BroadcastPreview.tsx'
import { BroadcastReportView } from '../report.tsx'
import { useSmsFigures } from './SmsFigures.tsx'

// An SMS Broadcast's report (ADR 0210), read through SMS's endpoint: its figures (delivered and
// undelivered texts and the delivery rate; no opens, bounces or complaints, and no tab or line of
// its own) and its text as a preview.
export function SmsBroadcastReportPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      <SmsBroadcastReport />
    </QueryBoundary>
  )
}

function SmsBroadcastReport() {
  const { workspaceId, broadcastId } = smsReportRoute.useParams()
  const broadcast = useSuspenseQuery(
    siteSmsBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  ).data
  return (
    <BroadcastReportView
      broadcast={broadcast}
      channel={broadcast.content.channel}
      stats={broadcast.stats}
      figures={useSmsFigures(broadcast.stats)}
      contentRefusals={broadcast.stats.contentRefusedCount}
      contentHeldAt={broadcast.contentHeldAt}
      tabs={[]}
      details={null}
      preview={
        <BroadcastPreviewButton mergeTags>
          <SmsMessage text={broadcast.content.text} />
        </BroadcastPreviewButton>
      }
    />
  )
}
