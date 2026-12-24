import { DataList, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { ProviderLimitFields } from '../../../components/sending-setup/ProviderLimitFields.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteUpdateConnectionInput as zSiteUpdateConnectionInput } from '../../../generated/site-orval/forms.ts'
import type { ConnectionResource } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetSuspenseQueryOptions,
  useSiteConnectionsUpdate,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useFormat } from '../../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { ProviderLimitStatus } from '../ProviderLimitStatus.tsx'
import { Setting } from './Setting.tsx'

// The Connection as the form holds it: the update's input, which the read is (ADR 0206).
type ConnectionValues = z.input<typeof zSiteUpdateConnectionInput>

// The Provider limit as enforced, with the quota the provider reports beside it, so a Member sees
// which of the two applies (ADR 0327).
export function ProviderLimitValue({ connection }: { connection: ConnectionResource }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { reportedMaxPerSecond, reportedMaxPerDay, quotaCheckedAt, quotaUnavailableSince } =
    connection.standing
  // A read that succeeded with neither value: the provider does not tell its quota, so the limit
  // set by hand is the only one.
  const untold =
    quotaCheckedAt !== null &&
    quotaUnavailableSince === null &&
    reportedMaxPerSecond === null &&
    reportedMaxPerDay === null
  const reported = (value: number | null) =>
    value === null ? t(($) => $.settings.connections.limit.reportedNone) : formatNumber(value)
  return (
    <Stack gap={4}>
      <ProviderLimitStatus status={connection.providerLimit} />
      <Text size="xs" c="dimmed">
        {untold
          ? t(($) => $.settings.connections.limit.quotaNotReported)
          : t(($) => $.settings.connections.limit.reported, {
              perSecond: reported(reportedMaxPerSecond),
              perDay: reported(reportedMaxPerDay),
            })}
      </Text>
    </Stack>
  )
}

// The two limits over the Connection as read: a blank input clears that value. They are shared by
// every Integration through the Connection (ADR 0327).
function ConnectionLimitForm({
  workspaceId,
  id,
  onClose,
}: {
  workspaceId: string
  id: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const { data } = useSuspenseQuery(getSiteConnectionsGetSuspenseQueryOptions(workspaceId, id))
  const values: ConnectionValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateConnectionInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteConnectionsUpdate({
    mutation: {
      onSuccess: () => {
        feedback.success(t(($) => $.settings.connections.limit.saved))
        onClose()
      },
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.connections.limit.saveError),
          form,
        ),
    },
  })
  async function save(body: ConnectionValues) {
    await mutation.mutateAsync({ workspaceId, connectionId: id, data: body })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Text c="dimmed" size="sm">
            {t(($) => $.settings.connections.limit.description)}
          </Text>
          <ProviderLimitFields
            form={form}
            fields={{ maxPerSecond: 'maxPerSecond', maxPerDay: 'maxPerDay' }}
          />
          <FormActions
            submitLabel={t(($) => $.settings.connections.limit.save)}
            loading={mutation.isPending}
            onCancel={onClose}
          />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </>
  )
}

// A Connection's Provider limit on its page: what is enforced and what the provider reports, and,
// for who manages integrations, a pencil that edits the limit set (ADR 0327).
export function ConnectionLimit({
  workspaceId,
  connection,
  canManage,
}: {
  workspaceId: string
  connection: ConnectionResource
  canManage: boolean
}) {
  const { t } = useTranslation()
  return (
    <DataList>
      <Setting
        label={t(($) => $.settings.connections.limit.title)}
        value={<ProviderLimitValue connection={connection} />}
        editLabel={canManage ? t(($) => $.settings.connections.limit.edit) : undefined}
        errorTitle={t(($) => $.settings.integrations.loadError)}
        renderForm={(close) => (
          <ConnectionLimitForm workspaceId={workspaceId} id={connection.id} onClose={close} />
        )}
      />
    </DataList>
  )
}
