import { Button, Card, Group, Loader, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useCountDown } from 'ahooks'
import { omit } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import { withEmailRule } from '../../forms/emailAddress.ts'
import { requiredText } from '../../forms/requiredText.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAuthSignUpMutation,
  siteAuthResendVerificationMutation,
  siteLegalDocumentsSignupItemsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteSignUpInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { secondsFromNow } from '../../utils/datetime.ts'
import { blankAnswers } from '../../utils/signupItems.ts'

// Seconds the resend button waits after a send; the server's per-IP limit stays the real gate.
const RESEND_COOLDOWN_SECONDS = 60

// The Sign-up as the form holds it: the request, with the answers it always holds (none with no
// items in effect), and the confirmation the form keeps to itself.
const signUpForm = zSiteSignUpInput.extend({
  email: withEmailRule(zSiteSignUpInput.shape.email),
  name: zSiteSignUpInput.shape.name.min(1),
  password: requiredText,
  signupItems: zSiteSignUpInput.shape.signupItems.unwrap(),
  confirm: requiredText,
})
type SignUpValues = z.input<typeof signUpForm>

export function SignUpPage() {
  const { t } = useTranslation()
  // With the gate off (ADR 0030) the account is usable at once; with it on, the link
  // to the address proves it, and signs in when followed in this browser.
  const usableAtOnce = !requiresEmailVerification()
  // The address the verification link went to; set once the Sign-up is accepted.
  const [sentTo, setSentTo] = useState<string | null>(null)
  const [created, setCreated] = useState(false)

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

      <QueryBoundary fallback={<Loader />} errorTitle={t(($) => $.signUp.errorTitle)}>
        <SignUpForm
          onSignedUp={(email) => {
            if (usableAtOnce) {
              setCreated(true)
            } else {
              setSentTo(email)
            }
          }}
        />
      </QueryBoundary>

      <SigninProviders separator="above" />
    </AuthLayout>
  )
}

// The form, with a box for each Sign-up item in effect (ADR 0062): its answers start unticked.
function SignUpForm({ onSignedUp }: { onSignedUp: (email: string) => void }) {
  const { t } = useTranslation()
  const { items } = useSuspenseQuery(siteLegalDocumentsSignupItemsOptions()).data
  // The confirmation must repeat the password. It is checked with the form, so a change of the
  // password checks it again and leaves the password's own error; while another field is invalid
  // too.
  const schema = signUpForm.refine((values) => values.confirm === values.password, {
    path: ['confirm'],
    message: t(($) => $.signUp.mismatch),
    when: () => true,
  })
  const blank: SignUpValues = {
    name: '',
    email: '',
    password: '',
    confirm: '',
    signupItems: blankAnswers(items),
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: { onChange: schema },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteAuthSignUpMutation(),
    errorTitle: t(($) => $.signUp.errorTitle),
    form,
    onDone: (_data, variables) => onSignedUp(variables.body.email),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: SignUpValues) {
    mutation.mutate({ body: omit(value, ['confirm']) })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => <field.TextField label={t(($) => $.signUp.nameLabel)} required />}
        </form.AppField>
        <form.AppField name="email">
          {(field) => (
            <field.TextField label={t(($) => $.signUp.emailLabel)} type="email" required />
          )}
        </form.AppField>
        <form.AppField name="password">
          {(field) => (
            <field.PasswordField
              label={t(($) => $.signUp.passwordLabel)}
              autoComplete="new-password"
              required
            />
          )}
        </form.AppField>
        <form.AppField name="confirm">
          {(field) => (
            <field.PasswordField
              label={t(($) => $.signUp.confirmPasswordLabel)}
              autoComplete="new-password"
              required
            />
          )}
        </form.AppField>

        <SignupItemFields form={form} fields={{ signupItems: 'signupItems' }} items={items} />

        <Group justify="space-between" align="center">
          <AnchorLink to={loginRoute.to} size="sm">
            {t(($) => $.signUp.loginLink)}
          </AnchorLink>
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.signUp.submitButton)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
