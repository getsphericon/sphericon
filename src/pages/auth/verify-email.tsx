import { Button, Card, Group, Loader, Stack, Text } from '@mantine/core'
import { useMutation, useSuspenseQuery } from '@tanstack/react-query'
import { Navigate, useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useErrorBoundary } from 'react-error-boundary'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAuthEmailVerificationsCreateMutation,
  siteAuthEmailVerificationsCreateMutationKey,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { siteAuthEmailVerificationsCreate } from '../../generated/site/sdk.gen.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useSignUpNotice } from '../../hooks/useSignUpNotice.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import { Route as verifyEmailRoute } from '../../routes/verify-email.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import {
  getApiErrorMessage,
  hasErrorStatus,
  isGoneError,
  isInvalidReferenceError,
} from '../../utils/apiErrors.ts'
import { oneShotTokenQuery } from '../../utils/oneShotToken.ts'
import { passwordSchema } from './passwordSchema.ts'

function StatusCard({ children }: { children: ReactNode }) {
  return (
    <CenteredLayout maw={460} align="center">
      <Card withBorder w="100%" padding="xl">
        <Stack align="center" gap="sm">
          {children}
        </Stack>
      </Card>
    </CenteredLayout>
  )
}

// A refused link is spent or garbage: the page says so instead of the form.
function SpentLink() {
  const { t } = useTranslation()
  return (
    <StatusCard>
      <PageHeader title={t(($) => $.verifyEmail.errorTitle)} />
      <Text c="dimmed" ta="center">
        {t(($) => $.verifyEmail.errorBody)}
      </Text>
      <AnchorLink to={loginRoute.to} size="sm" mt="md">
        {t(($) => $.verifyEmail.signIn)}
      </AnchorLink>
    </StatusCard>
  )
}

// A link that only aged out (410, ADR 0229): the page says so and sends the person to sign in,
// where a new verification link is asked for.
function ExpiredLink() {
  const { t } = useTranslation()
  return (
    <StatusCard>
      <PageHeader title={t(($) => $.verifyEmail.expiredTitle)} />
      <Text c="dimmed" ta="center">
        {t(($) => $.verifyEmail.expiredBody)}
      </Text>
      <AnchorLink to={loginRoute.to} size="sm" mt="md">
        {t(($) => $.verifyEmail.signIn)}
      </AnchorLink>
    </StatusCard>
  )
}

// A failure that says nothing about the link: the token is sent again on a retry.
function VerificationFailed() {
  const { t } = useTranslation()
  const { resetBoundary } = useErrorBoundary()
  return (
    <StatusCard>
      <PageHeader title={t(($) => $.verifyEmail.errorTitle)} />
      <Text c="dimmed" ta="center">
        {t(($) => $.verifyEmail.errorMessage)}
      </Text>
      <Button onClick={resetBoundary}>{t(($) => $.verifyEmail.retry)}</Button>
      <AnchorLink to={loginRoute.to} size="sm" mt="md">
        {t(($) => $.verifyEmail.signIn)}
      </AnchorLink>
    </StatusCard>
  )
}

// The link was not opened in the Sign-up browser: the form sets the password that goes live.
function PasswordForm({ token }: { token: string }) {
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = useNavigate()
  const [, setNotice] = useSignUpNotice()

  const form = useAppForm({
    defaultValues: { password: '', confirm: '' },
    validators: {
      onDynamic: passwordSchema(t(($) => $.verifyEmail.mismatch)),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.password)),
    },
  })

  const mutation = useMutation({
    ...siteAuthEmailVerificationsCreateMutation(),
    // The session cookie is set by the answer, which also names the Workspace to open.
    onSuccess: async (result) => {
      setNotice(undefined)
      await navigate({
        to: overviewRoute.to,
        params: { workspaceId: result.landingWorkspaceId },
        replace: true,
      })
    },
    onError: (error) => {
      const refusal = placeRefusals(form, error)
      if (!refusal.unplaced) {
        return
      }
      if (isInvalidReferenceError(error) || isGoneError(error)) {
        return
      }
      notify({
        outcome: 'error',
        title: t(($) => $.verifyEmail.errorTitle),
        message:
          refusal.unplacedMessage ??
          getApiErrorMessage(
            error,
            t(($) => $.verifyEmail.errorMessage),
          ),
      })
    },
  })

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(password: string) {
    await mutation.mutateAsync({ body: { token, password } })
  }

  if (mutation.isError && isGoneError(mutation.error)) {
    return <ExpiredLink />
  }
  if (mutation.isError && isInvalidReferenceError(mutation.error)) {
    return <SpentLink />
  }

  return (
    <CenteredLayout maw={420}>
      <PageHeader title={t(($) => $.verifyEmail.title)} />
      <Text c="dimmed">{t(($) => $.verifyEmail.otherBrowserBody)}</Text>

      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="password">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.verifyEmail.passwordLabel)}
                autoComplete="new-password"
                required
              />
            )}
          </form.AppField>
          <form.AppField name="confirm">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.verifyEmail.confirmPasswordLabel)}
                autoComplete="new-password"
                required
              />
            )}
          </form.AppField>
          <Group justify="flex-end">
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.verifyEmail.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </CenteredLayout>
  )
}

// What the token alone yields: in the Sign-up browser the password from the Sign-up form stays
// and the answer starts the session; anywhere else the answer is "password needed" (428) and
// nothing has changed; a refused link (400) is spent, an expired one (410) is told apart. The page reads it once (oneShotTokenQuery).
function Verification({ token }: { token: string }) {
  const [, setNotice] = useSignUpNotice()
  const { data } = useSuspenseQuery(
    oneShotTokenQuery(
      siteAuthEmailVerificationsCreateMutationKey({ body: { token } }),
      async () => {
        try {
          const { data: verified } = await siteAuthEmailVerificationsCreate({
            body: { token },
            throwOnError: true,
          })
          setNotice(undefined)
          return { kind: 'verified', landingWorkspaceId: verified.landingWorkspaceId } as const
        } catch (error) {
          if (hasErrorStatus(error, [428])) {
            return { kind: 'needsPassword' } as const
          }
          if (isGoneError(error)) {
            return { kind: 'expired' } as const
          }
          throw error
        }
      },
      { kind: 'spent' } as const,
    ),
  )

  if (data.kind === 'needsPassword') {
    return <PasswordForm token={token} />
  }
  if (data.kind === 'expired') {
    return <ExpiredLink />
  }
  if (data.kind === 'spent') {
    return <SpentLink />
  }
  return (
    <Navigate to={overviewRoute.to} params={{ workspaceId: data.landingWorkspaceId }} replace />
  )
}

// Where the link in the verification email lands (ADR 0030).
export function VerifyEmailPage() {
  const { t } = useTranslation()
  const { token = '' } = verifyEmailRoute.useSearch()

  if (token === '') {
    return <SpentLink />
  }

  return (
    <QueryBoundary
      fallback={
        <StatusCard>
          <Loader />
          <Text c="dimmed">{t(($) => $.verifyEmail.verifying)}</Text>
        </StatusCard>
      }
      errorTitle={t(($) => $.verifyEmail.errorTitle)}
      renderError={() => <VerificationFailed />}
    >
      <Verification token={token} />
    </QueryBoundary>
  )
}
