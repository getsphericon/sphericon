import { Alert, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import {
  DeliveryNoticeStatus,
  InboundForm,
  SmsCallbackDetails,
} from '../../../components/sending-setup/InboundForm.tsx'
import { deliveryFeedback, isConnectedSms } from '../../../components/sending-setup/senderSetup.ts'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteIntegrationsGetOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as providersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/senders/$senderId_/delivery-notifications.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

export function DeliveryNotificationsPage() {
  const { workspaceId, senderId } = Route.useParams()
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
    >
      <DeliveryNotifications key={senderId} workspaceId={workspaceId} senderId={senderId} />
    </QueryBoundary>
  )
}

function DeliveryNotifications({
  workspaceId,
  senderId,
}: {
  workspaceId: string
  senderId: string
}) {
  const { t } = useTranslation()
  const navigate = Route.useNavigate()
  const { data: sender } = useSuspenseQuery(
    siteIntegrationsGetOptions({ path: { workspaceId, id: senderId } }),
  )
  const params = { workspaceId }
  const close = () => void navigate({ to: providersRoute.to, params, replace: true })
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.integrations.inbound.title, { name: sender.name })}
    >
      {(workspace) => {
        const canManage = can(workspace, 'integrations:manage') && !sender.discardedAt
        const feedback = deliveryFeedback(sender)
        const configurable = sender.inbound !== null || sender.inboundAdapters.length > 0
        let details = (
          <>
            {!canManage && !sender.discardedAt && (
              <Alert>{t(($) => $.settings.sendingProviders.setup.noticesPermission)}</Alert>
            )}
            {feedback?.warning === 'noAdapter' && (
              <Alert>{t(($) => $.settings.integrations.feedback.noAdapterBody)}</Alert>
            )}
            {sender.channel !== 'telegram' && (
              <DeliveryNoticeStatus lastReceivedAt={sender.lastDeliveryNoticeAt} />
            )}
          </>
        )
        if (canManage && isConnectedSms(sender)) {
          details = <SmsCallbackDetails workspaceId={workspaceId} sender={sender} />
        } else if (canManage && configurable) {
          details = <InboundForm workspaceId={workspaceId} id={senderId} onClose={close} />
        }
        return (
          <Stack>
            {details}
            <ButtonLink
              to={providersRoute.to}
              params={params}
              variant="default"
              w="fit-content"
              replace
            >
              {t(($) => $.actions.close)}
            </ButtonLink>
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}
