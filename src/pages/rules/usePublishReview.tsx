import { useTranslation } from 'react-i18next'

import { siteRulesReviewOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Rule, and the publish to run once confirmed, at the revision
// the review was read on.
interface PublishRequest {
  ruleId: string
  publish: (revision: number) => void
}

// usePublishReview is the last look before Publish arms a Rule's draft: every Publish asks first,
// with the review of the draft (ADR 0132), read afresh (useReviewModal). A draft changed since is
// refused, and the refusal is the status error toast. It holds nothing back: Publish runs once the
// person confirms, and Cancel runs nothing.
export function usePublishReview() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, reading, modal } = useReviewModal({
    title: (snapshot) =>
      snapshot.publicationDecision === 'resume'
        ? t(($) => $.rules.publishReview.resumeTitle)
        : t(($) => $.rules.publishReview.title),
    review: (request: PublishRequest) =>
      siteRulesReviewOptions({ path: { workspaceId, ruleId: request.ruleId } }),
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
    render: (request, snapshot, close) => (
      <PublishReview
        snapshot={snapshot}
        onCancel={close}
        onConfirm={() => {
          close()
          request.publish(snapshot.revision)
        }}
      />
    ),
  })
  return { review: open, reading, modal }
}
