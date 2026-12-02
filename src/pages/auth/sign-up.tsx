import { Button, Card, Group, Stack, Text, TextInput } from '@mantine/core'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useCountDown } from 'ahooks'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { PasswordField } from '../../components/PasswordField.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import {
  siteAuthSignUpMutation,
  siteAuthResendVerificationMutation,
  siteLegalDocumentsSignupItemsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zEmailAddress, zSiteSignUpInput, zUserName } from '../../generated/site/zod.gen.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { trimmed, useSchemaForm } from '../../resources/schemaForm.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { secondsFromNow } from '../../utils/datetime.ts'
import { signupItemAnswers, signupItemTicks } from '../../utils/signupItems.ts'

// Seconds the resend button waits after a send; the server's per-IP limit stays the real gate.
const RESEND_COOLDOWN_SECONDS = 60

export function SignUpPage() {
  const { t } = useTranslation()
  const notify = useNotify()
  const apiErrorMessage = useApiErrorMessage()
  // With the gate off (ADR 0030) the account is usable at once; with it on, the link
  // to the address proves it, and signs in when followed in this browser.
  const usableAtOnce = !requiresEmailVerification()
  // The address the verification link went to; set once the Sign-up is accepted.
  const [sentTo, setSentTo] = useState<string | null>(null)
  const [created, setCreated] = useState(false)
  // The Sign-up items in effect (ADR 0062) and the boxes the person ticked: none at first.
  const itemsQuery = useQuery(siteLegalDocumentsSignupItemsOptions())
  const items = itemsQuery.data?.items ?? []

  // The moment the resend button is offered again; none until a link is resent.
  const [resendAt, setResendAt] = useState<string>()
  const [cooldownLeft] = useCountDown({ targetDate: resendAt })
  const cooldown = Math.ceil(cooldownLeft / 1000)
  const resendMutation = useResourceMutation({
    mutation: siteAuthResendVerificationMutation(),
    successMessage: t(($) => $.login.resendSuccess),
    errorTitle: t(($) => $.login.resendErrorTitle),
    onDone: () => setResendAt(secondsFromNow(RESEND_COOLDOWN_SECONDS)),
  })

  // The confirmation must repeat the password; the items' boxes are fields of the form, so a
  // refusal of either shows under it (docs/standards/ui.md, Errors).
  const schema = zSiteSignUpInput
    .extend({
      name: trimmed(zUserName),
      email: trimmed(zEmailAddress),
      password: zSiteSignUpInput.shape.password.unwrap(),
      confirm: z.string(),
      signupItems: signupItemTicks,
    })
    .refine((values) => values.confirm === values.password, {
      path: ['confirm'],
      message: t(($) => $.signUp.mismatch),
    })
  const form = useSchemaForm(schema, {
    name: '',
    email: '',
    password: '',
    confirm: '',
    signupItems: {},
  })

  const signUpMutation = useMutation({
    ...siteAuthSignUpMutation(),
    onSuccess: (_data, variables) => {
      if (usableAtOnce) {
        setCreated(true)
      } else {
        setSentTo(variables.body.email)
      }
    },
    onError: (error) => {
      // Only a refusal the form cannot show under a field is left for the toast.
      if (!form.showFieldErrors(error)) {
        return
      }
      notify({
        outcome: 'error',
        title: t(($) => $.signUp.errorTitle),
        message: apiErrorMessage(
          error,
          t(($) => $.signUp.errorMessage),
        ),
      })
    },
  })

  const handleSubmit = (values: z.output<typeof schema>) => {
    // With no items the form sends no answers at all, as it did before items existed.
    const signupItems = signupItemAnswers(items, values.signupItems)
    signUpMutation.mutate({
      body: {
        name: values.name,
        email: values.email,
        password: values.password,
        ...(signupItems && { signupItems }),
      },
    })
  }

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

  if (sentTo) {
    return (
      <AuthLayout maw={460}>
        <Card withBorder padding="xl">
          <Stack align="center" gap="sm">
            <PageHeader title={t(($) => $.signUp.checkEmailTitle)} />
            <Text c="dimmed" ta="center">
              {t(($) => $.signUp.checkEmailBody, { email: sentTo })}
            </Text>
            <Text size="sm" mt="md">
              {t(($) => $.signUp.didntReceive)}
            </Text>
            <Button
              variant="default"
              loading={resendMutation.isPending}
              disabled={cooldown > 0}
              onClick={() => resendMutation.mutate({ body: { email: sentTo } })}
            >
              {cooldown > 0
                ? t(($) => $.signUp.resendIn, { seconds: cooldown })
                : t(($) => $.login.resendVerification)}
            </Button>
            <AnchorLink to={loginRoute.to} size="sm" mt="md">
              {t(($) => $.signUp.loginLink)}
            </AnchorLink>
          </Stack>
        </Card>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout>
      <PageHeader title={t(($) => $.signUp.title)} />

      <form onSubmit={form.onSubmit(handleSubmit)}>
        <Stack>
          <TextInput
            label={t(($) => $.signUp.nameLabel)}
            required
            {...form.getInputProps('name')}
          />
          <TextInput
            label={t(($) => $.signUp.emailLabel)}
            type="email"
            required
            {...form.getInputProps('email')}
          />
          <PasswordField
            label={t(($) => $.signUp.passwordLabel)}
            autoComplete="new-password"
            required
            {...form.getInputProps('password')}
          />
          <PasswordField
            label={t(($) => $.signUp.confirmPasswordLabel)}
            autoComplete="new-password"
            required
            {...form.getInputProps('confirm')}
          />

          <SignupItemFields items={items} getInputProps={form.getInputProps} />

          <Group justify="space-between" align="center">
            <AnchorLink to={loginRoute.to} size="sm">
              {t(($) => $.signUp.loginLink)}
            </AnchorLink>
            <Button type="submit" loading={signUpMutation.isPending}>
              {t(($) => $.signUp.submitButton)}
            </Button>
          </Group>
        </Stack>
      </form>

      <SigninProviders separator="above" />
    </AuthLayout>
  )
}
