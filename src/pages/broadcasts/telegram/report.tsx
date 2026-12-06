import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { TelegramPreview } from '../../../components/telegram/TelegramPreview.tsx'
import { siteTelegramBroadcastsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as telegramReportRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/report.tsx'
import { BroadcastPreviewButton } from '../BroadcastPreview.tsx'
import { BroadcastReportView } from '../report.tsx'

// A Telegram Broadcast's report (ADR 0210), read through Telegram's endpoint: its figures (no
// opens and no deliveries, which Telegram cannot tell) and its message as a preview.
export function TelegramBroadcastReportPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      <TelegramBroadcastReport />
    </QueryBoundary>
  )
}

// The preview renders its merge tags with sample values, so it has no line that says they show as
// written.
function TelegramBroadcastReport() {
  const { workspaceId, broadcastId } = telegramReportRoute.useParams()
  const broadcast = useSuspenseQuery(
    siteTelegramBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  ).data
  return (
    <BroadcastReportView
      broadcast={broadcast}
      preview={
        <BroadcastPreviewButton mergeTags={false}>
          <TelegramPreview content={broadcast.content} />
        </BroadcastPreviewButton>
      }
    />
  )
}
