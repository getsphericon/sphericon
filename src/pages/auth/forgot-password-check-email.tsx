import { Card, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { Route as forgotPasswordRoute } from '../../routes/forgot-password.tsx'

export function ForgotPasswordCheckEmailPage() {
  const { t } = useTranslation()

  return (
    <AuthLayout maw={420}>
      <Card withBorder padding="xl">
        <Stack gap="sm">
          <PageHeader title={t(($) => $.forgotPassword.successTitle)} />
          <Text variant="description">{t(($) => $.forgotPassword.successBody)}</Text>
          <AnchorLink to={forgotPasswordRoute.to} size="sm">
            {t(($) => $.forgotPassword.enterAnotherAddress)}
          </AnchorLink>
        </Stack>
      </Card>
    </AuthLayout>
  )
}
