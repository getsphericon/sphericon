import { useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import {
  siteAutomationsGetQueryKey,
  siteAutomationsReviewOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationStepWarnings } from '../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import type { Flow } from './definition.ts'
import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Automation, the lint's warnings of the email steps of the
// version it arms with the flow that names them (where the page has them; a list row does not, and
// the confirmation reads them), and the publish to run once confirmed, at the revision the review
// was read on.
interface PublishRequest {
  automationId: string
  checks?: { flow: Flow; warnings: AutomationStepWarnings[] }
  publish: (revision: number) => void
}

// usePublishReview is the last look before Publish arms an Automation's saved version: every
// Publish asks first, with the review of its draft (ADR 0132) and the lint's warnings of its email
// steps (ADR 0188). The review is read afresh before the confirmation opens, and Publish names the
// revision it was read on (ADR 0205), not the one the page read: a draft changed since is refused,
// and the refusal is the status error toast. Neither holds anything back: Publish runs once the
// person confirms, and Cancel runs nothing.
export function usePublishReview() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, modal } = useReviewModal<PublishRequest & { revision: number }>(
    t(($) => $.automations.publishReview.title),
    // The review was read just before; without the page's checks the confirmation reads the
    // Automation for them, afresh too.
    (request) =>
      request.checks
        ? []
        : [siteAutomationsGetQueryKey({ path: { workspaceId, id: request.automationId } })],
    (request, close) => (
      <PublishReview
        automationId={request.automationId}
        {...(request.checks && { checks: request.checks })}
        onCancel={close}
        onConfirm={() => {
          close()
          request.publish(request.revision)
        }}
      />
    ),
  )
  // A read, not a write: it stores nothing (useResourceMutation's `invalidate`).
  const read = useResourceMutation({
    mutation: {
      mutationFn: async (request: PublishRequest) => {
        const { revision } = await queryClient.query({
          ...siteAutomationsReviewOptions({ path: { workspaceId, id: request.automationId } }),
          staleTime: 0,
        })
        return { ...request, revision }
      },
    },
    invalidate: false,
    errorTitle: t(($) => $.alerts.automationStatusErrorTitle),
    onDone: open,
  })
  return { review: read.mutate, reading: read.isPending, modal }
}
