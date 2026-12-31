import { Button, Card, Group, Loader, Stack, Text } from '@mantine/core'
import { usePrefetchQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  getSiteAuthPendingSignUpGetSuspenseQueryOptions,
  useSiteAuthPendingSignUpAccept,
  useSiteAuthPendingSignUpDecline,
} from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteSignUpItemsListSuspenseQueryOptions } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'
import { Route as signinPendingRoute } from '../../routes/sign-up/pending.tsx'
import { isInvalidReferenceError } from '../../utils/apiErrors.ts'
import { blankAnswers } from '../../utils/signupItems.ts'

// What the page shows once the pending sign-up is gone (it answers invalid_reference once it
// expired, was completed or declined): the way to start again.
function Gone() {
  const { t } = useTranslation()
  return (
    <Card withBorder padding="xl">
      <Stack align="center" gap="sm">
        <PageHeader title={t(($) => $.signinPending.goneTitle)} />
        <Text c="dimmed" ta="center">
          {t(($) => $.signinPending.goneBody)}
        </Text>
        <AnchorLink to={signUpRoute.to} size="sm" mt="md">
          {t(($) => $.signinPending.startAgain)}
        </AnchorLink>
      </Stack>
    </Card>
  )
}

// The screen a Sign-in provider's sign-up lands on while the Instance asks Sign-up items (ADR
// 0062): no account exists until the person answers them; declining creates nothing.
export function SigninPendingPage() {
  const { t } = useTranslation()
  // The Sign-up items start with the pending sign-up, whose refusal does not wait for them.
  usePrefetchQuery(getSiteSignUpItemsListSuspenseQueryOptions())
  return (
    <AuthLayout>
      <QueryBoundary
        fallback={<Loader />}
        errorTitle={t(($) => $.signinPending.loadError)}
        renderError={(error) => (isInvalidReferenceError(error) ? <Gone /> : undefined)}
      >
        <PendingSignup />
      </QueryBoundary>
    </AuthLayout>
  )
}

// Who signs up, the answers to the Sign-up items in effect, unticked at first, and the two ways
// out. A submit that finds the sign-up gone shows that in place of the whole page.
function PendingSignup() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const { token = '', redirect } = signinPendingRoute.useSearch()
  const { data: pending, error: readError } = useSuspenseQuery({
    ...getSiteAuthPendingSignUpGetSuspenseQueryOptions({ reference: token }),
    retry: false,
  })
  const { items } = useSuspenseQuery(getSiteSignUpItemsListSuspenseQueryOptions()).data
  const form = useAppForm({
    defaultValues: { signupItems: blankAnswers(items) },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.signupItems)),
    },
  })

  const submitMutation = useSiteAuthPendingSignUpAccept({
    mutation: {
      onSuccess: async () =>
        redirect ? navigate({ href: redirect }) : navigate({ to: indexRoute.to }),
      onError: (error) => {
        if (!isInvalidReferenceError(error)) {
          actionFeedback.error(
            error,
            t(($) => $.signinPending.errorTitle),
            form,
          )
        }
      },
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(signupItems: typeof form.state.values.signupItems) {
    await submitMutation.mutateAsync({ data: { token, signupItems } })
  }
  const declineMutation = useSiteAuthPendingSignUpDecline({
    mutation: {
      onSuccess: async () => navigate({ to: signUpRoute.to }),
      onError: (error) => {
        // One already gone was read again, and the page says so.
        if (!isInvalidReferenceError(error)) {
          actionFeedback.error(
            error,
            t(($) => $.signinPending.errorTitle),
          )
        }
      },
    },
  })

  // An answer taken uses the sign-up up: read again before the page is left, it is gone, as it should be.
  const answered = [submitMutation, declineMutation].some((m) => m.isPending || m.isSuccess)
  if (
    isInvalidReferenceError(submitMutation.error) ||
    (!answered && isInvalidReferenceError(readError))
  ) {
    return <Gone />
  }

  return (
    <>
      <PageHeader title={t(($) => $.signinPending.title)} />
      <Text c="dimmed">
        {t(($) => $.signinPending.body, { email: pending.email, provider: pending.provider })}
      </Text>
      <SaveForm form={form} pending={submitMutation.isPending}>
        <Stack mt="md">
          <SignupItemFields form={form} fields={{ signupItems: 'signupItems' }} items={items} />
          <Group justify="space-between" align="center">
            <Button
              variant="default"
              loading={declineMutation.isPending}
              onClick={() => declineMutation.mutate({ data: { token } })}
            >
              {t(($) => $.signinPending.declineButton)}
            </Button>
            <Button type="submit" loading={submitMutation.isPending}>
              {t(($) => $.signinPending.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </>
  )
}
