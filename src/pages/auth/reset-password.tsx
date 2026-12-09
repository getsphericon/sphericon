import { Button, Group, Stack } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteAuthResetPasswordMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { Route as resetPasswordRoute } from '../../routes/reset-password.tsx'
import { getApiErrorMessage } from '../../utils/apiErrors.ts'

export function ResetPasswordPage() {
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = useNavigate()
  const { token = '' } = resetPasswordRoute.useSearch()

  // The confirmation is the form's own: the request takes the password once. It is checked with
  // the form, so a change of the password checks it again and leaves the password's own error.
  const form = useAppForm({
    defaultValues: { password: '', confirm: '' },
    validators: {
      onChange: ({ value }) =>
        value.confirm === value.password
          ? undefined
          : { fields: { confirm: t(($) => $.resetPassword.mismatch) } },
    },
    onSubmit: ({ value }) => save(value.password),
  })

  const mutation = useMutation({
    ...siteAuthResetPasswordMutation(),
    onSuccess: () => {
      notify({
        outcome: 'success',
        title: t(($) => $.notifications.successTitle),
        message: t(($) => $.resetPassword.successMessage),
      })
      void navigate({ to: loginRoute.to })
    },
    onError: (error) => {
      // A refusal of the password itself (too short) shows under it, and keeps what was typed.
      if (showFieldErrors(form, error) === undefined) {
        return
      }
      form.reset()
      notify({
        outcome: 'error',
        title: t(($) => $.resetPassword.errorTitle),
        message: getApiErrorMessage(
          error,
          t(($) => $.resetPassword.errorMessage),
        ),
      })
    },
  })

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(password: string) {
    mutation.mutate({ body: { token, password } })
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
