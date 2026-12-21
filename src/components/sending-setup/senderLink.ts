import { linkOptions } from '@tanstack/react-router'

import type {
  ConnectionResource,
  SiteIntegrationResource,
} from '../../generated/site-orval/models.ts'
import { Route as providerRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { connectionIdOf } from './providerGroups.ts'

// Where a sender is looked after: the page of the account it sends through, or, for a Built-in
// provider's sender, which has no account, the Provider's page. A sender has no page of its own: its
// modal is opened from there (ADR 0319).
export function senderPageLink(workspaceId: string, sender: SiteIntegrationResource) {
  const providerId = sender.config.providerId
  const accountId = connectionIdOf(sender)
  return accountId === undefined
    ? linkOptions({ to: providerRoute.to, params: { workspaceId, providerId } })
    : linkOptions({ to: accountRoute.to, params: { workspaceId, providerId, accountId } })
}

// Where a Connection is looked after: its own page, where what its provider says of the account is
// shown (ADR 0327).
export function connectionPageLink(workspaceId: string, connection: ConnectionResource) {
  return linkOptions({
    to: accountRoute.to,
    params: { workspaceId, providerId: connection.providerId, accountId: connection.id },
  })
}
