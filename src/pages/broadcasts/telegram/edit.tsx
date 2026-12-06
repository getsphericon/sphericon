import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteTelegramBroadcastsGetOptions,
  siteTelegramBroadcastsUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteTelegramBroadcastResource } from '../../../generated/site/types.gen.ts'
import { zSiteUpdateTelegramBroadcastInput } from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as telegramEditRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/edit.tsx'
import { Route as telegramReportRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/telegram/$broadcastId/report.tsx'
import { BroadcastEditor } from '../BroadcastEditor.tsx'
import { TelegramBroadcastForm } from './TelegramBroadcastForm.tsx'
import type { TelegramBroadcastValues } from './TelegramBroadcastForm.tsx'

// A Telegram Broadcast's edit page (ADR 0210), read and saved through Telegram's endpoints; its
// route finds no Broadcast of another Channel.
export function TelegramBroadcastEditPage() {
  const { t } = useTranslation()
  const { broadcastId } = telegramEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      {/* Another Broadcast's edit is a form of its own, not this one with other values. */}
      <TelegramBroadcastEdit key={broadcastId} />
    </QueryBoundary>
  )
}

// Only a draft is edited: one past it, or archived (ADR 0100), opens its report by its edit URL.
function TelegramBroadcastEdit() {
  const { workspaceId, broadcastId } = telegramEditRoute.useParams()
  const { data } = useSuspenseQuery(
    siteTelegramBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  )
  if (data.status !== 'draft' || data.archivedAt) {
    return <Navigate to={telegramReportRoute.to} params={{ workspaceId, broadcastId }} replace />
  }
  return <TelegramBroadcastEditForm broadcast={data} />
}

// The form holds the read Broadcast; the Broadcast the Save answers is its new start. Telegram has
// no Test send: the author would need a Binding of their own (ADR 0080).
function TelegramBroadcastEditForm({ broadcast }: { broadcast: SiteTelegramBroadcastResource }) {
  const { t } = useTranslation()
  const { workspaceId, broadcastId } = telegramEditRoute.useParams()
  const path = { workspaceId, id: broadcastId }

  const values: TelegramBroadcastValues = broadcast
  const form = useAppForm({
    defaultValues: values,
    validators: { onChange: zSiteUpdateTelegramBroadcastInput },
    onSubmit: ({ value }) => save(value),
  })
  const update = useResourceMutation({
    mutation: siteTelegramBroadcastsUpdateMutation(),
    successMessage: t(($) => $.notifications.broadcastUpdated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    form,
    onDone: (updated) => form.reset(updated),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: TelegramBroadcastValues) {
    update.mutate({ path, body: value })
  }

  return (
    <BroadcastEditor
      broadcast={broadcast}
      channel={broadcast.content.channel}
      form={form}
      saving={update.isPending}
      testSend={null}
      confirmationNotes={null}
    >
      {(checklist) => <TelegramBroadcastForm form={form} {...checklist} />}
    </BroadcastEditor>
  )
}
