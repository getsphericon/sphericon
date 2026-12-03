import { Button, Card, Group, Loader, Stack, Text } from '@mantine/core'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import {
  siteAuthSigninPendingDeclineMutation,
  siteAuthSigninPendingOptions,
  siteAuthSigninPendingSubmitMutation,
  siteLegalDocumentsSignupItemsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useSchemaForm } from '../../resources/schemaForm.ts'
import { Route as indexRoute } from '../../routes/index.tsx'
import { Route as signUpRoute } from '../../routes/sign-up.tsx'
import { Route as signinPendingRoute } from '../../routes/signin-pending.tsx'
import { hasErrorStatus } from '../../utils/apiErrors.ts'
import { signupItemAnswers, signupItemTicks } from '../../utils/signupItems.ts'

// A pending sign-up answers 400 once it expired, was completed or declined.
function isGone(error: unknown) {
  return hasErrorStatus(error, [400])
}

// The answers to the Sign-up items: the boxes the person ticked.
const answersSchema = z.object({ signupItems: signupItemTicks })

// The screen a Sign-in provider's sign-up lands on while the Instance asks Sign-up items (ADR
// 0062): no account exists until the person answers them; declining creates nothing.
export function SigninPendingPage() {
  const { t } = useTranslation()
  const notify = useNotify()
  const apiErrorMessage = useApiErrorMessage()
  const navigate = useNavigate()
  const { token = '', redirect } = signinPendingRoute.useSearch()
  const pendingQuery = useQuery({
    ...siteAuthSigninPendingOptions({ query: { token } }),
    retry: false,
  })
  const itemsQuery = useQuery(siteLegalDocumentsSignupItemsOptions())
  const items = itemsQuery.data?.items ?? []
  const form = useSchemaForm(answersSchema, { signupItems: {} })

  const submitMutation = useMutation({
    ...siteAuthSigninPendingSubmitMutation(),
    onSuccess: async () =>
      redirect ? navigate({ href: redirect }) : navigate({ to: indexRoute.to }),
    onError: (error) => {
      // An expired sign-up says so on the page; a refused box shows under it.
      if (isGone(error) || !form.showFieldErrors(error)) {
        return
      }
      notify({
        outcome: 'error',
        title: t(($) => $.signinPending.errorTitle),
        message: apiErrorMessage(
          error,
          t(($) => $.signinPending.errorMessage),
        ),
      })
    },
  })
  const declineMutation = useMutation({
    ...siteAuthSigninPendingDeclineMutation(),
    onSuccess: async () => navigate({ to: signUpRoute.to }),
  })

  if (isGone(pendingQuery.error) || isGone(submitMutation.error)) {
    return (
      <AuthLayout maw={460}>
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
      </AuthLayout>
    )
  }

  const pending = pendingQuery.data
  if (!pending) {
    return (
      <AuthLayout maw={460}>
        <Loader />
      </AuthLayout>
    )
  }

  const handleSubmit = (values: z.output<typeof answersSchema>) => {
    const signupItems = signupItemAnswers(items, values.signupItems)
    submitMutation.mutate({ body: { token, ...(signupItems && { signupItems }) } })
  }

  return (
    <AuthLayout>
      <PageHeader title={t(($) => $.signinPending.title)} />
      <Text c="dimmed">
        {t(($) => $.signinPending.body, { email: pending.email, provider: pending.provider })}
      </Text>
      <form onSubmit={form.onSubmit(handleSubmit)}>
        <Stack mt="md">
          <SignupItemFields items={items} getInputProps={form.getInputProps} />
          <Group justify="space-between" align="center">
            <Button
              variant="default"
              loading={declineMutation.isPending}
              onClick={() => declineMutation.mutate({ body: { token } })}
            >
              {t(($) => $.signinPending.declineButton)}
            </Button>
            <Button type="submit" loading={submitMutation.isPending}>
              {t(($) => $.signinPending.submitButton)}
            </Button>
          </Group>
        </Stack>
      </form>
    </AuthLayout>
  )
}
