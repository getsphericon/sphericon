import { Button, Group, Stack, Text } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteForgotPasswordInput as zSiteForgotPasswordInput } from '../../generated/site-orval/forms.ts'
import { useSiteAuthPasswordResetsCreate } from '../../generated/site-orval/site-auth/site-auth.ts'
import { useBotCheck } from '../../hooks/useBotCheck.tsx'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { Route as checkEmailRoute } from '../../routes/forgot-password_/check-email.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { SigninRefusal } from './SigninRefusal.tsx'

export function ForgotPasswordPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const stillHere = useStillHere()

  // Succeeds (202) whether or not the address exists, or has had its mails for the
  // hour, so a single confirmation state covers all of them — no account
  // enumeration. The one failure a visitor sees is the per-IP 429.
  const botCheck = useBotCheck('password_recovery')
  const mutation = useSiteAuthPasswordResetsCreate({
    mutation: {
      onSuccess: async () => {
        if (stillHere()) {
          await navigate({ to: checkEmailRoute.to, replace: true })
        }
      },
      // The token is spent by any answer that refuses the request: the widget makes a new one.
      onError: () => {
        botCheck.reset()
      },
    },
  })
  const form = useAppForm({
    defaultValues: { email: '' },
    validators: {
      onDynamic: zSiteForgotPasswordInput.pick({ email: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, mutation.mutateAsync({ data: { ...value, ...botCheck.body } })),
    },
  })

  return (
    <AuthLayout maw={420}>
      <PageHeader title={t(($) => $.forgotPassword.title)} />
      <Text c="dimmed" size="sm">
        {t(($) => $.forgotPassword.description)}
      </Text>

      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <SigninRefusal
            form={form}
            error={mutation.error}
            title={t(($) => $.forgotPassword.errorTitle)}
            fallback={t(($) => $.notifications.errorMessage)}
          />
          <form.AppField name="email">
            {(field) => (
              <field.TextField
                label={t(($) => $.forgotPassword.emailLabel)}
                type="email"
                autoComplete="username"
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
