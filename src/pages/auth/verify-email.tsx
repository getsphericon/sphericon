import { Button, Group, Loader, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Navigate, useNavigate } from '@tanstack/react-router'
import { useErrorBoundary } from 'react-error-boundary'
import { useTranslation } from 'react-i18next'

import { CenteredLayout } from '../../components/CenteredLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import { StatusCard } from '../../components/StatusCard.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteVerifyEmailInput as zSiteVerifyEmailInput } from '../../generated/site-orval/forms.ts'
import {
  getSiteAuthEmailVerificationsCreateMutationKey,
  siteAuthEmailVerificationsCreate,
  useSiteAuthEmailVerificationsCreate,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteSignUpItemsListSuspenseQueryOptions } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useSignUpNotice } from '../../hooks/useSignUpNotice.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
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
import { blankAnswers } from '../../utils/signupItems.ts'
import { passwordSchema } from './passwordSchema.ts'

// A refused link says so instead of the form. A spent or garbage one is told apart from one that only
// aged out (410, ADR 0229), which sends the person to sign in, where a new verification link is asked for.
function DeadLink({ expired = false }: { expired?: boolean }) {
  const { t } = useTranslation()
  return (
    <StatusCard>
      <PageHeader
        title={expired ? t(($) => $.verifyEmail.expiredTitle) : t(($) => $.verifyEmail.errorTitle)}
      />
      <Text c="dimmed" ta="center">
        {expired ? t(($) => $.verifyEmail.expiredBody) : t(($) => $.verifyEmail.errorBody)}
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

// The link was not opened in the Sign-up browser: the form sets the password that goes live and
// asks the Sign-up items in effect, whose answers replace the ones given at sign-up (ADR 0062).
function PasswordForm({ token }: { token: string }) {
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = useNavigate()
  const [, , removeNotice] = useSignUpNotice()
  const { items } = useSuspenseQuery(getSiteSignUpItemsListSuspenseQueryOptions()).data

  const form = useAppForm({
    defaultValues: { password: '', confirm: '', signupItems: blankAnswers(items) },
    validators: {
      onDynamic: passwordSchema(t(($) => $.verifyEmail.mismatch)).safeExtend({
        signupItems: zSiteVerifyEmailInput.shape.signupItems.unwrap(),
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.password, value.signupItems)),
    },
  })

  const mutation = useSiteAuthEmailVerificationsCreate({
    mutation: {
      // The session cookie is set by the answer, which also names the Workspace to open, if any.
      onSuccess: async ({ landingWorkspaceId }) => {
        removeNotice()
        await navigate(
          landingWorkspaceId === null
            ? { to: indexRoute.to, replace: true }
            : {
                to: overviewRoute.to,
                params: { workspaceId: landingWorkspaceId },
                replace: true,
              },
        )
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
    },
  })

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(password: string, signupItems: typeof form.state.values.signupItems) {
    await mutation.mutateAsync({
      data: { token, password, ...(signupItems.length > 0 ? { signupItems } : {}) },
    })
  }

  if (mutation.isError && isGoneError(mutation.error)) {
    return <DeadLink expired />
  }
  if (mutation.isError && isInvalidReferenceError(mutation.error)) {
    return <DeadLink />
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
          <SignupItemFields form={form} fields={{ signupItems: 'signupItems' }} items={items} />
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
  const [, , removeNotice] = useSignUpNotice()
  const { data } = useSuspenseQuery(
    oneShotTokenQuery(
      [...getSiteAuthEmailVerificationsCreateMutationKey(), token],
      async () => {
        try {
          const verified = await siteAuthEmailVerificationsCreate({ token })
          removeNotice()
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
    return <DeadLink expired />
  }
  if (data.kind === 'spent') {
    return <DeadLink />
  }
  // Joined nowhere: the root's guard says where they go.
  return data.landingWorkspaceId === null ? (
    <Navigate to={indexRoute.to} replace />
  ) : (
    <Navigate to={overviewRoute.to} params={{ workspaceId: data.landingWorkspaceId }} replace />
  )
}

// Where the link in the verification email lands (ADR 0030).
export function VerifyEmailPage() {
  const { t } = useTranslation()
  const { token = '' } = verifyEmailRoute.useSearch()

  if (token === '') {
    return <DeadLink />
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
