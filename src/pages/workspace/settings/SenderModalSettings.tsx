import { Badge, Button, DataList, Group, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { SmsCallbackDetails } from '../../../components/sending-setup/InboundForm.tsx'
import { senderPageLink } from '../../../components/sending-setup/senderLink.ts'
import { useProviderCatalogEntry } from '../../../components/sending-setup/useProviderName.ts'
import { SettingItem } from '../../../components/Setting.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type {
  IntegrationChannel,
  SiteIntegrationResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsGetSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useSenderActions } from '../useSenderActions.ts'
import { ProviderLimitValue } from './ConnectionLimit.tsx'
import { SenderHookControls } from './SenderHookControls.tsx'

// The Provider limit a sender is held to is its Connection's (ADR 0327): shown here read-only, with
// the link to where it is changed.
function ConnectionLimitSetting({
  workspaceId,
  sender,
  connectionId,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  connectionId: string
}) {
  const { t } = useTranslation()
  const { data: connection } = useSuspenseQuery(
    getSiteConnectionsGetSuspenseQueryOptions(workspaceId, connectionId),
  )
  return (
    <SettingItem label={t(($) => $.settings.connections.limit.title)}>
      <ProviderLimitValue connection={connection} />
      <Text size="xs" c="dimmed">
        {t(($) => $.settings.connections.limit.sharedBy)}{' '}
        <AnchorLink {...senderPageLink(workspaceId, sender)} size="xs">
          {t(($) => $.settings.connections.limit.changeOnConnection, {
            name: connection.name,
          })}
        </AnchorLink>
      </Text>
    </SettingItem>
  )
}

// What a sender's modal says of its Channel, null for a Channel with nothing to say.
const CHANNEL_NOTES: Record<IntegrationChannel, ((t: TFunction) => string) | null> = {
  email: null,
  sms: null,
  telegram: null,
  whatsapp: (t) => t(($) => $.settings.integrations.whatsappContactBook),
}

// What a sender's modal sets besides its form: whether it is the default of its Channel, and, read
// only, the Provider limit of its Connection (docs/standards/ui.md, "Settings").
export function SenderModalSettings({
  workspaceId,
  sender,
  canManage,
}: {
  workspaceId: string
  sender: SiteIntegrationResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  const provider = useProviderCatalogEntry(workspaceId, sender.provider)
  const { makeDefault, isPending } = useSenderActions(workspaceId)
  const connectionId = sender.config.connectionId
  const note = CHANNEL_NOTES[sender.channel]
  return (
    <>
      <Group>
        {sender.isDefault && <Badge>{t(($) => $.settings.integrations.default)}</Badge>}
        {!sender.isDefault && canManage && (
          <Button variant="default" loading={isPending} onClick={() => makeDefault(sender.id)}>
            {t(($) => $.settings.integrations.makeDefault)}
          </Button>
        )}
      </Group>
      {connectionId === undefined ? null : (
        <DataList>
          {sender.throughputPerSecond === null ? null : (
            <SettingItem label={t(($) => $.settings.integrations.throughput.title)}>
              <Text size="sm">
                {t(($) => $.settings.integrations.throughput.perSecond, {
                  count: sender.throughputPerSecond,
                })}
              </Text>
            </SettingItem>
          )}
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.integrations.loadError)}
          >
            <ConnectionLimitSetting
              workspaceId={workspaceId}
              sender={sender}
              connectionId={connectionId}
            />
          </QueryBoundary>
        </DataList>
      )}
      {note && (
        <Text size="sm" c="dimmed">
          {note(t)}
        </Text>
      )}
      {canManage && sender.config.accountCallback && (
        <SmsCallbackDetails workspaceId={workspaceId} sender={sender} />
      )}
      {canManage && provider?.capabilities.includes('hookSetup') && (
        <SenderHookControls workspaceId={workspaceId} sender={sender} />
      )}
    </>
  )
}
