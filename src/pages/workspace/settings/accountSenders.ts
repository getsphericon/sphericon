import type { ConnectTile } from '../../../components/sending-setup/providerSetup.ts'
import {
  CONNECTED_SENDER_CHANNEL,
  genericSenderChannels,
  sendingProviderTile,
} from '../../../components/sending-setup/providerSetup.ts'
import type {
  IntegrationChannel,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'

// The senders that send through the account.
export function accountSenders(senders: SiteIntegrationResource[], connectionId: string) {
  return senders.filter(
    ({ config }) => 'connectionId' in config && config.connectionId === connectionId,
  )
}

// Whether the Workspace has a default sender on the Channel of this kind of Provider, which a new
// one offers to take over.
export function hasDefaultSender(senders: SiteIntegrationResource[], tile: ConnectTile) {
  return senders.some(
    (sender) => sender.channel === CONNECTED_SENDER_CHANNEL[tile] && sender.isDefault,
  )
}

// The Channels a sender can be added on to an account that has `senders`: the typed kind's, and the
// ones the Provider's use schemas add (GenericSenderForm), none once a Provider that takes one sender
// per account has it.
export function addableChannels(
  provider: SiteProviderCatalogEntry,
  senders: SiteIntegrationResource[],
): IntegrationChannel[] {
  if (provider.sendersPerAccount === 'one' && senders.length > 0) {
    return []
  }
  const tile = sendingProviderTile(provider)
  return [...(tile ? [CONNECTED_SENDER_CHANNEL[tile]] : []), ...genericSenderChannels(provider)]
}
