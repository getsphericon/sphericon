import { Badge, Button, Group, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { InboundModal } from '../../../components/sending-setup/InboundModal.tsx'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'
import { ProviderLimitModal } from '../ProviderLimitModal.tsx'
import { ProviderLimitStatus } from '../ProviderLimitStatus.tsx'
import { useMakeDefault } from '../useMakeDefault.ts'
import { SendingAccountSection } from './SendingAccountSection.tsx'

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
  const [editing, limits] = useDisclosure()
  const [viewing, webhook] = useDisclosure()
  const promote = useMakeDefault()
  return (
    <>
      <SendingAccountSection title={t(($) => $.settings.sendingProviders.account.sendingSettings)}>
        <Group>
          {sender.isDefault && <Badge>{t(($) => $.settings.integrations.default)}</Badge>}
          {!sender.isDefault && canManage && (
            <Button
              variant="default"
              loading={promote.isPending}
              onClick={() =>
                promote.mutate({
                  path: { workspaceId, id: sender.id },
                  body: { isDefault: true },
                })
              }
            >
              {t(($) => $.settings.integrations.makeDefault)}
            </Button>
          )}
        </Group>
        <Group justify="space-between">
          <ProviderLimitStatus status={sender.providerLimit} />
          {canManage && (
            <Button variant="default" onClick={limits.open}>
              {t(($) => $.settings.integrations.providerLimit.edit)}
            </Button>
          )}
        </Group>
        <ProviderLimitModal
          workspaceId={workspaceId}
          integration={editing && canManage ? sender : null}
          onClose={limits.close}
        />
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
