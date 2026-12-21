import { useTranslation } from 'react-i18next'

import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import type { SiteRuleDraftReview } from '../../generated/site-orval/models.ts'
import {
  offersPublication,
  publicationLabel,
  publicationUnavailable,
} from '../../utils/publicationDecision.ts'

// PublishReview is what a Rule's Publish confirms: the review of its draft.
export function PublishReview({
  snapshot,
  blocked = false,
  onCancel,
  onConfirm,
}: {
  snapshot: SiteRuleDraftReview
  blocked?: boolean
  onCancel: () => void
  onConfirm: () => void
}) {
  const { t } = useTranslation()
  const decision = snapshot.publicationDecision
  return (
    <ReviewConfirmation
      consequence={
        publicationUnavailable(t, decision) ??
        (decision === 'resume'
          ? t(($) => $.rules.publishReview.resumeConsequence)
          : t(($) => $.rules.publishReview.consequence))
      }
      review={<ReviewBlock authors={snapshot.authors} hosts={snapshot.hosts} />}
      confirmLabel={publicationLabel(t, decision)}
      confirmDisabled={blocked || !offersPublication(decision)}
      onCancel={onCancel}
      onConfirm={onConfirm}
    />
  )
}
