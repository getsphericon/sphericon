import {
  genericSenderChannels,
  senderCapability,
} from '../../../components/sending-setup/providerSetup.ts'
import type {
  ConnectionCheck,
  IntegrationChannel,
  SiteIntegrationResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import { capabilityUnavailable } from './useAccountAccess.ts'

// The senders that send through the account.
export function accountSenders(senders: SiteIntegrationResource[], connectionId: string) {
  return senders.filter(
    ({ config }) => 'connectionId' in config && config.connectionId === connectionId,
  )
}

// The Channels a sender can be added on to an account that has `senders`: the ones the Provider's
// use schemas add (GenericSenderForm), none once a Provider that takes one sender per account has it.
export function addableChannels(
  provider: SiteProviderCatalogEntry,
  senders: SiteIntegrationResource[],
  report?: ConnectionCheck,
): IntegrationChannel[] {
  if (provider.sendersPerAccount === 'one' && senders.length > 0) {
    return []
  }
  return genericSenderChannels(provider).filter(
    (channel) => !capabilityUnavailable(report, senderCapability(channel)),
  )
}
