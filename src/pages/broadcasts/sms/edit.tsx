import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import { SiteUpdateSmsBroadcastInput as zSiteUpdateSmsBroadcastInput } from '../../../generated/site-orval/forms.ts'
import type { SiteSmsBroadcastResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteSmsBroadcastsGetSuspenseQueryOptions,
  useSiteSmsBroadcastsUpdate,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as smsEditRoute } from '../../../routes/workspaces/$workspaceId/sms-broadcasts/$broadcastId/edit.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { BroadcastEditor } from '../BroadcastEditor.tsx'
import type { BroadcastAction } from '../BroadcastEditor.tsx'
import { SmsBroadcastForm } from './SmsBroadcastForm.tsx'
import type { SmsBroadcastValues } from './SmsBroadcastForm.tsx'
import { SmsTestSendForm } from './SmsTestSendForm.tsx'

// An SMS Broadcast's edit page (ADR 0210), read and saved through SMS's endpoints; its route finds
// no Broadcast of another Channel.
export function SmsBroadcastEditPage() {
  const { t } = useTranslation()
  const { broadcastId } = smsEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      {/* Another Broadcast's edit is a form of its own, not this one with other values. */}
      <SmsBroadcastEdit key={broadcastId} />
    </QueryBoundary>
  )
}

// Only a draft is edited: one past it, or archived (ADR 0100), opens its report by its edit URL.
function SmsBroadcastEdit() {
  const { workspaceId, broadcastId } = smsEditRoute.useParams()
  const { data } = useSuspenseQuery(
    getSiteSmsBroadcastsGetSuspenseQueryOptions(workspaceId, broadcastId),
  )
  if (data.sendState !== 'draft' || data.archivedAt) {
    return (
      <Navigate to={broadcastRoutes.sms.report} params={{ workspaceId, broadcastId }} replace />
    )
  }
  return <SmsBroadcastEditForm broadcast={data} />
}

// The form holds the read Broadcast; the Broadcast the Save answers is its new start. A test goes
// to a phone number the author types (ADR 0080).
function SmsBroadcastEditForm({ broadcast }: { broadcast: SiteSmsBroadcastResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, broadcastId } = smsEditRoute.useParams()
  const path = { workspaceId, broadcastId }

  const values: SmsBroadcastValues = broadcast
  const submits = useSubmitActions<BroadcastAction>()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateSmsBroadcastInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const update = useSiteSmsBroadcastsUpdate({
    mutation: {
      onSuccess: (updated) => {
        actionFeedback.success(t(($) => $.notifications.broadcastUpdated))
        return form.reset(updated)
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
  async function save(value: SmsBroadcastValues) {
    await update.mutateAsync({ ...path, data: value })
  }

  return (
    <BroadcastEditor
      broadcast={broadcast}
      channel="sms"
      form={form}
      submits={submits}
      splitTest={broadcast.variants.length > 1}
      saving={update.isPending}
      testSend={<SmsTestSendForm path={path} />}
    >
      {(checklist) => (
        <SmsBroadcastForm
          form={form}
          splitTestDefaults={broadcast.splitTestDefaults}
          {...checklist}
        />
      )}
    </BroadcastEditor>
  )
}
