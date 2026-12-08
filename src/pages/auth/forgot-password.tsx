import { Alert, Button, Card, Group, Stack, Text } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { emailAddressOf } from '../../forms/emailAddress.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteAuthForgotPasswordMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteForgotPasswordInput } from '../../generated/site/zod.gen.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { Route as loginRoute } from '../../routes/login.tsx'

export function ForgotPasswordPage() {
  const { t } = useTranslation()
  const apiErrorMessage = useApiErrorMessage()

  // Succeeds (202) whether or not the address exists, or has had its mails for the
  // hour, so a single confirmation state covers all of them — no account
  // enumeration. The one failure a visitor sees is the per-IP 429.
  const mutation = useMutation(siteAuthForgotPasswordMutation())
  const form = useAppForm({
    defaultValues: { email: '' },
    validators: {
      onChange: z.object({ email: emailAddressOf(zSiteForgotPasswordInput.shape.email) }),
    },
    onSubmit: ({ value }) => mutation.mutate({ body: value }),
  })

  if (mutation.isSuccess) {
    return (
      <AuthLayout maw={420}>
        <Card withBorder padding="xl">
          <Stack gap="sm">
            <PageHeader title={t(($) => $.forgotPassword.successTitle)} />
            <Text c="dimmed">{t(($) => $.forgotPassword.successBody)}</Text>
            <AnchorLink to={loginRoute.to} size="sm">
              {t(($) => $.forgotPassword.backToLogin)}
            </AnchorLink>
          </Stack>
        </Card>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout maw={420}>
      <PageHeader title={t(($) => $.forgotPassword.title)} />
      <Text c="dimmed" size="sm">
        {t(($) => $.forgotPassword.description)}
      </Text>

      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          {mutation.isError && (
            <Alert color="red">
              {apiErrorMessage(
                mutation.error,
                t(($) => $.notifications.errorMessage),
              )}
            </Alert>
          )}
          <form.AppField name="email">
            {(field) => (
              <field.TextField
                label={t(($) => $.forgotPassword.emailLabel)}
                type="email"
                required
              />
            )}
          </form.AppField>
          <Group justify="space-between" align="center">
            <AnchorLink to={loginRoute.to} size="sm">
              {t(($) => $.forgotPassword.backToLogin)}
            </AnchorLink>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.forgotPassword.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </AuthLayout>
  )
}
