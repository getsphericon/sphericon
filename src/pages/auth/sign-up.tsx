import { Button, Card, Group, Loader, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useLocation, useNavigate } from '@tanstack/react-router'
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
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAuthSignUpMutation,
  siteLegalDocumentsSignupItemsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteSignUpInput } from '../../generated/site/zod.gen.ts'
import { signinProvidersOptions } from '../../hooks/signinProvidersOptions.ts'
import { useBotCheck } from '../../hooks/useBotCheck.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useSignUpNotice } from '../../hooks/useSignUpNotice.ts'
import { useVerificationMailWait } from '../../hooks/useVerificationMailWait.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { Route as checkEmailRoute } from '../../routes/sign-up/check-email.tsx'
import { blankAnswers } from '../../utils/signupItems.ts'

// The Sign-up as the form holds it: the request, with the answers it always holds (none with no
// items in effect), and the confirmation the form keeps to itself.
const signUpForm = zSiteSignUpInput.extend({
  signupItems: zSiteSignUpInput.shape.signupItems.unwrap(),
  confirm: z.string(),
})
type SignUpValues = z.input<typeof signUpForm>

export function SignUpPage() {
  const { t } = useTranslation()
  // With the gate off (ADR 0030) the account is usable at once; with it on, the link
  // to the address proves it, and signs in when followed in this browser.
  const usableAtOnce = !requiresEmailVerification()
  const editedAddress = useLocation({ select: (location) => location.state.signUpEmail ?? '' })
  const navigate = useNavigate()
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
              await navigate({ to: checkEmailRoute.to })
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
        <Text fw={500}>{t(($) => $.signUp.invitationOnlyTitle)}</Text>
        <Text c="dimmed" size="sm">
          {t(($) => $.signUp.invitationOnlyBody)}
        </Text>
      </Stack>
    </Card>
  )
}

// The form, with a box for each Sign-up item in effect (ADR 0062): its answers start unticked.
export interface SignUpFormProps {
  email: string
  verificationRequired: boolean
  onSignedUp: (email: string) => Promise<void>
  // The token of the Join link the form was opened from: the sign-up then joins its Workspace
  // once the address is verified, and opens even a closed Instance (ADR 0317).
  joinLink?: string
}

export function SignUpForm({ email, verificationRequired, onSignedUp, joinLink }: SignUpFormProps) {
  const { t } = useTranslation()
  const { items } = useSuspenseQuery(siteLegalDocumentsSignupItemsOptions()).data
  // The confirmation must repeat the password. It is checked with the form, so a change of the
  // password checks it again and leaves the password's own error; while another field is invalid
  // too.
  const schema = signUpForm.refine((values) => values.confirm === values.password, {
    path: ['confirm'],
    error: t(($) => $.signUp.mismatch),
    when: () => true,
  })
  const blank: SignUpValues = {
    name: '',
    email,
    password: '',
    confirm: '',
    signupItems: blankAnswers(items),
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: schema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const address = useSelector(form.store, (state) => state.values.email)
  const wait = useVerificationMailWait(address)
  const botCheck = useBotCheck('sign_up')
  const mutation = useResourceMutation({
    mutation: siteAuthSignUpMutation(),
    errorTitle: t(($) => $.signUp.errorTitle),
    form,
    onDone: async ({ nextRequestAt }, variables) => {
      if (nextRequestAt) {
        wait.remember(variables.body.email, nextRequestAt)
      }
      await onSignedUp(variables.body.email)
    },
    handleError: ({ nextRequestAt }, variables) => {
      // The token is spent by any answer that refuses the request: the widget makes a new one.
      botCheck.reset()
      if (!nextRequestAt) {
        return false
      }
      wait.remember(variables.body.email, nextRequestAt)
      return true
    },
  })
  const waiting = verificationRequired && wait.seconds > 0
  let label: string = t(($) => $.signUp.submitButton)
  if (waiting) {
    label = wait.localDeadline
      ? t(($) => $.signUp.signUpAt, { time: wait.localDeadline })
      : t(($) => $.signUp.signUpIn, { seconds: wait.seconds })
  }

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: SignUpValues) {
    if (!waiting && !mutation.isPending) {
      await mutation.mutateAsync({
        body: {
          ...omit(value, ['confirm']),
          ...(joinLink ? { joinLink } : {}),
          ...botCheck.body,
        },
      })
    }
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

        {botCheck.widget}

        <Group justify="space-between" align="center">
          <AnchorLink to={loginRoute.to} size="sm">
            {t(($) => $.signUp.loginLink)}
          </AnchorLink>
          <Button type="submit" disabled={waiting || !botCheck.ready} loading={mutation.isPending}>
            {label}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
