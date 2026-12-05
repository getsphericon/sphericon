import { useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { siteRulesReviewOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useReviewModal } from '../../hooks/useReviewModal.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { PublishReview } from './PublishReview.tsx'

// What a Publish asks to confirm: the Rule, and the publish to run once confirmed, at the revision
// the review was read on.
interface PublishRequest {
  ruleId: string
  publish: (revision: number) => void
}

// The confirmation opens on the review read just before it, so it drops no earlier read of its own.
function readBefore() {
  return []
}

// usePublishReview is the last look before Publish arms a Rule's draft: every Publish asks first,
// with the review of the draft (ADR 0132). The review is read afresh before the confirmation opens,
// and Publish names the revision it was read on (ADR 0205), not the one the page read: a draft
// changed since is refused, and the refusal is the status error toast. It holds nothing back:
// Publish runs once the person confirms, and Cancel runs nothing.
export function usePublishReview() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, modal } = useReviewModal<PublishRequest & { revision: number }>(
    t(($) => $.rules.publishReview.title),
    readBefore,
    (request, close) => (
      <PublishReview
        ruleId={request.ruleId}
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
          ...siteRulesReviewOptions({ path: { workspaceId, id: request.ruleId } }),
          staleTime: 0,
        })
        return { ...request, revision }
      },
    },
    invalidate: false,
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
    onDone: open,
  })
  return { review: read.mutate, reading: read.isPending, modal }
}
