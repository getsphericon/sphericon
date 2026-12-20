import { Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { staffSessionTotpConfirmationCreateMutation } from '../generated/staff/@tanstack/react-query.gen.ts'
import { zStaffReconfirmTotpInput } from '../generated/staff/zod.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'

export function StaffTOTPForm({ onConfirmed }: { onConfirmed: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { code: '' },
    validators: {
      onDynamic: zStaffReconfirmTotpInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.code)),
    },
  })
  const reconfirm = useResourceMutation({
    mutation: { ...staffSessionTotpConfirmationCreateMutation(), gcTime: 0 },
    errorTitle: t(($) => $.console.reconfirm.errorTitle),
    form,
    onDone: onConfirmed,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(code: string) {
    await reconfirm.mutateAsync({ body: { code } })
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
