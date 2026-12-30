import { linkOptions } from '@tanstack/react-router'

import type {
  ConnectionResource,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../generated/site-orval/models.ts'
import { Route as providerRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/$providerId_/accounts/$accountId.tsx'
import { integrationConnectionLink } from '../../utils/dataSourceLink.ts'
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

// What says whether a Connection sends: its Provider, undefined for one the catalog does not list,
// and the senders of the Workspace, which only an unlisted one is judged by.
interface SendingFacts {
  provider: SiteProviderCatalogEntry | undefined
  senders: SiteIntegrationResource[]
}

// Whether a Connection is one that sends, and so is no Connection of the integrations. A Provider sends
// by what the catalog says of it, and one the catalog no longer lists by whether the Connection has a
// sender. The server's Notices follow the same rule (internal/domain/sending/stateless/connectionpage).
export function connectionSends(
  { id }: Pick<ConnectionResource, 'id'>,
  { provider, senders }: SendingFacts,
) {
  return provider ? provider.sends : senders.some((sender) => connectionIdOf(sender) === id)
}

// Where a Connection is looked after: an account that sends has a page among the Sending providers,
// any other among the integrations.
export function connectionPageLink(
  workspaceId: string,
  { id, providerId }: Pick<ConnectionResource, 'id' | 'providerId'>,
  facts: SendingFacts,
) {
  return connectionSends({ id }, facts)
    ? linkOptions({ to: accountRoute.to, params: { workspaceId, providerId, accountId: id } })
    : linkOptions(integrationConnectionLink(workspaceId, providerId, id))
}
