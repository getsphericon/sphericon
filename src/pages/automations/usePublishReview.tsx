import { Modal } from '@mantine/core'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteAutomationsReviewQueryKey } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationStepWarnings } from '../../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import type { Flow } from './definition.ts'
import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Automation, the lint's warnings of the email steps of the
// version it arms with the flow that names them (where the page has them: a list row does not),
// and the publish to run once confirmed.
interface PublishRequest {
  automationId: string
  checks?: { flow: Flow; warnings: AutomationStepWarnings[] }
  publish: () => void
}

// usePublishReview is the last look before Publish arms an Automation's saved version: every
// Publish asks first, with the review of its draft (ADR 0132) and the lint's warnings of its email
// steps (ADR 0188). Neither holds anything back: Publish runs once the person confirms, and
// Cancel runs nothing. Each confirmation reads the review afresh: an earlier one is dropped as it
// opens. `modal` is placed once in the page, outside the row of buttons and menus.
export function usePublishReview() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { workspaceId } = workspaceRoute.useParams()
  const [pending, setPending] = useState<PublishRequest | null>(null)
  const review = (request: PublishRequest) => {
    queryClient.removeQueries({
      queryKey: siteAutomationsReviewQueryKey({ path: { workspaceId, id: request.automationId } }),
    })
    setPending(request)
  }
  const modal = (
    <Modal
      opened={pending !== null}
      onClose={() => setPending(null)}
      title={t(($) => $.automations.publishReview.title)}
    >
      {pending !== null && (
        <PublishReview
          automationId={pending.automationId}
          {...(pending.checks && { checks: pending.checks })}
          onCancel={() => setPending(null)}
          onConfirm={() => {
            setPending(null)
            pending.publish()
          }}
        />
      )}
    </Modal>
  )
  return { review, modal }
}
