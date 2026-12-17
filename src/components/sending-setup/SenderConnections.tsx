import { Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { siteConnectionsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { AnchorLink } from '../RouterLink.tsx'
import { CONNECTED_SENDER_CHANNEL } from './providerSetup.ts'
import type { ConnectTile, SetupField } from './providerSetup.ts'

// The Providers whose Connections a sender of each kind takes. An SMS sender takes the Connection of
// any Provider that describes its senders, a paused one too; the other kinds leave paused ones out.
const PROVIDERS: Record<ConnectTile, readonly string[] | null> = {
  connectedSes: ['ses'],
  connectedSmtp: ['smtp', 'mailgun', 'postmark'],
  connectedSms: null,
  connectedTelegram: ['telegram'],
}

// The Connections to choose from for a sender, or the link that adds the first one.
export function SenderConnections({
  workspaceId,
  kind,
  smsFieldsFor,
  children,
}: {
  workspaceId: string
  kind: ConnectTile
  smsFieldsFor: ((connectionId: string) => Record<string, SetupField> | undefined) | undefined
  children: (options: { value: string; label: string }[]) => ReactNode
}): ReactNode {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(siteConnectionsListOptions({ path: { workspaceId } }))
  const providers = PROVIDERS[kind]
  const options = data
    .filter((connection) =>
      providers
        ? providers.includes(connection.providerId) && !connection.paused
        : smsFieldsFor?.(connection.id),
    )
    .map((connection) => ({ value: connection.id, label: connection.name }))
  const connectLabels: Record<ConnectTile, string> = {
    connectedSes: t(($) => $.settings.connections.addSes),
    connectedSmtp: t(($) => $.settings.connections.addSmtp),
    connectedSms: t(($) => $.settings.connections.addVonage),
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
