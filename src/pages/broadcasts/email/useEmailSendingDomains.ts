import { useInfiniteQuery, useQuery } from '@tanstack/react-query'

import {
  siteSendingDomainsListInfiniteOptions,
  siteSendingDomainsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteSendingDomainsListQuery } from '../../../generated/site/zod.gen.ts'
import { maxPageSize } from '../../../utils/bounds.ts'
import { splitEmail } from '../../../utils/emailAddress.ts'

export function useEmailSendingDomains(
  workspaceId: string,
  effectiveEmail: string,
  checkVerification: boolean,
) {
  const effectiveDomain = splitEmail(effectiveEmail.trim()).domain
  const checkFrom = checkVerification && effectiveDomain !== ''
  const fromDomain = useQuery({
    ...siteSendingDomainsListOptions({
      path: { workspaceId },
      query: { domain: effectiveDomain, pageSize: 1 },
    }),
    enabled: checkFrom,
    retry: false,
  })
  const domains = useInfiniteQuery({
    ...siteSendingDomainsListInfiniteOptions({
      path: { workspaceId },
      query: { verified: true, pageSize: maxPageSize(zSiteSendingDomainsListQuery) },
    }),
    initialPageParam: 1,
    getNextPageParam: (page) => (page.page < page.totalPages ? page.page + 1 : undefined),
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
