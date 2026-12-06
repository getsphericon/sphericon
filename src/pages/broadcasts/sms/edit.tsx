import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteSmsBroadcastsGetOptions,
  siteSmsBroadcastsUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteSmsBroadcastResource } from '../../../generated/site/types.gen.ts'
import { zSiteUpdateSmsBroadcastInput } from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as smsEditRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/edit.tsx'
import { Route as smsReportRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/sms/$broadcastId/report.tsx'
import { BroadcastEditor } from '../BroadcastEditor.tsx'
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
    siteSmsBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  )
  if (data.status !== 'draft' || data.archivedAt) {
    return <Navigate to={smsReportRoute.to} params={{ workspaceId, broadcastId }} replace />
  }
  return <SmsBroadcastEditForm broadcast={data} />
}

// The form holds the read Broadcast; the Broadcast the Save answers is its new start. A test goes
// to a phone number the author types (ADR 0080).
function SmsBroadcastEditForm({ broadcast }: { broadcast: SiteSmsBroadcastResource }) {
  const { t } = useTranslation()
  const { workspaceId, broadcastId } = smsEditRoute.useParams()
  const path = { workspaceId, id: broadcastId }

  const values: SmsBroadcastValues = broadcast
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteUpdateSmsBroadcastInput },
    onSubmit: ({ value }) => save(value),
  })
  const update = useResourceMutation({
    mutation: siteSmsBroadcastsUpdateMutation(),
    successMessage: t(($) => $.notifications.broadcastUpdated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    form,
    onDone: (updated) => form.reset(updated),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: SmsBroadcastValues) {
    update.mutate({ path, body: value })
  }

  return (
    <BroadcastEditor
      broadcast={broadcast}
      channel={broadcast.content.channel}
      form={form}
      saving={update.isPending}
      confirmationNotes={null}
      testSend={<SmsTestSendForm path={path} />}
    >
      {(checklist) => <SmsBroadcastForm form={form} {...checklist} />}
    </BroadcastEditor>
  )
}
