import { Button, Group, Stack } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { useSiteAuthPasswordUpdate } from '../../generated/site-orval/site-auth/site-auth.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as resetPasswordRoute } from '../../routes/reset-password.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { getApiErrorMessage, isGoneError, isInvalidReferenceError } from '../../utils/apiErrors.ts'
import { passwordSchema } from './passwordSchema.ts'

export function ResetPasswordPage() {
  const { t } = useTranslation()
  const notify = useNotify()
  const actionFeedback = useMutationFeedback()
  const navigate = useNavigate()
  const { token = '' } = resetPasswordRoute.useSearch()

  const form = useAppForm({
    defaultValues: { password: '', confirm: '' },
    validators: {
      onDynamic: passwordSchema(t(($) => $.resetPassword.mismatch)),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.password)),
    },
  })

  const mutation = useSiteAuthPasswordUpdate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.resetPassword.successMessage))
        void navigate({ to: loginRoute.to })
      },
      onError: (error) => {
        const refusal = placeRefusals(form, error)
        if (!refusal.unplaced) {
          return
        }
        if (isInvalidReferenceError(error) || isGoneError(error)) {
          form.reset()
        }
        notify({
          outcome: 'error',
          title: t(($) => $.resetPassword.errorTitle),
          message:
            refusal.unplacedMessage ??
            getApiErrorMessage(
              error,
              t(($) => $.resetPassword.errorMessage),
            ),
        })
      },
    },
  })

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(password: string) {
    await mutation.mutateAsync({ data: { token, password } })
  }

  return (
    <AuthLayout maw={420}>
      <PageHeader title={t(($) => $.resetPassword.title)} />

      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="password">
            {(field) => (
              <field.PasswordField label={t(($) => $.resetPassword.newPasswordLabel)} required />
            )}
          </form.AppField>
          <form.AppField name="confirm">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.resetPassword.confirmPasswordLabel)}
                required
              />
            )}
          </form.AppField>
          <Group justify="flex-end">
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.resetPassword.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </AuthLayout>
  )
}
