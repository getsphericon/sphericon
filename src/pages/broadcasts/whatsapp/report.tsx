import { Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { WhatsAppMessage } from '../../../components/whatsapp/WhatsAppMessage.tsx'
import type { WhatsAppContent } from '../../../generated/site-orval/models.ts'
import { getSiteWhatsAppBroadcastsGetSuspenseQueryOptions } from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useSiteIntegrationsListWhatsAppTemplates } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { Route as whatsAppReportRoute } from '../../../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/report.tsx'
import { variantOf } from '../../../utils/broadcastVariant.ts'
import { shareOf } from '../../../utils/shareOf.ts'
import { BroadcastPreviewButton } from '../BroadcastPreview.tsx'
import { BroadcastReportView } from '../report.tsx'
import { useBroadcastSender } from '../useBroadcastSender.ts'
import { ReplaceTemplateModal } from './ReplaceTemplateModal.tsx'

// A WhatsApp Broadcast's report (ADR 0210), read through WhatsApp's endpoint: the figures every
// Channel reports and the sends its Sending window judged by one time zone.
export function WhatsAppBroadcastReportPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      <WhatsAppBroadcastReport />
    </QueryBoundary>
  )
}

function WhatsAppBroadcastReport() {
  const { t } = useTranslation()
  const { workspaceId, broadcastId } = whatsAppReportRoute.useParams()
  const broadcast = useSuspenseQuery(
    getSiteWhatsAppBroadcastsGetSuspenseQueryOptions(workspaceId, broadcastId),
  ).data
  const { content } = variantOf(broadcast)
  const { singleZoneCount, sentCount } = broadcast.stats
  const [replacing, replace] = useDisclosure(false)
  return (
    <>
      <BroadcastReportView
        broadcast={broadcast}
        onReplaceTemplate={replace.open}
        channel="whatsapp"
        stats={broadcast.stats}
        figures={{
          headlines: [],
          rows: {
            sending: [
              {
                label: t(($) => $.broadcasts.stats.singleZone),
                count: singleZoneCount,
                rate: shareOf(singleZoneCount, sentCount),
                base: 'sent',
              },
            ],
            delivery: [],
            engagement: [],
          },
        }}
        tabs={[]}
        details={null}
        preview={
          content ? (
            <BroadcastPreviewButton>
              <SentTemplate content={content} integrationId={broadcast.integrationId} />
            </BroadcastPreviewButton>
          ) : null
        }
      />
      <ReplaceTemplateModal broadcast={broadcast} opened={replacing} onClose={replace.close} />
    </>
  )
}

// The template as Meta has it now, or its name when Meta lists it no more.
function SentTemplate({
  content,
  integrationId,
}: {
  content: WhatsAppContent
  integrationId: string | null
}) {
  const { workspaceId } = whatsAppReportRoute.useParams()
  const sender = useBroadcastSender('whatsapp', integrationId)
  const templates = useSiteIntegrationsListWhatsAppTemplates(workspaceId, sender.selected?.id ?? '')
  const template = templates.data?.items.find(
    (item) => item.name === content.templateName && item.language === content.templateLanguage,
  )
  return template ? (
    <WhatsAppMessage template={template} />
  ) : (
    <Text size="sm">{`${content.templateName} (${content.templateLanguage})`}</Text>
  )
}
