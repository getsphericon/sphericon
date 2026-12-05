import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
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
    <ReviewConfirmation
      consequence={t(($) => $.rules.publishReview.consequence)}
      review={<Review ruleId={ruleId} />}
      confirmLabel={t(($) => $.draft.publish)}
      onCancel={onCancel}
      onConfirm={onConfirm}
    />
  )
}

// The review of the stored draft, read afresh just before the confirmation opens.
function Review({ ruleId }: { ruleId: string }) {
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(siteRulesReviewOptions({ path: { workspaceId, id: ruleId } }))
  return <ReviewBlock authors={data.authors} hosts={data.hosts} />
}
