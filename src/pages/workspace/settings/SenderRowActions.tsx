import { Menu } from '@mantine/core'
import { IconMailCheck, IconPower, IconStar, IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../components/Icon.tsx'
import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { hasTestSend } from '../../../components/sending-setup/senderSetup.ts'
import type { SiteIntegrationResource } from '../../../generated/site-orval/models.ts'
import {
  useSiteIntegrationsUpdate,
  useSiteIntegrationsTestSend,
} from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../../hooks/useNotify.ts'
import { AUDIT_TARGET_INTEGRATION } from '../../../utils/auditFilter.ts'
import { HistoryMenuItem } from '../AuditLogSection.tsx'
import { useSenderActions } from '../useSenderActions.ts'

// The actions of a sender's row, wherever senders are listed (an account's table, a Built-in
// provider's): its change history where the Audit log is offered, and, for who manages
// integrations, setting it as its Channel's default, a test send, turning it on
// or off, and deleting it.
export function SenderRowActions({
  workspaceId,
  sender,
  canManage,
  historyOffered,
  activationUnavailable = false,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
  historyOffered: boolean
  activationUnavailable?: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const notify = useNotify()
  const { makeDefault, deleteIntegration } = useSenderActions(workspaceId)
  const toggle = useSiteIntegrationsUpdate({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.integrations.senderStatus.updateError),
        ),
    },
  })
  const testSend = useSiteIntegrationsTestSend({
    mutation: {
      meta: { invalidates: false },
      onSuccess: ({ from, sender: sentBy }) => {
        notify({
          outcome: sentBy === 'system' ? 'warning' : 'success',
          title: t(($) => $.settings.sendingProviders.emailSetupDetails.testSender),
          message:
            sentBy === 'system'
              ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSentSystem, { from })
              : t(($) => $.settings.sendingProviders.emailSetupDetails.testSent, { from }),
        })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingProviders.emailSetupDetails.testError),
        ),
    },
  })
  if (!canManage && !historyOffered) {
    return null
  }
  return (
    <RowActionsMenu>
      {historyOffered ? (
        <HistoryMenuItem
          workspaceId={workspaceId}
          targetType={AUDIT_TARGET_INTEGRATION}
          targetId={sender.id}
        />
      ) : null}
      {canManage && !sender.isDefault ? (
        <Menu.Item leftSection={<Icon icon={IconStar} />} onClick={() => makeDefault(sender.id)}>
          {t(($) => $.settings.integrations.makeDefault)}
        </Menu.Item>
      ) : null}
      {canManage && hasTestSend(sender) ? (
        <Menu.Item
          leftSection={<Icon icon={IconMailCheck} />}
          onClick={() => testSend.mutate({ workspaceId, integrationId: sender.id })}
        >
          {t(($) => $.settings.sendingProviders.emailSetupDetails.testSender)}
        </Menu.Item>
      ) : null}
      {canManage ? (
        <>
          <Menu.Item
            leftSection={<Icon icon={IconPower} />}
            disabled={!sender.enabled && activationUnavailable}
            onClick={() =>
              toggle.mutate({
                workspaceId,
                integrationId: sender.id,
                data: { enabled: !sender.enabled },
              })
            }
          >
            {sender.enabled
              ? t(($) => $.settings.integrations.senderStatus.disable)
              : t(($) => $.settings.integrations.senderStatus.enable)}
          </Menu.Item>
          <Menu.Item
            leftSection={<Icon icon={IconTrash} />}
            onClick={() => deleteIntegration(sender.id, { typedName: sender.name })}
          >
            {t(($) => $.actions.delete)}
          </Menu.Item>
        </>
      ) : null}
    </RowActionsMenu>
  )
}
