import { Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { siteConnectionsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationChannel } from '../../generated/site/types.gen.ts'
import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { AnchorLink } from '../RouterLink.tsx'

export function SenderConnections({
  workspaceId,
  accepts,
  provider,
  providers,
  children,
}: {
  workspaceId: string
  accepts?: (id: string) => boolean
  provider?: string
  providers?: readonly string[]
  children: (options: { value: string; label: string }[]) => ReactNode
}): ReactNode {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(siteConnectionsListOptions({ path: { workspaceId } }))
  const options = data
    .filter((connection) => {
      if (providers) {
        return providers.includes(connection.providerId) && !connection.paused
      }
      if (provider) {
        return connection.providerId === provider && !connection.paused
      }
      return accepts?.(connection.id)
    })
    .map((connection) => ({ value: connection.id, label: connection.name }))

  let setup: IntegrationChannel = 'sms'
  let connectLabel: string = t(($) => $.settings.connections.addVonage)
  if (providers) {
    setup = 'email'
    connectLabel = t(($) => $.settings.connections.addSmtp)
  }
  if (provider === 'telegram') {
    setup = 'telegram'
    connectLabel = t(($) => $.settings.connections.addTelegram)
  }
  if (provider === 'ses') {
    setup = 'email'
    connectLabel = t(($) => $.settings.connections.addSes)
  }

  return options.length > 0 ? (
    children(options)
  ) : (
    <Text>
      <AnchorLink to={sendingProvidersRoute.to} params={{ workspaceId }} search={{ setup }}>
        {connectLabel}
      </AnchorLink>
    </Text>
  )
}
