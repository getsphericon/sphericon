import { useTranslation } from 'react-i18next'

import {
  siteAutomationsGetOptions,
  siteAutomationsReviewOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { PublishReview } from './PublishReview.tsx'
import { usePublishRefusal } from './usePublishRefusal.tsx'

// What a Publish asks to confirm: the Automation, and the publish to run once confirmed, at the
// revision the review was read on.
interface PublishRequest {
  automationId: string
  publish: (revision: number) => void
}

// usePublishReview is the last look before Publish arms an Automation's saved version: every
// Publish asks first, with the review of its draft (ADR 0132) and the lint's warnings of its email
// steps (ADR 0188), the Automation read afresh with the review, never the copy a page or a list holds:
// someone may have saved since it loaded (useReviewModal). The review refuses what the Publish would (ADR
// 0203), so its refusal is handled as the Publish's is (usePublishRefusal: a link to the setting
// that fixes it), else it is the status error toast. Neither holds anything back: Publish runs once the person confirms,
// and Cancel runs nothing.
export function usePublishReview() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, reading, modal } = useReviewModal({
    title: (snapshot) =>
      snapshot.publicationDecision === 'resume'
        ? t(($) => $.automations.publishReview.resumeTitle)
        : t(($) => $.automations.publishReview.title),
    review: (request: PublishRequest) =>
      siteAutomationsReviewOptions({ path: { workspaceId, automationId: request.automationId } }),
    also: async (request, read) =>
      await read(
        siteAutomationsGetOptions({ path: { workspaceId, automationId: request.automationId } }),
      ),
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
    handleError: usePublishRefusal(workspaceId),
    render: (request, snapshot, close) => (
      <PublishReview
        automationId={request.automationId}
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
