import { Card, Stack, Text } from '@mantine/core'
import { Navigate } from '@tanstack/react-router'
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
  const [notice, setNotice] = useSignUpNotice()
  if (!requiresEmailVerification() || !notice) {
    return <Navigate to={signUpRoute.to} replace />
  }

  return (
    <AuthLayout maw={460}>
      <Card withBorder padding="xl">
        <Stack align="center" gap="sm">
          <PageHeader title={t(($) => $.signUp.checkEmailTitle)} />
          <Text c="dimmed" ta="center">
            {t(($) => $.signUp.checkEmailBody, { email: notice.email })}
          </Text>
          <Text size="sm" mt="md">
            {t(($) => $.signUp.didntReceive)}
          </Text>
          <ResendVerificationButton
            key={notice.email}
            email={notice.email}
            variant="default"
            lastSend={{
              value: notice.sentAt,
              onChange: (sentAt) =>
                setNotice((current) =>
                  current?.email === notice.email ? { ...current, sentAt } : current,
                ),
            }}
          />
          <AnchorLink to={signUpRoute.to} onClick={() => setNotice(undefined)}>
            {t(($) => $.signUp.changeAddress)}
          </AnchorLink>
          <AnchorLink to={loginRoute.to} size="sm" mt="md">
            {t(($) => $.signUp.loginLink)}
          </AnchorLink>
        </Stack>
      </Card>
    </AuthLayout>
  )
}
