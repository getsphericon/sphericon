import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ReviewBlock } from '../../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../../components/ReviewConfirmation.tsx'
import { getSiteBroadcastSeriesReviewQueryOptions } from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { useReviewModal } from '../../../hooks/useReviewModal.tsx'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import {
  offersPublication,
  publicationLabel,
  publicationUnavailable,
} from '../../../utils/publicationDecision.ts'

// What a Publish asks to confirm: the series, and the publish to run once confirmed, at the revision
// the review was read on.
interface PublishRequest {
  broadcastSeriesId: string
  publish: (revision: number) => void
}

// usePublishSeriesReview is the last look before Publish arms a series (ADR 0132): every issue after
// it is sent by itself. It is read afresh, with the Recipients an issue would take now. The hosts are
// those of the message alone, for the feed's links are not known before an issue, and it says so. The
// editor also holds the confirmation back while it may not publish (`blocked`) and places a refusal
// of the read on its form (`handleError`).
export function usePublishSeriesReview({
  blocked = false,
  handleError,
}: { blocked?: boolean; handleError?: (error: unknown) => boolean } = {}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { open, openAsync, reading, modal } = useReviewModal({
    title: (review) =>
      review.publicationDecision === 'resume'
        ? t(($) => $.broadcastSeries.publishReview.resumeTitle)
        : t(($) => $.broadcastSeries.publishReview.title),
    review: (request: PublishRequest) =>
      getSiteBroadcastSeriesReviewQueryOptions(workspaceId, request.broadcastSeriesId),
    errorTitle: t(($) => $.alerts.broadcastSeriesStatusErrorTitle),
    handleError,
    render: (request, review, close) => (
      <ReviewConfirmation
        consequence={
          publicationUnavailable(t, review.publicationDecision) ??
          t(($) => $.broadcastSeries.publishReview.consequence)
        }
        summary={
          <Text>
            {t(($) => $.broadcastSeries.publishReview.recipients, { count: review.recipients })}
          </Text>
        }
        review={<ReviewBlock authors={review.authors} hosts={review.hosts} />}
        confirmLabel={publicationLabel(t, review.publicationDecision)}
        confirmDisabled={blocked || !offersPublication(review.publicationDecision)}
        onCancel={close}
        onConfirm={() => {
          close()
          request.publish(review.revision)
        }}
      >
        <Text size="sm" c="dimmed">
          {t(($) => $.broadcastSeries.publishReview.feedHosts)}
        </Text>
      </ReviewConfirmation>
    ),
  })
  return { review: open, reviewAsync: openAsync, reading, modal }
}
