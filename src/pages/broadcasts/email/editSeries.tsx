import { useQueryClient, useSuspenseQueries } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import { SiteUpdateEmailBroadcastSeriesInput as zSiteUpdateEmailBroadcastSeriesInput } from '../../../generated/site-orval/forms.ts'
import type {
  BrandKitResource,
  SiteEmailBroadcastSeriesResource,
} from '../../../generated/site-orval/models.ts'
import { getSiteBrandKitGetSuspenseQueryOptions } from '../../../generated/site-orval/site-brand-kit/site-brand-kit.ts'
import {
  getSiteEmailBroadcastSeriesGetQueryOptions,
  getSiteEmailBroadcastSeriesGetSuspenseQueryOptions,
  useSiteEmailBroadcastSeriesUpdate,
} from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as seriesRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series_/$broadcastSeriesId/index.tsx'
import { Route as editRoute } from '../../../routes/workspaces/$workspaceId/email-broadcast-series/$broadcastSeriesId/edit.tsx'
import { SeriesEditor } from '../series/SeriesEditor.tsx'
import type { SeriesAction } from '../series/SeriesEditor.tsx'
import { EmailSeriesForm } from './EmailSeriesForm.tsx'
import type { EmailSeriesValues } from './EmailSeriesForm.tsx'

// An email series' edit page (ADR 0210), read and saved through its Channel's endpoints; its route finds no
// series of another Channel.
export function EmailSeriesEditPage() {
  const { t } = useTranslation()
  const { broadcastSeriesId } = editRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastSeriesLoadErrorTitle)}
    >
      {/* Another series' edit is a form of its own, not this one with other values. */}
      <EmailSeriesEdit key={broadcastSeriesId} />
    </QueryBoundary>
  )
}

// The values of the form of a read series. A message nobody has written yet starts with the Brand kit's
// footer, as a new Broadcast's (ADR 0255).
function valuesOf(
  series: SiteEmailBroadcastSeriesResource,
  kit: BrandKitResource,
): EmailSeriesValues {
  const { content } = series.definition
  return {
    ...series,
    definition: { ...series.definition, content: { ...content, doc: content.doc ?? kit.footer } },
  }
}

// The form holds the draft's definition, or the live one's; what a Save answers is its new start. An
// archived series is not edited (ADR 0100): its edit URL opens its page.
function EmailSeriesEdit() {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const queryClient = useQueryClient()
  const { workspaceId, broadcastSeriesId } = editRoute.useParams()
  const [{ data: series }, { data: kit }] = useSuspenseQueries({
    queries: [
      getSiteEmailBroadcastSeriesGetSuspenseQueryOptions(workspaceId, broadcastSeriesId),
      getSiteBrandKitGetSuspenseQueryOptions(workspaceId),
    ],
  })
  const values = valuesOf(series, kit)
  const submits = useSubmitActions<SeriesAction>()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateEmailBroadcastSeriesInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const update = useSiteEmailBroadcastSeriesUpdate({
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
  async function save(value: EmailSeriesValues) {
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
          ...getSiteEmailBroadcastSeriesGetQueryOptions(workspaceId, broadcastSeriesId),
          staleTime: 0,
        })
        form.reset(valuesOf(stored, kit))
      }}
    >
      {(checklist) => <EmailSeriesForm form={form} {...checklist} />}
    </SeriesEditor>
  )
}
