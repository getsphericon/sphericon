import { queryOptions } from '@tanstack/react-query'

import type {
  IntegrationChannel,
  SiteIntegrationResource,
} from '../../generated/site-orval/models.ts'
import { getSiteSendingDomainsListSuspenseQueryOptions } from '../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { splitEmail } from '../../utils/emailAddress.ts'

const requiresSendingDomain: Record<IntegrationChannel, boolean> = {
  email: true,
  sms: false,
  telegram: false,
  whatsapp: false,
}

export function senderDomain(sender: SiteIntegrationResource) {
  return requiresSendingDomain[sender.channel]
    ? splitEmail(sender.config.address).domain.toLowerCase()
    : ''
}

export function senderDomainOptions(workspaceId: string, domain: string) {
  return queryOptions({
    ...getSiteSendingDomainsListSuspenseQueryOptions(workspaceId, { domain }),
    select: (page) => page.items[0] ?? null,
  })
}
