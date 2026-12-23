import { useInfiniteQuery, useQuery } from '@tanstack/react-query'

import { siteSendingDomainsListQueryPageSizeMax } from '../../../generated/site-orval/forms.ts'
import {
  getSiteSendingDomainsListQueryOptions,
  getSiteSendingDomainsListInfiniteQueryOptions,
} from '../../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { splitEmail } from '../../../utils/emailAddress.ts'
import { nextPageParam } from '../../../utils/serverPage.ts'

export function useEmailSendingDomains(
  workspaceId: string,
  effectiveEmail: string,
  checkVerification: boolean,
) {
  const effectiveDomain = splitEmail(effectiveEmail.trim()).domain
  const checkFrom = checkVerification && effectiveDomain !== ''
  const fromDomain = useQuery({
    ...getSiteSendingDomainsListQueryOptions(workspaceId, { domain: effectiveDomain, pageSize: 1 }),
    enabled: checkFrom,
    retry: false,
  })
  const domains = useInfiniteQuery({
    ...getSiteSendingDomainsListInfiniteQueryOptions(workspaceId, {
      verified: true,
      pageSize: siteSendingDomainsListQueryPageSizeMax,
    }),
    initialPageParam: 1,
    getNextPageParam: nextPageParam,
    retry: false,
  })
  const verifiedDomains =
    domains.data?.pages.flatMap((page) => page.items.map((d) => d.domain)) ?? []
  const noDomain = checkVerification && domains.isSuccess && domains.data.pages[0]?.totalItems === 0
  const unverified = checkFrom && fromDomain.isSuccess && !fromDomain.data.items[0]?.verified
  return {
    domains,
    verifiedDomains,
    noDomain,
    unverified,
    effectiveDomain,
    checking: checkFrom && fromDomain.isPending,
    failed: checkFrom && fromDomain.isError,
  }
}
