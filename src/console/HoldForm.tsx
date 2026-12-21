import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { FormActions } from '../forms/FormActions.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  HoldInput as zHoldInput,
  HoldActionUrl,
  StaffWorkspacesSetHoldParams,
} from '../generated/staffee-orval/forms.ts'
import type { StaffHold } from '../generated/staffee-orval/models.ts'
import { useStaffWorkspacesSetHold } from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useChangeNotice } from './useChangeNotice.ts'

const holdForm = zHoldInput.extend({
  key: StaffWorkspacesSetHoldParams.shape.holdKey.min(1),
  expiresAt: z.string().min(1),
  actionUrl: z.union([z.literal(''), HoldActionUrl]),
})

export function HoldForm({
  workspaceId,
  hold,
  onClose,
}: {
  workspaceId: string
  hold: StaffHold | null
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const notifySaved = useChangeNotice(
    t(($) => $.console.workspace.holds.saved),
    t(($) => $.console.workspace.holds.unchanged),
  )
  const form = useAppForm({
    defaultValues: {
      key: hold?.key ?? '',
      reasonCode: hold?.reasonCode ?? '',
      message: hold?.message ?? '',
      actionUrl: hold?.actionUrl ?? '',
      expiresAt: '',
    },
    validators: {
      onDynamic: holdForm,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useStaffWorkspacesSetHold({
    mutation: {
      onSuccess: (change) => {
        notifySaved(change)
        onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.workspace.holds.saveError),
          form,
        ),
    },
  })

  async function save({
    key,
    reasonCode,
    message,
    actionUrl,
    expiresAt,
  }: typeof form.state.values) {
    await mutation.mutateAsync({
      workspaceId,
      holdKey: key,
      data: {
        reasonCode,
        message,
        actionUrl: actionUrl || null,
        expiresAt: new Date(expiresAt).toISOString(),
      },
    })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="key">
          {(field) => (
            <field.TextField
              label={t(($) => $.console.workspace.holds.key)}
              readOnly={hold !== null}
              withAsterisk
            />
          )}
        </form.AppField>
        <form.AppField name="reasonCode">
          {(field) => (
            <field.TextField label={t(($) => $.console.workspace.holds.reasonCode)} withAsterisk />
          )}
        </form.AppField>
        <form.AppField name="message">
          {(field) => (
            <field.TextareaField
              label={t(($) => $.console.workspace.holds.message)}
              description={t(($) => $.console.workspace.holds.messageDescription)}
              withAsterisk
            />
          )}
        </form.AppField>
        <form.AppField name="actionUrl">
          {(field) => <field.TextField label={t(($) => $.console.workspace.holds.actionUrl)} />}
        </form.AppField>
        <form.AppField name="expiresAt">
          {(field) => (
            <field.DateTimeField label={t(($) => $.console.workspace.holds.expires)} withAsterisk />
          )}
        </form.AppField>
        <FormActions onCancel={onClose} loading={mutation.isPending} />
      </Stack>
    </SaveForm>
  )
}
