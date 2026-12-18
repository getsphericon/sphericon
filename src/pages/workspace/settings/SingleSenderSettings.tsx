import { Badge, Button, DataList, Group, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { InboundModal } from '../../../components/sending-setup/InboundModal.tsx'
import type {
  ConnectionHookState,
  SiteIntegrationResource,
} from '../../../generated/site/types.gen.ts'
import { ProviderLimitForm } from '../ProviderLimitModal.tsx'
import { ProviderLimitStatus } from '../ProviderLimitStatus.tsx'
import { useSenderActions } from '../useSenderActions.ts'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import { Setting } from './Setting.tsx'

export function SingleSenderSettings({
  workspaceId,
  sender,
  canManage,
  hookState,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
  hookState?: ConnectionHookState | undefined
}) {
  const { t } = useTranslation()
  const [viewing, webhook] = useDisclosure()
  const { makeDefault, isPending } = useSenderActions(workspaceId)
  const bot = sender.channel === 'telegram'
  let status: string = t(($) => $.settings.sendingProviders.account.hookUnknown)
  if (!sender.enabled) {
    status = t(($) => $.settings.sendingProviders.account.hookInactive)
  } else if (hookState === 'verified') {
    status = t(($) => $.settings.sendingProviders.account.hookVerified)
  } else if (hookState === 'setupRequired') {
    status = t(($) => $.settings.sendingProviders.account.hookMismatch)
  }
  return (
    <>
      <SendingAccountSection title={t(($) => $.settings.sendingProviders.account.sendingSettings)}>
        <Group>
          {sender.isDefault && <Badge>{t(($) => $.settings.integrations.default)}</Badge>}
          {!sender.isDefault && canManage && (
            <Button variant="default" loading={isPending} onClick={() => makeDefault(sender.id)}>
              {t(($) => $.settings.integrations.makeDefault)}
            </Button>
          )}
        </Group>
        <DataList>
          <Setting
            label={t(($) => $.settings.integrations.providerLimit.title)}
            value={<ProviderLimitStatus status={sender.providerLimit} />}
            editLabel={canManage ? t(($) => $.settings.integrations.providerLimit.edit) : undefined}
            errorTitle={t(($) => $.settings.integrations.loadError)}
            renderForm={(close) => (
              <ProviderLimitForm workspaceId={workspaceId} id={sender.id} onClose={close} />
            )}
          />
        </DataList>
      </SendingAccountSection>
      {(bot || canManage) && (
        <SendingAccountSection title={t(($) => $.kinds.webhook)}>
          <Group justify="space-between">
            {bot && <Text c={hookState === 'setupRequired' ? 'orange' : 'inherit'}>{status}</Text>}
            {canManage && (
              <Button variant="default" onClick={webhook.open}>
                {t(($) => $.settings.sendingProviders.account.viewWebhook)}
              </Button>
            )}
          </Group>
          <InboundModal
            workspaceId={workspaceId}
            integration={viewing && canManage ? sender : null}
            onClose={webhook.close}
          />
        </SendingAccountSection>
      )}
    </>
  )
}
