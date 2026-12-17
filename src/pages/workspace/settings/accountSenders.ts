import type { SiteIntegrationResource } from '../../../generated/site/types.gen.ts'

// The senders that send through the account.
export function accountSenders(senders: SiteIntegrationResource[], connectionId: string) {
  return senders.filter(
    ({ config }) => 'connectionId' in config && config.connectionId === connectionId,
  )
}
