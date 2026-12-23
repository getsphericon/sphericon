import { Button, Card, Group, Stack, Text } from '@mantine/core'
import { Navigate, useLocation, useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { ResendVerificationButton } from '../../components/ResendVerificationButton.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { useSignUpNotice } from '../../hooks/useSignUpNotice.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'

export function CheckEmailPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [signUpEmail, , removeNotice] = useSignUpNotice()
  const loginNotice = useLocation({ select: (location) => location.state.loginVerification })
  const email = loginNotice?.email ?? signUpEmail
  if (!email || (!loginNotice && !requiresEmailVerification())) {
    return <Navigate to={signUpRoute.to} replace />
  }

  return (
    <AuthLayout maw={460}>
      <Card withBorder padding="xl">
        <Stack align="center" gap="sm">
          <PageHeader
            title={
              loginNotice
                ? t(($) => $.login.verifyRequiredTitle)
                : t(($) => $.signUp.checkEmailTitle)
            }
          />
          <Text variant="description" ta="center">
            {loginNotice
              ? t(($) => $.login.verifyRequiredMessage, { email })
              : t(($) => $.signUp.checkEmailBody, { email })}
          </Text>
          <ResendVerificationButton key={email} email={email} variant="default" />
          {/* This browser is never told that the address was verified in another one (ADR 0031), so
              the page looks the same after a reload and says itself what to do then. */}
          <Text variant="description" ta="center">
            {t(($) => $.signUp.alreadyConfirmed)}
          </Text>
          <Group gap="md">
            {!loginNotice && (
              <Button
                variant="subtle"
                onClick={() => {
                  void navigate({ to: signUpRoute.to, state: { signUpEmail: email } }).then(() =>
                    removeNotice(),
                  )
                }}
                size="sm"
              >
                {t(($) => $.signUp.editEmail)}
              </Button>
            )}
            <ButtonLink
              variant="subtle"
              to={loginRoute.to}
              search={{ redirect: loginNotice?.redirect }}
              state={{ signinEmail: email }}
              size="sm"
            >
              {t(($) => $.signUp.signInLink)}
            </ButtonLink>
          </Group>
        </Stack>
      </Card>
    </AuthLayout>
  )
}
