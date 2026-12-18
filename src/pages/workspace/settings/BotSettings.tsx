import { Badge, Button, DataList, Group, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { InboundModal } from '../../../components/sending-setup/InboundModal.tsx'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { ProviderLimitForm } from '../ProviderLimitModal.tsx'
import { ProviderLimitStatus } from '../ProviderLimitStatus.tsx'
import { useSenderActions } from '../useSenderActions.ts'
import { SendingAccountSection } from './SendingAccountSection.tsx'
import { Setting } from './Setting.tsx'

// The bot owns a single webhook. Its sender is managed here without a second account picker.
export function BotSettings({
  workspaceId,
  sender,
  canManage,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  const [viewing, webhook] = useDisclosure()
  const { makeDefault, isPending } = useSenderActions(workspaceId)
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
      <SendingAccountSection title={t(($) => $.kinds.webhook)}>
        <Group justify="space-between">
          <Text>
            {sender.enabled && sender.inbound?.adapter === 'telegram'
              ? t(($) => $.settings.sendingProviders.authorizationConfigured)
              : t(($) => $.settings.sendingProviders.account.hookInactive)}
          </Text>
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
    </>
  )
}
