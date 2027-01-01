import { useQueryClient, useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import { SiteUpdateTelegramBroadcastSeriesInput as zSiteUpdateTelegramBroadcastSeriesInput } from '../../../generated/site-orval/forms.ts'
import {
  getSiteTelegramBroadcastSeriesGetQueryOptions,
  getSiteTelegramBroadcastSeriesGetSuspenseQueryOptions,
  useSiteTelegramBroadcastSeriesUpdate,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as seriesRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/index.tsx'
import { Route as editRoute } from '../../../routes/workspaces/$workspaceId/telegram-broadcast-series/$broadcastSeriesId/edit.tsx'
import { SeriesEditor } from '../series/SeriesEditor.tsx'
import type { SeriesAction } from '../series/SeriesEditor.tsx'
import { TelegramSeriesForm } from './TelegramSeriesForm.tsx'
import type { TelegramSeriesValues } from './TelegramSeriesForm.tsx'

// A Telegram series' edit page (ADR 0210), read and saved through its Channel's endpoints; its route finds no
// series of another Channel.
export function TelegramSeriesEditPage() {
  const { t } = useTranslation()
  const { broadcastSeriesId } = editRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastSeriesLoadErrorTitle)}
    >
      {/* Another series' edit is a form of its own, not this one with other values. */}
      <TelegramSeriesEdit key={broadcastSeriesId} />
    </QueryBoundary>
  )
}

// The form holds the draft's definition, or the live one's; what a Save answers is its new start. An
// archived series is not edited (ADR 0100): its edit URL opens its page.
function TelegramSeriesEdit() {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const queryClient = useQueryClient()
  const { workspaceId, broadcastSeriesId } = editRoute.useParams()
  const { data: series } = useSuspenseQuery(
    getSiteTelegramBroadcastSeriesGetSuspenseQueryOptions(workspaceId, broadcastSeriesId),
  )
  // The read series is the form's values as it is; it is typed as the values its fields edit.
  const values: TelegramSeriesValues = series
  const submits = useSubmitActions<SeriesAction>()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateTelegramBroadcastSeriesInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const update = useSiteTelegramBroadcastSeriesUpdate({
    mutation: {
      onSuccess: (updated) => {
        feedback.success(t(($) => $.notifications.broadcastSeriesUpdated))
        return form.reset(updated)
      },
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.alerts.broadcastSeriesSaveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: TelegramSeriesValues) {
    await update.mutateAsync({ workspaceId, broadcastSeriesId, data: value })
  }
  if (series.archivedAt !== null) {
    return <Navigate to={seriesRoute.to} params={{ workspaceId, broadcastSeriesId }} replace />
  }

  return (
    <SeriesEditor
      series={series}
      form={form}
      submits={submits}
      saving={update.isPending}
      reload={async () => {
        const stored = await queryClient.query({
          ...getSiteTelegramBroadcastSeriesGetQueryOptions(workspaceId, broadcastSeriesId),
          staleTime: 0,
        })
        form.reset(stored)
      }}
    >
      {(checklist) => <TelegramSeriesForm form={form} {...checklist} />}
    </SeriesEditor>
  )
}
