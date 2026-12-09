import { Button, Card, Group, Stack, Text } from '@mantine/core'
import { Navigate, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ResendVerificationButton } from '../../components/ResendVerificationButton.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { useSignUpNotice } from '../../hooks/useSignUpNotice.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'

export function CheckEmailPage() {
  const { t } = useTranslation()
  const [email, setNotice] = useSignUpNotice()
  const navigate = useNavigate()
  if (!requiresEmailVerification() || !email) {
    return <Navigate to={signUpRoute.to} replace />
  }

  return (
    <AuthLayout maw={460}>
      <Card withBorder padding="xl">
        <Stack align="center" gap="sm">
          <PageHeader title={t(($) => $.signUp.checkEmailTitle)} />
          <Text c="dimmed" ta="center">
            {t(($) => $.signUp.checkEmailBody, { email })}
          </Text>
          <ResendVerificationButton key={email} email={email} variant="default" />
          <Group gap="md">
            <Button
              variant="subtle"
              onClick={() => {
                void navigate({ to: signUpRoute.to, state: { signUpEmail: email } }).then(() =>
                  setNotice(undefined),
                )
              }}
              size="sm"
            >
              {t(($) => $.signUp.editEmail)}
            </Button>
            <AnchorLink to={loginRoute.to} size="sm">
              {t(($) => $.signUp.signInLink)}
            </AnchorLink>
          </Group>
        </Stack>
      </Card>
    </AuthLayout>
  )
}
