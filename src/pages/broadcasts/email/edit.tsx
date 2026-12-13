import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../../components/LintWarnings.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { useSubmitActions } from '../../../forms/useSubmitActions.ts'
import {
  siteEmailBroadcastsGetOptions,
  siteEmailBroadcastsUpdateMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteEmailBroadcastResource } from '../../../generated/site/types.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { Route as emailEditRoute } from '../../../routes/workspaces/$workspaceId/broadcasts/email/$broadcastId/edit.tsx'
import { broadcastRoutes } from '../../../utils/broadcastRoutes.ts'
import { BroadcastEditor } from '../BroadcastEditor.tsx'
import type { BroadcastAction } from '../BroadcastEditor.tsx'
import { EmailBroadcastForm, emailBroadcastUpdate } from './EmailBroadcastForm.tsx'
import type { EmailBroadcastValues } from './EmailBroadcastForm.tsx'
import { EmailTestSendForm } from './EmailTestSendForm.tsx'

// An email Broadcast's edit page (ADR 0210), read and saved through email's endpoints; its route
// finds no Broadcast of another Channel.
export function EmailBroadcastEditPage() {
  const { t } = useTranslation()
  const { broadcastId } = emailEditRoute.useParams()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.broadcastLoadErrorTitle)}
    >
      {/* Another Broadcast's edit is a form of its own, not this one with other values. */}
      <EmailBroadcastEdit key={broadcastId} />
    </QueryBoundary>
  )
}

// Only a draft is edited: one past it, or archived (ADR 0100), opens its report by its edit URL,
// which shows what it sends, instead of a form whose Save would answer 409.
function EmailBroadcastEdit() {
  const { workspaceId, broadcastId } = emailEditRoute.useParams()
  const { data } = useSuspenseQuery(
    siteEmailBroadcastsGetOptions({ path: { workspaceId, id: broadcastId } }),
  )
  if (data.sendState !== 'draft' || data.archivedAt) {
    return (
      <Navigate to={broadcastRoutes.email.report} params={{ workspaceId, broadcastId }} replace />
    )
  }
  return <EmailBroadcastEditForm broadcast={data} />
}

// The form holds the read Broadcast; the Broadcast the Save answers is its new start, so the form is
// clean once it is saved. A test goes to an address.
function EmailBroadcastEditForm({ broadcast }: { broadcast: SiteEmailBroadcastResource }) {
  const { t } = useTranslation()
  const { workspaceId, broadcastId } = emailEditRoute.useParams()
  const path = { workspaceId, id: broadcastId }

  // The read Broadcast is the form's values as it is; it is typed as the values its fields edit.
  const values: EmailBroadcastValues = broadcast
  const submits = useSubmitActions<BroadcastAction>()
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: emailBroadcastUpdate,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(
          formApi,
          submits.run(async () => save(value)),
        ),
    },
  })
  const update = useResourceMutation({
    mutation: siteEmailBroadcastsUpdateMutation(),
    successMessage: t(($) => $.notifications.broadcastUpdated),
    errorTitle: t(($) => $.alerts.broadcastSaveErrorTitle),
    form,
    onDone: (updated) => form.reset(updated),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: EmailBroadcastValues) {
    await update.mutateAsync({ path, body: value })
  }

  return (
    <BroadcastEditor
      broadcast={broadcast}
      channel={broadcast.content.channel}
      form={form}
      submits={submits}
      saving={update.isPending}
      confirmationNotes={<LintWarnings warnings={broadcast.warnings} />}
      testSend={<EmailTestSendForm path={path} />}
    >
      {(checklist) => (
        <EmailBroadcastForm form={form} warnings={broadcast.warnings ?? []} {...checklist} />
      )}
    </BroadcastEditor>
  )
}
