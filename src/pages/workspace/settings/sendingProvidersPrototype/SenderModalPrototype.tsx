// PROTOTYPE (throwaway): /settings/sending-providers/$providerId/accounts/$accountId/senders/$senderId,
// a sender as its edit form in a modal over the account's page (ui.md: a row whose `open` shows
// its edit form): its status, today's sender form (address, name, settings), then the default and
// the Provider limit edited in place. No sender page. It saves for real (the worktree's database).
import { Divider, Modal, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'

import { QueryBoundary } from '../../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../../components/Skeletons.tsx'
import { siteIntegrationsGetOptions } from '../../../../generated/site/@tanstack/react-query.gen.ts'
import { Route as accountRoute } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { Route } from '../../../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId/senders/$senderId.tsx'
import { can } from '../../../../utils/permissions.ts'
import { workspaceOptions } from '../../../../utils/workspace.ts'
import { SenderTaskForm } from '../sender-credentials.tsx'
import { SenderHealth } from '../sending-sender.tsx'
import { SingleSenderSettings } from '../SingleSenderSettings.tsx'
import { senderAddress } from './model.ts'

export function SenderModalPrototype() {
  const { workspaceId, providerId, accountId, senderId } = Route.useParams()
  const { variant } = Route.useSearch()
  const navigate = Route.useNavigate()
  const close = () =>
    void navigate({
      to: accountRoute.to,
      params: { workspaceId, providerId, accountId },
      search: { variant },
    })
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle="Could not load">
      <SenderModal workspaceId={workspaceId} senderId={senderId} onClose={close} />
    </QueryBoundary>
  )
}

function SenderModal({
  workspaceId,
  senderId,
  onClose,
}: {
  workspaceId: string
  senderId: string
  onClose: () => void
}) {
  const { data: sender } = useSuspenseQuery(
    siteIntegrationsGetOptions({ path: { workspaceId, id: senderId } }),
  )
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const canManage = !sender.discardedAt && can(workspace, 'integrations:manage')
  return (
    <Modal opened onClose={onClose} size="lg" title={sender.name}>
      <Stack>
        <SenderHealth workspaceId={workspaceId} sender={sender} canManage={canManage} />
        <Text size="sm" c="dimmed">
          {senderAddress(sender)}
        </Text>
        {canManage && (sender.editableSettings ?? sender.attachmentSettings) && (
          <SenderTaskForm
            workspaceId={workspaceId}
            sender={sender}
            repair={false}
            close={onClose}
          />
        )}
        <Divider />
        <SingleSenderSettings workspaceId={workspaceId} sender={sender} canManage={canManage} />
      </Stack>
    </Modal>
  )
}
