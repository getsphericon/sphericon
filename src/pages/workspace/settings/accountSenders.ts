import type { ConnectTile } from '../../../components/sending-setup/providerSetup.ts'
import { CONNECTED_SENDER_CHANNEL } from '../../../components/sending-setup/providerSetup.ts'
import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'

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
