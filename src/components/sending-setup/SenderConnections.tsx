import { Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { siteConnectionsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { AnchorLink } from '../RouterLink.tsx'
import { CONNECTED_SENDER_CHANNEL, TYPED_SENDER_PROVIDERS } from './providerSetup.ts'
import type { ConnectTile } from './providerSetup.ts'

// The Connections to choose from for a sender, or the link that adds the first one.
export function SenderConnections({
  workspaceId,
  kind,
  children,
}: {
  workspaceId: string
  kind: ConnectTile
  children: (options: { value: string; label: string }[]) => ReactNode
}): ReactNode {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(siteConnectionsListOptions({ path: { workspaceId } }))
  const providers = TYPED_SENDER_PROVIDERS[kind]
  const options = data
    .filter((connection) => providers.includes(connection.providerId) && !connection.paused)
    .map((connection) => ({ value: connection.id, label: connection.name }))
  const connectLabels: Record<ConnectTile, string> = {
    connectedTelegram: t(($) => $.settings.connections.addTelegram),
  }

  return options.length > 0 ? (
    children(options)
  ) : (
    <Text>
      <AnchorLink
        to={sendingProvidersRoute.to}
        params={{ workspaceId }}
        search={{ setup: CONNECTED_SENDER_CHANNEL[kind] }}
      >
        {connectLabels[kind]}
      </AnchorLink>
    </Text>
  )
}
