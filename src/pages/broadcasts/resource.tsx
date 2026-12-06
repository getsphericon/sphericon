import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteBroadcastsGetOptions,
  siteBroadcastsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteBroadcastDetail } from '../../generated/site/types.gen.ts'
import { zSiteUpdateBroadcastInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as broadcastsEditRoute } from '../../routes/workspaces/$workspaceId/broadcasts/$broadcastId/edit.tsx'
import { broadcastRoutes } from '../../utils/broadcastRoutes.ts'
import { BroadcastEditor } from './BroadcastEditor.tsx'
import { BroadcastForm } from './BroadcastForm.tsx'
import type { BroadcastValues } from './broadcastValues.ts'
import { EmailTestSendForm } from './TestSendForm.tsx'

// A Broadcast is created by a form of its own (CreateBroadcastModal) and edited here as `/site`
// reads it (ADR 0203, ADR 0205).
export function BroadcastEditPage() {
  const { t } = useTranslation()
  const { broadcastId } = broadcastsEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      {/* Another Broadcast's edit is a form of its own, not this one with other values. */}
      <BroadcastEdit key={broadcastId} />
    </QueryBoundary>
  )
}

// Only a draft is edited: one past it, or archived (ADR 0100), opens its report by its edit URL,
// which shows what it sends, instead of a form whose Save would answer 409. A Broadcast of a
// Channel with pages of its own (ADR 0210) opens them.
function BroadcastEdit() {
  const { workspaceId, broadcastId } = broadcastsEditRoute.useParams()
  const { data } = useSuspenseQuery(
    siteBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  )
  const routes = broadcastRoutes[data.channel]
  if (routes.edit !== broadcastsEditRoute.to) {
    return <Navigate to={routes.edit} params={{ workspaceId, broadcastId }} replace />
  }
  if (data.status !== 'draft' || data.archivedAt) {
    return <Navigate to={routes.report} params={{ workspaceId, broadcastId }} replace />
  }
  return <BroadcastEditForm broadcast={data} />
}

// The edit of an email or Telegram Broadcast through the shared endpoints: its Save blocks the form
// and sends the form's values, and the Broadcast the server answered is the form's new start, so
// the form is clean once it is saved. A test goes to an address on email; Telegram has none.
function BroadcastEditForm({ broadcast }: { broadcast: SiteBroadcastDetail }) {
  const { t } = useTranslation()
  const { workspaceId, broadcastId } = broadcastsEditRoute.useParams()
  const path = { workspaceId, id: broadcastId }

  // The read Broadcast is the form's values as it is; it is typed as the values its fields edit.
  const values: BroadcastValues = broadcast
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteUpdateBroadcastInput },
    onSubmit: ({ value }) => save(value),
  })
  const update = useResourceMutation({
    mutation: siteBroadcastsUpdateMutation(),
    successMessage: t(($) => $.notifications.broadcastUpdated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    form,
    onDone: (updated) => form.reset(updated),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: BroadcastValues) {
    update.mutate({ path, body: value })
  }

  return (
    <BroadcastEditor
      broadcast={broadcast}
      form={form}
      saving={update.isPending}
      testSend={broadcast.channel === 'email' ? <EmailTestSendForm path={path} /> : null}
    >
      {(checklist) => <BroadcastForm form={form} warnings={broadcast.warnings} {...checklist} />}
    </BroadcastEditor>
  )
}
