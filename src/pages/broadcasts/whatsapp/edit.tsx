import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import type { SiteWhatsAppBroadcastResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteWhatsAppBroadcastsGetSuspenseQueryOptions,
  useSiteWhatsAppBroadcastsUpdate,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as whatsAppEditRoute } from '../../../routes/workspaces/$workspaceId/whatsapp-broadcasts/$broadcastId/edit.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { BroadcastEditor } from '../BroadcastEditor.tsx'
import type { BroadcastAction } from '../BroadcastEditor.tsx'
import {
  valuesOf,
  WhatsAppBroadcastForm,
  zWhatsAppBroadcastValues,
} from './WhatsAppBroadcastForm.tsx'
import type { WhatsAppBroadcastValues } from './WhatsAppBroadcastForm.tsx'
import { WhatsAppTestSendForm } from './WhatsAppTestSendForm.tsx'

// A WhatsApp Broadcast's edit page (ADR 0210), read and saved through WhatsApp's endpoints; its route finds
// no Broadcast of another Channel.
export function WhatsAppBroadcastEditPage() {
  const { t } = useTranslation()
  const { broadcastId } = whatsAppEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      {/* Another Broadcast's edit is a form of its own, not this one with other values. */}
      <WhatsAppBroadcastEdit key={broadcastId} />
    </QueryBoundary>
  )
}

// Only a draft is edited: one past it, or archived (ADR 0100), opens its report by its edit URL.
function WhatsAppBroadcastEdit() {
  const { workspaceId, broadcastId } = whatsAppEditRoute.useParams()
  const { data } = useSuspenseQuery(
    getSiteWhatsAppBroadcastsGetSuspenseQueryOptions(workspaceId, broadcastId),
  )
  if (data.sendState !== 'draft' || data.archivedAt) {
    return (
      <Navigate
        to={broadcastRoutes.whatsapp.report}
        params={{ workspaceId, broadcastId }}
        replace
      />
    )
  }
  return <WhatsAppBroadcastEditForm broadcast={data} />
}

// The form holds the read Broadcast; the Broadcast the Save answers is its new start. A test goes
// to a phone number the author types (ADR 0080).
function WhatsAppBroadcastEditForm({ broadcast }: { broadcast: SiteWhatsAppBroadcastResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, broadcastId } = whatsAppEditRoute.useParams()
  const path = { workspaceId, broadcastId }

  const values: WhatsAppBroadcastValues = valuesOf(broadcast)
  const submits = useSubmitActions<BroadcastAction>()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zWhatsAppBroadcastValues,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const update = useSiteWhatsAppBroadcastsUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.notifications.broadcastUpdated))
        return form.reset(valuesOf(updated))
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.broadcastSaveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: WhatsAppBroadcastValues) {
    await update.mutateAsync({ ...path, data: value })
  }

  return (
    <BroadcastEditor
      broadcast={broadcast}
      channel="whatsapp"
      form={form}
      submits={submits}
      splitTest={broadcast.variants.length > 1}
      saving={update.isPending}
      testSend={<WhatsAppTestSendForm broadcast={broadcast} />}
    >
      {(checklist) => (
        <WhatsAppBroadcastForm
          form={form}
          splitTestDefaults={broadcast.splitTestDefaults}
          {...checklist}
        />
      )}
    </BroadcastEditor>
  )
}
