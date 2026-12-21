import { Button, Group, Stack, Text } from '@mantine/core'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteAuthPasswordResetsCreateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteForgotPasswordInput } from '../../generated/site/zod.gen.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useBotCheck } from '../../hooks/useBotCheck.tsx'
import { Route as checkEmailRoute } from '../../routes/forgot-password_/check-email.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'

export function ForgotPasswordPage() {
  const { t } = useTranslation()
  const apiErrorMessage = useApiErrorMessage()
  const navigate = useNavigate()

  // Succeeds (202) whether or not the address exists, or has had its mails for the
  // hour, so a single confirmation state covers all of them — no account
  // enumeration. The one failure a visitor sees is the per-IP 429.
  const botCheck = useBotCheck('password_recovery')
  const mutation = useMutation({
    ...siteAuthPasswordResetsCreateMutation(),
    onSuccess: async () => navigate({ to: checkEmailRoute.to, replace: true }),
    // The token is spent by any answer that refuses the request: the widget makes a new one.
    onError: () => {
      botCheck.reset()
    },
  })
  const form = useAppForm({
    defaultValues: { email: '' },
    validators: {
      onDynamic: zSiteForgotPasswordInput.pick({ email: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, mutation.mutateAsync({ body: { ...value, ...botCheck.body } })),
    },
  })

  const refusal = mutation.isError ? placeRefusals(form, mutation.error) : undefined

  return (
    <AuthLayout maw={420}>
      <PageHeader title={t(($) => $.forgotPassword.title)} />
      <Text c="dimmed" size="sm">
        {t(($) => $.forgotPassword.description)}
      </Text>

      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          {refusal?.unplaced && (
            <ApiErrorAlert
              title={t(($) => $.forgotPassword.errorTitle)}
              error={mutation.error}
              message={
                refusal.unplacedMessage ??
                apiErrorMessage(
                  mutation.error,
                  t(($) => $.notifications.errorMessage),
                )
              }
            />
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
          {botCheck.widget}
          <Group justify="space-between" align="center">
            <AnchorLink to={loginRoute.to} size="sm">
              {t(($) => $.forgotPassword.backToLogin)}
            </AnchorLink>
            <Button type="submit" disabled={!botCheck.ready} loading={mutation.isPending}>
              {t(($) => $.forgotPassword.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </AuthLayout>
  )
}
