import { useTranslation } from 'react-i18next'

import {
  siteAutomationsGetQueryKey,
  siteAutomationsReviewQueryKey,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationStepWarnings } from '../../generated/site/types.gen.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import type { Flow } from './definition.ts'
import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Automation, the lint's warnings of the email steps of the
// version it arms with the flow that names them (where the page has them; a list row does not, and
// the confirmation reads them), and the publish to run once confirmed.
interface PublishRequest {
  automationId: string
  checks?: { flow: Flow; warnings: AutomationStepWarnings[] }
  publish: () => void
}

// usePublishReview is the last look before Publish arms an Automation's saved version: every
// Publish asks first, with the review of its draft (ADR 0132) and the lint's warnings of its email
// steps (ADR 0188). Neither holds anything back: Publish runs once the person confirms, and
// Cancel runs nothing.
export function usePublishReview() {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, modal } = useReviewModal<PublishRequest>(
    t(($) => $.automations.publishReview.title),
    (request) => {
      const path = { workspaceId, id: request.automationId }
      // Without the page's checks the confirmation reads the Automation for them, afresh too.
      return request.checks
        ? [siteAutomationsReviewQueryKey({ path })]
        : [siteAutomationsReviewQueryKey({ path }), siteAutomationsGetQueryKey({ path })]
    },
    (request, close) => (
      <PublishReview
        automationId={request.automationId}
        {...(request.checks && { checks: request.checks })}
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
