import { queryOptions } from '@tanstack/react-query'

import { siteSendingDomainsList } from '../../generated/site/sdk.gen.ts'
import type {
  IntegrationChannel,
  SendingDomainResource,
  SiteIntegrationResource,
} from '../../generated/site/types.gen.ts'
import { splitEmail } from '../../utils/emailAddress.ts'

const requiresSendingDomain: Record<IntegrationChannel, boolean> = {
  email: true,
  sms: false,
  telegram: false,
}

export function senderDomain(sender: SiteIntegrationResource) {
  return requiresSendingDomain[sender.channel] && 'from' in sender.config
    ? splitEmail(sender.config.from).domain.toLowerCase()
    : ''
}

// Domains search matches substrings. The send gate requires an exact match, which can be on a
// later page if the Workspace also has subdomains.
async function findSenderDomain(
  options: { workspaceId: string; domain: string; signal: AbortSignal },
  page = 1,
): Promise<SendingDomainResource | null> {
  const { workspaceId, domain, signal } = options
  const { data } = await siteSendingDomainsList({
    path: { workspaceId },
    query: { search: domain, page },
    signal,
    throwOnError: true,
  })
  const match = data.items.find((record) => record.domain === domain)
  if (match || page >= data.totalPages) {
    return match ?? null
  }
  return findSenderDomain(options, page + 1)
}

export function senderDomainOptions(workspaceId: string, domain: string) {
  return queryOptions({
    queryKey: ['sender-domain', workspaceId, domain],
    staleTime: 0,
    queryFn: async ({ signal }) => findSenderDomain({ workspaceId, domain, signal }),
  })
}
