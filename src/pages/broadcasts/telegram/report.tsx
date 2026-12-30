import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { whileCounting } from '../../../components/results/whileCounting.ts'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { TelegramPreview } from '../../../components/telegram/TelegramPreview.tsx'
import { getSiteTelegramBroadcastsGetSuspenseQueryOptions } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { Route as telegramReportRoute } from '../../../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/report.tsx'
import type { ChannelFigures } from '../BroadcastFigures.tsx'
import { BroadcastPreviewButton } from '../BroadcastPreview.tsx'
import { BroadcastReportView } from '../report.tsx'
import { VariantMessages } from '../VariantMessages.tsx'

// Telegram adds no figure to those every Channel has: it gives only the acceptance of a message,
// and cannot tell an open or a delivery.
const TELEGRAM_FIGURES: ChannelFigures = {
  headlines: [],
  rows: { sending: [], delivery: [], engagement: [] },
}

// A Telegram Broadcast's report (ADR 0210), read through Telegram's endpoint: the figures every
// Channel has (no opens and no deliveries, which Telegram cannot tell; no tab or line of its own)
// and its message as a preview.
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
  const broadcast = useSuspenseQuery({
    ...getSiteTelegramBroadcastsGetSuspenseQueryOptions(workspaceId, broadcastId),
    refetchInterval: (query) => whileCounting(query.state.data?.stats.results),
  }).data
  return (
    <BroadcastReportView
      broadcast={broadcast}
      channel="telegram"
      stats={broadcast.stats}
      figures={TELEGRAM_FIGURES}
      tabs={[]}
      details={null}
      preview={
        <BroadcastPreviewButton>
          <VariantMessages
            variants={broadcast.variants}
            render={(variant) => <TelegramPreview content={variant} />}
          />
        </BroadcastPreviewButton>
      }
    />
  )
}
