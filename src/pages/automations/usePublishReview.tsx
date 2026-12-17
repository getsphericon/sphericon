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
// revision the review was read on. A page of the Automation holds it with the lint's warnings of its
// email steps; a list row holds no warnings (`fromList`), so the Automation is read with the review.
interface PublishRequest {
  automationId: string
  fromList?: boolean
  publish: (revision: number) => void
}

// usePublishReview is the last look before Publish arms an Automation's saved version: every
// Publish asks first, with the review of its draft (ADR 0132) and the lint's warnings of its email
// steps (ADR 0188), read afresh (useReviewModal). The review refuses what the Publish would (ADR
// 0203), so its refusal is handled as the Publish's is (usePublishRefusal: a link to the setting
// that fixes it), else it is the status error toast. Neither holds anything back: Publish runs once the person confirms,
// and Cancel runs nothing.
export function usePublishReview() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, reading, modal } = useReviewModal({
    title: t(($) => $.automations.publishReview.title),
    review: (request: PublishRequest) =>
      siteAutomationsReviewOptions({ path: { workspaceId, id: request.automationId } }),
    also: async (request, read) => {
      if (request.fromList) {
        await read(siteAutomationsGetOptions({ path: { workspaceId, id: request.automationId } }))
      }
    },
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
    handleError: usePublishRefusal(workspaceId),
    render: (request, revision, close) => (
      <PublishReview
        automationId={request.automationId}
        onCancel={close}
        onConfirm={() => {
          close()
          request.publish(revision)
        }}
      />
    ),
  })
  return { review: open, reading, modal }
}
