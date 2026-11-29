import { useTranslation } from 'react-i18next'

import { siteRulesReviewQueryKey } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Rule, and the publish to run once confirmed.
interface PublishRequest {
  ruleId: string
  publish: () => void
}

// usePublishReview is the last look before Publish arms a Rule's draft: every Publish asks first,
// with the review of the draft (ADR 0132). It holds nothing back: Publish runs once the person
// confirms, and Cancel runs nothing.
export function usePublishReview() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, modal } = useReviewModal<PublishRequest>(
    t(($) => $.rules.publishReview.title),
    (request) => [siteRulesReviewQueryKey({ path: { workspaceId, id: request.ruleId } })],
    (request, close) => (
      <PublishReview
        ruleId={request.ruleId}
        onCancel={close}
        onConfirm={() => {
          close()
          request.publish()
        }}
      />
    ),
  )
  return { review: open, modal }
}
