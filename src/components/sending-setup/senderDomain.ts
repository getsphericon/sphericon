import { queryOptions } from '@tanstack/react-query'

import { siteSendingDomainsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { IntegrationChannel, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { splitEmail } from '../../utils/emailAddress.ts'

const requiresSendingDomain: Record<IntegrationChannel, boolean> = {
  email: true,
  sms: false,
  telegram: false,
}

export function senderDomain(sender: SiteIntegrationResource) {
  return requiresSendingDomain[sender.channel] && sender.config.kind === 'generic'
    ? splitEmail(sender.config.address).domain.toLowerCase()
    : ''
}

export function senderDomainOptions(workspaceId: string, domain: string) {
  return queryOptions({
    ...siteSendingDomainsListOptions({ path: { workspaceId }, query: { domain } }),
    select: (page) => page.items[0] ?? null,
  })
}
