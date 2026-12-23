import { Divider, Modal, Stack, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { senderAddress } from '../../../components/sending-setup/providerGroups.ts'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { SiteIntegrationResource } from '../../../generated/site-orval/models.ts'
import { getSiteIntegrationsGetSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ProviderIssueStatus, ProviderIssuesModal } from '../ProviderIssues.tsx'
import { SenderEditForm } from './SenderEditForm.tsx'
import { SenderModalSettings } from './SenderModalSettings.tsx'

// A sender: a modal over its account's page, at an address of its own (ADR 0319). It shows the
// sender's status, its form, whether it is the default of its Channel and its Provider limit. A
// sender of another account, or one that is gone, is not found.
export function SenderModal() {
  const { t } = useTranslation()
  const { workspaceId, providerId, accountId, senderId } = Route.useParams()
  const navigate = Route.useNavigate()
  const close = () =>
    void navigate({ to: accountRoute.to, params: { workspaceId, providerId, accountId } })
  return (
    <QueryBoundary
      fallback={null}
      errorTitle={t(($) => $.settings.integrations.loadError)}
      renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
    >
      <SenderDetails
        key={senderId}
        workspaceId={workspaceId}
        accountId={accountId}
        senderId={senderId}
        onClose={close}
      />
    </QueryBoundary>
  )
}

function SenderDetails({
  workspaceId,
  accountId,
  senderId,
  onClose,
}: {
  workspaceId: string
  accountId: string
  senderId: string
  onClose: () => void
}) {
  const [{ data: sender }, { data: workspace }] = useSuspenseQueries({
    queries: [
      getSiteIntegrationsGetSuspenseQueryOptions(workspaceId, senderId),
      workspaceOptions(workspaceId),
    ],
  })
  const { t } = useTranslation()
  const { config } = sender
  if ('connectionId' in config && config.connectionId !== accountId) {
    return <NotFoundPage />
  }
  const canManage = !sender.discardedAt && can(workspace, 'integrations:manage')
  return (
    <Modal opened onClose={onClose} size="lg" title={sender.name}>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <Stack>
          <SenderHealth workspaceId={workspaceId} sender={sender} canManage={canManage} />
          <Text size="sm" c="dimmed">
            {senderAddress(sender)}
          </Text>
          {canManage && (sender.editableSettings ?? sender.attachmentSettings) && (
            <SenderEditForm workspaceId={workspaceId} sender={sender} close={onClose} />
          )}
          <Divider />
          <SenderModalSettings workspaceId={workspaceId} sender={sender} canManage={canManage} />
        </Stack>
      </QueryBoundary>
    </Modal>
  )
}

// The sender's one status: the first thing wrong with it, which opens the list of what is, or
// whether it is on.
function SenderHealth({
  workspaceId,
  sender,
  canManage,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  const [showIssues, issues] = useDisclosure()
  return (
    <>
      <ProviderIssueStatus
        workspaceId={workspaceId}
        record={sender}
        onOpen={issues.open}
        fallback={
          <StatusIndicator type={sender.enabled ? 'success' : 'stopped'}>
            {sender.enabled
              ? t(($) => $.settings.integrations.senderStatus.enabled)
              : t(($) => $.settings.integrations.senderStatus.disabled)}
          </StatusIndicator>
        }
      />
      {showIssues && (
        <ProviderIssuesModal
          workspaceId={workspaceId}
          record={sender}
          canManage={canManage}
          onClose={issues.close}
        />
      )}
    </>
  )
}
