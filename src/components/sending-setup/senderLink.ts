import { linkOptions } from '@tanstack/react-router'

import type { ConnectionResource, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { Route as providerRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { connectionIdOf, senderProviderId } from './providerGroups.ts'

// Where a sender is looked after: the page of the account it sends through, or, for a Built-in
// provider's sender, which has no account, the Provider's page. A sender has no page of its own: its
// modal is opened from there (ADR 0319).
export function senderPageLink(
  workspaceId: string,
  sender: SiteIntegrationResource,
  connections: ConnectionResource[],
) {
  const providerId = senderProviderId(sender, connections) ?? sender.provider
  const accountId = connectionIdOf(sender)
  return accountId === undefined
    ? linkOptions({ to: providerRoute.to, params: { workspaceId, providerId } })
    : linkOptions({ to: accountRoute.to, params: { workspaceId, providerId, accountId } })
}
