import { senderCapability } from '../../../components/sending-setup/providerSetup.ts'
import type {
  ConnectionCheck,
  ConnectionResource,
  SiteIntegrationResource,
} from '../../../generated/site-orval/models.ts'
import { capabilityUnavailable } from './connection/useAccountAccess.ts'

// The senders that send through the account.
export function accountSenders(senders: SiteIntegrationResource[], connectionId: string) {
  return senders.filter(
    ({ config }) => 'connectionId' in config && config.connectionId === connectionId,
  )
}

// The Channels the account's page and Add sender offer: the ones the server says it takes a sender on
// now (ADR 0305), less the ones the live check found unavailable.
export function offeredSenderChannels(
  { senderChannels }: Pick<ConnectionResource, 'senderChannels'>,
  report: ConnectionCheck | undefined,
) {
  return senderChannels.filter(
    (channel) => !capabilityUnavailable(report, senderCapability(channel)),
  )
}
