import { Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { StaffReconfirmTOTPInput as zStaffReconfirmTotpInput } from '../generated/staff-orval/forms.ts'
import { useStaffSessionTotpConfirmationCreate } from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'

export function StaffTOTPForm({ onConfirmed }: { onConfirmed: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { code: '' },
    validators: {
      onDynamic: zStaffReconfirmTotpInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.code)),
    },
  })
  const reconfirm = useStaffSessionTotpConfirmationCreate({
    mutation: {
      gcTime: 0,
      onSuccess: onConfirmed,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.reconfirm.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(code: string) {
    await reconfirm.mutateAsync({ data: { code } })
  }

  return (
    <SaveForm form={form} pending={reconfirm.isPending}>
      <Stack>
        <Text variant="description">{t(($) => $.console.reconfirm.description)}</Text>
        <form.AppField name="code">
          {(field) => <field.OneTimeCodeField label={t(($) => $.console.login.codeLabel)} />}
        </form.AppField>
        <Group justify="flex-end">
          <Button type="submit" loading={reconfirm.isPending}>
            {t(($) => $.console.reconfirm.confirm)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
