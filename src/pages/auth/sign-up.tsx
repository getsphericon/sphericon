import { Card, Loader, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useLocation, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { SignUpForm } from '../../components/SignUpForm.tsx'
import type { SignUpFormProps } from '../../components/SignUpForm.tsx'
import { signinProvidersOptions } from '../../hooks/signinProvidersOptions.ts'
import { useSignUpNotice } from '../../hooks/useSignUpNotice.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as checkEmailRoute } from '../../routes/sign-up/check-email.tsx'

export function SignUpPage() {
  const { t } = useTranslation()
  // With the gate off (ADR 0030) the account is usable at once; with it on, the link
  // to the address proves it, and signs in when followed in this browser.
  const usableAtOnce = !requiresEmailVerification()
  const editedAddress = useLocation({ select: (location) => location.state.signUpEmail ?? '' })
  const navigate = useNavigate()
  const stillHere = useStillHere()
  const [, setNotice] = useSignUpNotice()
  const [created, setCreated] = useState(false)

  if (created) {
    return (
      <AuthLayout maw={460}>
        <Card withBorder padding="xl">
          <Stack align="center" gap="sm">
            <PageHeader title={t(($) => $.signUp.createdTitle)} />
            <Text c="dimmed" ta="center">
              {t(($) => $.signUp.createdBody)}
            </Text>
            <AnchorLink to={loginRoute.to} size="sm" mt="md">
              {t(($) => $.signUp.signInLink)}
            </AnchorLink>
          </Stack>
        </Card>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout>
      <PageHeader title={t(($) => $.signUp.title)} />

      <QueryBoundary fallback={<Loader />} errorTitle={t(($) => $.signUp.errorTitle)}>
        <SignUpOrInvitationOnly
          email={editedAddress}
          verificationRequired={!usableAtOnce}
          onSignedUp={async (email) => {
            if (usableAtOnce) {
              setCreated(true)
            } else {
              setNotice(email)
              if (stillHere()) {
                await navigate({ to: checkEmailRoute.to })
              }
            }
          }}
        />
      </QueryBoundary>

      <SigninProviders separator="above" />
    </AuthLayout>
  )
}

// The form while the Instance's sign-up is open, and what a closed one says in its place (ADR
// 0237). The answer is the one the Sign-in provider buttons read, which a Staff member's closing
// changes at once.
function SignUpOrInvitationOnly(props: SignUpFormProps) {
  const { t } = useTranslation()
  const { signUpOpen } = useSuspenseQuery(signinProvidersOptions()).data
  if (signUpOpen) {
    return <SignUpForm {...props} />
  }
  return (
    <Card withBorder padding="xl">
      <Stack gap="xs">
        <Text variant="strong">{t(($) => $.signUp.invitationOnlyTitle)}</Text>
        <Text c="dimmed" size="sm">
          {t(($) => $.signUp.invitationOnlyBody)}
        </Text>
      </Stack>
    </Card>
  )
}
