import { Menu } from '@mantine/core'
import { IconAdjustments, IconMailCheck, IconPower, IconStar, IconTrash } from '@tabler/icons-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { RowActionsMenu } from '../../../components/RowActionsMenu.tsx'
import { hasTestSend } from '../../../components/sending-setup/senderSetup.ts'
import {
  siteIntegrationsTestSendMutation,
  siteIntegrationsUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { useNotify } from '../../../hooks/useNotify.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { AUDIT_TARGET_INTEGRATION } from '../../../utils/auditFilter.ts'
import { HistoryMenuItem } from '../AuditLogSection.tsx'
import { ProviderLimitModal } from '../ProviderLimitModal.tsx'
import { useSenderActions } from '../useSenderActions.ts'

// The actions of a sender's row, wherever senders are listed (an account's table, a Built-in
// provider's): its change history where the Audit log is offered, and, for who manages
// integrations, setting it as its Channel's default, a test send, its Provider limit, turning it on
// or off, and deleting it.
export function SenderRowActions({
  workspaceId,
  sender,
  canManage,
  historyOffered,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
  historyOffered: boolean
}) {
  const { t } = useTranslation()
  const notify = useNotify()
  const [limits, setLimits] = useState(false)
  const { makeDefault, deleteIntegration } = useSenderActions(workspaceId)
  const toggle = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    errorTitle: t(($) => $.settings.integrations.senderStatus.updateError),
  })
  const testSend = useResourceMutation({
    mutation: siteIntegrationsTestSendMutation(),
    errorTitle: t(($) => $.settings.sendingProviders.emailSetupDetails.testError),
    invalidate: false,
    onDone: ({ from, sender: sentBy }) => {
      notify({
        outcome: sentBy === 'system' ? 'warning' : 'success',
        title: t(($) => $.settings.sendingProviders.emailSetupDetails.testSender),
        message:
          sentBy === 'system'
            ? t(($) => $.settings.sendingProviders.emailSetupDetails.testSentSystem, { from })
            : t(($) => $.settings.sendingProviders.emailSetupDetails.testSent, { from }),
      })
    },
  })
  if (!canManage && !historyOffered) {
    return null
  }
  return (
    <>
      <RowActionsMenu>
        {historyOffered ? (
          <HistoryMenuItem
            workspaceId={workspaceId}
            targetType={AUDIT_TARGET_INTEGRATION}
            targetId={sender.id}
          />
        ) : null}
        {canManage && !sender.isDefault ? (
          <Menu.Item leftSection={<IconStar size={16} />} onClick={() => makeDefault(sender.id)}>
            {t(($) => $.settings.integrations.makeDefault)}
          </Menu.Item>
        ) : null}
        {canManage && hasTestSend(sender) ? (
          <Menu.Item
            leftSection={<IconMailCheck size={16} />}
            onClick={() => testSend.mutate({ path: { workspaceId, integrationId: sender.id } })}
          >
            {t(($) => $.settings.sendingProviders.emailSetupDetails.testSender)}
          </Menu.Item>
        ) : null}
        {canManage ? (
          <>
            <Menu.Item leftSection={<IconAdjustments size={16} />} onClick={() => setLimits(true)}>
              {t(($) => $.settings.integrations.providerLimit.edit)}
            </Menu.Item>
            <Menu.Item
              leftSection={<IconPower size={16} />}
              onClick={() =>
                toggle.mutate({
                  path: { workspaceId, integrationId: sender.id },
                  body: { enabled: !sender.enabled },
                })
              }
            >
              {sender.enabled
                ? t(($) => $.settings.integrations.senderStatus.disable)
                : t(($) => $.settings.integrations.senderStatus.enable)}
            </Menu.Item>
            <Menu.Item
              leftSection={<IconTrash size={16} />}
              onClick={() => deleteIntegration(sender.id, sender.name)}
            >
              {t(($) => $.actions.delete)}
            </Menu.Item>
          </>
        ) : null}
      </RowActionsMenu>
      <ProviderLimitModal
        workspaceId={workspaceId}
        integration={canManage && limits ? sender : null}
        onClose={() => setLimits(false)}
      />
    </>
  )
}
