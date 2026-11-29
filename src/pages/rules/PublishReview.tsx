import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PublishConfirmation } from '../../components/PublishConfirmation.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { siteRulesReviewOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'

// PublishReview is what a Rule's Publish confirms: the review of its draft.
export function PublishReview({
  ruleId,
  onCancel,
  onConfirm,
}: {
  ruleId: string
  onCancel: () => void
  onConfirm: () => void
}) {
  const { t } = useTranslation()
  return (
    <PublishConfirmation
      consequence={t(($) => $.rules.publishReview.consequence)}
      review={<Review ruleId={ruleId} />}
      onCancel={onCancel}
      onConfirm={onConfirm}
    />
  )
}

// The review of the stored draft, read each time the confirmation opens: gcTime 0 drops it once
// the confirmation closes, so the next Publish never shows an earlier one.
function Review({ ruleId }: { ruleId: string }) {
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery({
    ...siteRulesReviewOptions({ path: { workspaceId, id: ruleId } }),
    gcTime: 0,
  })
  return <ReviewBlock authors={data.authors} hosts={data.hosts} />
}
