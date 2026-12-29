import { linkOptions } from '@tanstack/react-router'

import type {
  ConnectionResource,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../generated/site-orval/models.ts'
import { Route as adPlatformRoute } from '../../routes/workspaces/$workspaceId/settings/ad-platforms_/$connectionId.tsx'
import { Route as dataSourceRoute } from '../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/connections/$connectionId.tsx'
import { Route as providerRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { dataSourceKind } from '../../utils/dataSourceLink.ts'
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
// shown (ADR 0327). An account that sends nothing has it among the Data sources or the Ad platforms.
export function connectionPageLink(
  workspaceId: string,
  { id, providerId }: ConnectionResource,
  provider?: SiteProviderCatalogEntry,
) {
  if (provider?.sendingChannels.length === 0) {
    if (dataSourceKind(provider) === 'adapter') {
      return linkOptions({
        to: dataSourceRoute.to,
        params: { workspaceId, platform: providerId, connectionId: id },
      })
    }
    if (provider.adAudiences) {
      return linkOptions({ to: adPlatformRoute.to, params: { workspaceId, connectionId: id } })
    }
  }
  return linkOptions({ to: accountRoute.to, params: { workspaceId, providerId, accountId: id } })
}
