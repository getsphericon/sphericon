import { Badge, Modal, SimpleGrid, Stack, Title } from '@mantine/core'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { IntegrationChannel as zIntegrationChannel } from '../../generated/site-orval/forms.ts'
import type { IntegrationChannel } from '../../generated/site-orval/models.ts'
import {
  getSiteConnectionsCatalogSuspenseQueryOptions,
  getSiteConnectionsListSuspenseQueryOptions,
} from '../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useCloseDialog } from '../../hooks/useCloseDialog.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as channelRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers/new_.$channel.tsx'
import { Route as providerRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as newAccountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { ChoiceLink } from '../ChoiceTile.tsx'
import { MissingPermission } from '../MissingPermission.tsx'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { providerGroups, sendingChannels } from './providerGroups.ts'
import { SendingProviderLogo } from './ProviderHeader.tsx'
import { useUnsupportedMessage } from './UnsupportedMessage.tsx'

// The catalog of Providers to send through (ADR 0319), grouped by Channel: Email, SMS and
// Messengers, over their list at an address of its own (ADR 0348). A Provider the Workspace already
// uses carries a Connected badge and opens its page; a new one opens Add account. At the address of
// one Channel it shows that Channel alone.
export function ProviderCatalogModal({ channel }: { channel?: IntegrationChannel }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const close = useCloseDialog(listRoute.to)
  return (
    <Modal
      opened
      size="xl"
      onClose={close}
      title={t(($) => $.settings.sendingProviders.addProvider)}
    >
      {can(workspace, 'integrations:manage') ? (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.integrations.loadError)}
        >
          <Catalog
            workspaceId={workspaceId}
            channels={channel ? [channel] : zIntegrationChannel.options}
          />
        </QueryBoundary>
      ) : (
        <MissingPermission />
      )}
    </Modal>
  )
}

export function ChannelProviderCatalogModal() {
  const { channel } = channelRoute.useParams()
  // The route refuses any other name as a page not found.
  return <ProviderCatalogModal channel={zIntegrationChannel.parse(channel)} />
}

function Catalog({
  workspaceId,
  channels,
}: {
  workspaceId: string
  channels: readonly IntegrationChannel[]
}) {
  const { t } = useTranslation()
  const unsupportedMessage = useUnsupportedMessage()

  const [{ data: catalog }, { data: connections }, { data: senders }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteConnectionsListSuspenseQueryOptions(workspaceId),
      getSiteIntegrationsListSuspenseQueryOptions(workspaceId),
    ],
  })
  const connected = new Set(
    providerGroups(connections, catalog, senders)
      .filter((group) => group.accounts.length > 0 || group.senders.length > 0)
      .map((group) => group.providerId),
  )
  const titles: Record<IntegrationChannel, string> = {
    email: t(($) => $.settings.integrations.channels.email),
    sms: t(($) => $.settings.integrations.channels.sms),
    telegram: t(($) => $.settings.sendingProviders.messengers),
  }
  const sections = channels
    .map((channel) => ({
      channel,
      entries: catalog.filter((entry) => sendingChannels(entry).includes(channel)),
    }))
    .filter(({ entries }) => entries.length > 0)
  if (sections.length === 0) {
    return <Title order={3}>{t(($) => $.settings.sendingProviders.noAvailableProviders)}</Title>
  }
  return (
    <Stack>
      {sections.map(({ channel, entries }) => (
        <Stack key={channel} gap="xs">
          <Title order={3} size="h4">
            {titles[channel]}
          </Title>
          <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
            {entries.map((entry) => {
              const isConnected = connected.has(entry.providerId)
              const logo = <SendingProviderLogo provider={entry} workspaceId={workspaceId} />
              const common = {
                logo,
                name: entry.displayName,
                description:
                  entry.setup === 'unsupportedProvider'
                    ? unsupportedMessage(entry.unsupported, 'short')
                    : entry.description,
                badge: isConnected ? (
                  <Badge variant="light" color="teal" size="xs">
                    {t(($) => $.settings.sendingProviders.connected)}
                  </Badge>
                ) : undefined,
                params: { workspaceId, providerId: entry.providerId },
              }
              // A Built-in provider has no account to add: its page adds its senders.
              return isConnected || entry.builtIn ? (
                <ChoiceLink key={entry.providerId} {...common} to={providerRoute.to} />
              ) : (
                <ChoiceLink key={entry.providerId} {...common} to={newAccountRoute.to} />
              )
            })}
          </SimpleGrid>
        </Stack>
      ))}
    </Stack>
  )
}
