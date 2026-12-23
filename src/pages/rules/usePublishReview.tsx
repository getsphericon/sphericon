import { useTranslation } from 'react-i18next'

import { getSiteRulesReviewQueryOptions } from '../../generated/site-orval/site-rules/site-rules.ts'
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
// person confirms, and Cancel runs nothing. The editor also holds the confirmation back while it may
// not publish (`blocked`) and places a refusal of the read on its form (`handleError`).
export function usePublishReview({
  blocked = false,
  handleError,
}: { blocked?: boolean; handleError?: (error: unknown) => boolean } = {}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, openAsync, reading, modal } = useReviewModal({
    title: (snapshot) =>
      snapshot.publicationDecision === 'resume'
        ? t(($) => $.rules.publishReview.resumeTitle)
        : t(($) => $.rules.publishReview.title),
    review: (request: PublishRequest) =>
      getSiteRulesReviewQueryOptions(workspaceId, request.ruleId),
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
    handleError,
    render: (request, snapshot, close) => (
      <PublishReview
        snapshot={snapshot}
        blocked={blocked}
        onCancel={close}
        onConfirm={() => {
          close()
          request.publish(snapshot.revision)
        }}
      />
    ),
  })
  return { review: open, reviewAsync: openAsync, reading, modal }
}
