import { Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../components/RouterLink.tsx'
import { siteConnectionsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as connectionsRoute } from '../../routes/workspaces/$workspaceId/settings/connections.tsx'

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

  let connectLabel: string = t(($) => $.settings.connections.addVonage)
  if (providers) {
    connectLabel = t(($) => $.settings.connections.addSmtp)
  }
  if (provider === 'telegram') {
    connectLabel = t(($) => $.settings.connections.addTelegram)
  }
  if (provider === 'ses') {
    connectLabel = t(($) => $.settings.connections.addSes)
  }

  return options.length > 0 ? (
    children(options)
  ) : (
    <Text>
      <AnchorLink to={connectionsRoute.to} params={{ workspaceId }}>
        {connectLabel}
      </AnchorLink>
    </Text>
  )
}
