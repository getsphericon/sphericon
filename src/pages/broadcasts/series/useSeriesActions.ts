import { useTranslation } from 'react-i18next'

import {
  useSiteBroadcastSeriesArchive,
  useSiteBroadcastSeriesDeactivate,
  useSiteBroadcastSeriesPublish,
  useSiteBroadcastSeriesUnarchive,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

// Publish, Deactivate, Archive and Restore of a series, from its list row or its page. Publish runs
// once its review is confirmed (usePublishSeriesReview). Deactivate asks first: an occurrence that
// comes meanwhile is not made up for. Archive is undone by Restore, so it asks
// nothing.
export function useSeriesActions(workspaceId: string) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const feedback = useMutationFeedback()
  const onError = (error: unknown) =>
    feedback.error(
      error,
      t(($) => $.alerts.broadcastSeriesStatusErrorTitle),
    )
  const publish = useSiteBroadcastSeriesPublish({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesPublished)),
      onError,
    },
  })
  const deactivate = useSiteBroadcastSeriesDeactivate({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesDeactivated)),
      onError,
    },
  })
  const archive = useSiteBroadcastSeriesArchive({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesArchived)),
      onError,
    },
  })
  const restore = useSiteBroadcastSeriesUnarchive({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesRestored)),
      onError,
    },
  })
  return {
    pending: deactivate.isPending || archive.isPending || restore.isPending,
    publishing: publish.isPending,
    publish: (id: string, revision: number) =>
      publish.mutate({ workspaceId, broadcastSeriesId: id, data: { revision } }),
    deactivate: ({ id, name }: { id: string; name: string }) =>
      confirm({
        title: t(($) => $.broadcastSeries.deactivateTitle),
        name,
        description: t(($) => $.broadcastSeries.deactivateDescription),
        confirmLabel: t(($) => $.broadcastSeries.deactivate),
        onConfirm: () => deactivate.mutate({ workspaceId, broadcastSeriesId: id }),
      }),
    archive: (id: string) => archive.mutate({ workspaceId, broadcastSeriesId: id }),
    restore: (id: string) => restore.mutate({ workspaceId, broadcastSeriesId: id }),
  }
}
