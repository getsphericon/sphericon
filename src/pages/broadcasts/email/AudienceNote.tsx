import { Skeleton } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { InlineHint } from '../../../components/InlineHint.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { getSiteWorkspacesGetVerifiedAddressRuleSuspenseQueryOptions } from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'

// What the audience leaves out besides who the Segment does not match: with the verified address
// rule on, unverified addresses too (ADR 0428). A rule that cannot be read is not taken for off.
export function AudienceNote({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<Skeleton height={20} />}
      errorTitle={t(($) => $.broadcasts.segmentNoteError)}
    >
      <AudienceRuleNote workspaceId={workspaceId} />
    </QueryBoundary>
  )
}

function AudienceRuleNote({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetVerifiedAddressRuleSuspenseQueryOptions(workspaceId),
  )
  return (
    <InlineHint>
      {data.requireVerifiedAddress
        ? t(($) => $.broadcasts.segmentNoteVerifiedOnly)
        : t(($) => $.broadcasts.segmentNote)}
    </InlineHint>
  )
}
