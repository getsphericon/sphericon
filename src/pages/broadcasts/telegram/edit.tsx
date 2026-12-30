import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import { SiteUpdateTelegramBroadcastInput as zSiteUpdateTelegramBroadcastInput } from '../../../generated/site-orval/forms.ts'
import type { SiteTelegramBroadcastResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteTelegramBroadcastsGetSuspenseQueryOptions,
  useSiteTelegramBroadcastsUpdate,
} from '../../../generated/site-orval/site-broadcasts/site-broadcasts.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as telegramEditRoute } from '../../../routes/workspaces/$workspaceId/telegram-broadcasts/$broadcastId/edit.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { BroadcastEditor } from '../BroadcastEditor.tsx'
import type { BroadcastAction } from '../BroadcastEditor.tsx'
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
    getSiteTelegramBroadcastsGetSuspenseQueryOptions(workspaceId, broadcastId),
  )
  if (data.sendState !== 'draft' || data.archivedAt) {
    return (
      <Navigate
        to={broadcastRoutes.telegram.report}
        params={{ workspaceId, broadcastId }}
        replace
      />
    )
  }
  return <TelegramBroadcastEditForm broadcast={data} />
}

// The form holds the read Broadcast; the Broadcast the Save answers is its new start. Telegram has
// no Test send: the author would need a Binding of their own (ADR 0080).
function TelegramBroadcastEditForm({ broadcast }: { broadcast: SiteTelegramBroadcastResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, broadcastId } = telegramEditRoute.useParams()

  const values: TelegramBroadcastValues = broadcast
  const submits = useSubmitActions<BroadcastAction>()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateTelegramBroadcastInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const update = useSiteTelegramBroadcastsUpdate({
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
  async function save(value: TelegramBroadcastValues) {
    await update.mutateAsync({ workspaceId, broadcastId, data: value })
  }

  return (
    <BroadcastEditor
      broadcast={broadcast}
      channel="telegram"
      form={form}
      submits={submits}
      splitTest={broadcast.variants.length > 1}
      saving={update.isPending}
      testSend={null}
    >
      {(checklist) => (
        <TelegramBroadcastForm
          form={form}
          splitTestDefaults={broadcast.splitTestDefaults}
          {...checklist}
        />
      )}
    </BroadcastEditor>
  )
}
