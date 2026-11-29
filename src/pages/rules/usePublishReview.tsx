import { Modal } from '@mantine/core'
import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteRulesReviewQueryKey } from '../../generated/site/@tanstack/react-query.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Rule, and the publish to run once confirmed.
interface PublishRequest {
  ruleId: string
  publish: () => void
}

// usePublishReview is the last look before Publish arms a Rule's draft: every Publish asks first,
// with the review of the draft (ADR 0132). It holds nothing back: Publish runs once the person
// confirms, and Cancel runs nothing. Each confirmation reads the review afresh: an earlier one is
// dropped as it opens. `modal` is placed once in the page, outside the row of buttons and menus.
export function usePublishReview() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { workspaceId } = workspaceRoute.useParams()
  const [pending, setPending] = useState<PublishRequest | null>(null)
  const review = (request: PublishRequest) => {
    queryClient.removeQueries({
      queryKey: siteRulesReviewQueryKey({ path: { workspaceId, id: request.ruleId } }),
    })
    setPending(request)
  }
  const modal = (
    <Modal
      opened={pending !== null}
      onClose={() => setPending(null)}
      title={t(($) => $.rules.publishReview.title)}
    >
      {pending !== null && (
        <PublishReview
          ruleId={pending.ruleId}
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
