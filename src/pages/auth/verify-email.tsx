import { Button, Card, Group, Loader, Stack, Text } from '@mantine/core'
import { useMutation, useSuspenseQuery } from '@tanstack/react-query'
import { Navigate, useNavigate } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { useErrorBoundary } from 'react-error-boundary'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAuthVerifyEmailMutation,
  siteAuthVerifyEmailMutationKey,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { siteAuthVerifyEmail } from '../../generated/site/sdk.gen.ts'
import { zSiteVerifyEmailInput } from '../../generated/site/zod.gen.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { Route as verifyEmailRoute } from '../../routes/verify-email.tsx'
import { Route as overviewRoute } from '../../routes/workspaces/$workspaceId/index.tsx'
import { getApiErrorMessage, hasErrorStatus } from '../../utils/apiErrors.ts'
import { oneShotTokenQuery } from '../../utils/oneShotToken.ts'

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

// A refused link is spent, garbage or expired: the page says so instead of the form.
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

  // The confirmation is the form's own: the request takes the password once. It is checked with
  // the form, so a change of the password checks it again and leaves the password's own error.
  // The password is asked for here, so a blank one is refused: the server would answer that it
  // needs one, which no field shows.
  const form = useAppForm({
    defaultValues: { password: '', confirm: '' },
    validators: {
      onChange: z
        .object({
          password: zSiteVerifyEmailInput.shape.password.unwrap().min(1),
          confirm: z.string(),
        })
        .refine((values) => values.confirm === values.password, {
          path: ['confirm'],
          message: t(($) => $.verifyEmail.mismatch),
          when: () => true,
        }),
    },
    onSubmit: ({ value }) => save(value.password),
  })

  const mutation = useMutation({
    ...siteAuthVerifyEmailMutation(),
    // The session cookie is set by the answer, which also names the Workspace to open.
    onSuccess: async (result) =>
      navigate({
        to: overviewRoute.to,
        params: { workspaceId: result.landingWorkspaceId },
        replace: true,
      }),
    onError: (error) => {
      // A refusal of the password itself (too short) shows under it, and keeps what was typed.
      if (showFieldErrors(form, error) === undefined) {
        return
      }
      form.reset()
      if (hasErrorStatus(error, [400])) {
        return
      }
      notify({
        outcome: 'error',
        title: t(($) => $.verifyEmail.errorTitle),
        message: getApiErrorMessage(
          error,
          t(($) => $.verifyEmail.errorMessage),
        ),
      })
    },
  })

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(password: string) {
    mutation.mutate({ body: { token, password } })
  }

  if (mutation.isError && hasErrorStatus(mutation.error, [400])) {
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
// nothing has changed; a refused link (400) is spent. The page reads it once (oneShotTokenQuery).
function Verification({ token }: { token: string }) {
  const { data } = useSuspenseQuery(
    oneShotTokenQuery(
      siteAuthVerifyEmailMutationKey({ body: { token } }),
      async () => {
        try {
          const { data: verified } = await siteAuthVerifyEmail({
            body: { token },
            throwOnError: true,
          })
          return { kind: 'verified', landingWorkspaceId: verified.landingWorkspaceId } as const
        } catch (error) {
          if (hasErrorStatus(error, [428])) {
            return { kind: 'needsPassword' } as const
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
