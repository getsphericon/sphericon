import { Button, Card, Group, Loader, Stack, Text } from '@mantine/core'
import { useSessionStorage } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { omit } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResendVerificationButton } from '../../components/ResendVerificationButton.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { SigninProviders } from '../../components/SigninProviders.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAuthSignUpMutation,
  siteLegalDocumentsSignupItemsOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { siteAuthSignUp } from '../../generated/site/sdk.gen.ts'
import { zSiteSignUpInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import {
  useVerificationMailWait,
  verificationMailWait,
  VerificationMailWaitRefusal,
} from '../../hooks/useVerificationMailWait.ts'
import { requiresEmailVerification } from '../../instance.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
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
  const [acceptedAddress, setAcceptedAddress, clearAcceptedAddress] = useSessionStorage({
    key: 'sign-up-accepted-address',
    getInitialValueInEffect: false,
  })
  const [editedAddress, setEditedAddress] = useState('')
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

  if (!usableAtOnce && acceptedAddress) {
    return (
      <AuthLayout maw={460}>
        <Card withBorder padding="xl">
          <Stack align="center" gap="sm">
            <PageHeader title={t(($) => $.signUp.checkEmailTitle)} />
            <Text c="dimmed" ta="center">
              {t(($) => $.signUp.checkEmailBody, { email: acceptedAddress })}
            </Text>
            <ResendVerificationButton email={acceptedAddress} variant="default" />
            <Group gap="md">
              <Button
                variant="subtle"
                size="sm"
                onClick={() => {
                  setEditedAddress(acceptedAddress)
                  clearAcceptedAddress()
                }}
              >
                {t(($) => $.signUp.editEmail)}
              </Button>
              <AnchorLink to={loginRoute.to} size="sm">
                {t(($) => $.signUp.signInLink)}
              </AnchorLink>
            </Group>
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
          email={editedAddress}
          verificationRequired={!usableAtOnce}
          onSignedUp={(email) => {
            if (usableAtOnce) {
              setCreated(true)
            } else {
              setAcceptedAddress(email)
            }
          }}
        />
      </QueryBoundary>

      <SigninProviders separator="above" />
    </AuthLayout>
  )
}

// The form, with a box for each Sign-up item in effect (ADR 0062): its answers start unticked.
function SignUpForm({
  email,
  verificationRequired,
  onSignedUp,
}: {
  email: string
  verificationRequired: boolean
  onSignedUp: (email: string) => void
}) {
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
    email,
    password: '',
    confirm: '',
    signupItems: blankAnswers(items),
  }
  const form = useAppForm({
    defaultValues: blank,
    validators: { onBlur: schema },
    onSubmit: async ({ value }) => save(value),
  })
  const address = useSelector(form.store, (state) => state.values.email)
  const wait = useVerificationMailWait(address)
  const mutation = useResourceMutation({
    mutation: {
      ...siteAuthSignUpMutation(),
      mutationFn: async (options) => verificationMailWait(await siteAuthSignUp(options)),
    },
    errorTitle: t(($) => $.signUp.errorTitle),
    form,
    onDone: (nextWait, variables) => {
      if (nextWait) {
        wait.remember(variables.body.email, nextWait)
      }
      onSignedUp(variables.body.email)
    },
    handleError: (error, variables) => {
      if (!(error instanceof VerificationMailWaitRefusal)) {
        return false
      }
      wait.remember(variables.body.email, error.wait)
      return true
    },
  })
  const waiting = verificationRequired && wait.seconds > 0
  let label = t(($) => $.signUp.submitButton)
  if (waiting) {
    label = wait.localDeadline
      ? t(($) => $.signUp.signUpAt, { time: wait.localDeadline })
      : t(($) => $.signUp.signUpIn, { seconds: wait.seconds })
  }

  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: SignUpValues) {
    if (waiting) {
      return
    }
    try {
      await mutation.mutateAsync({ body: omit(value, ['confirm']) })
    } catch {
      // useResourceMutation shows refusals as field errors, a wait, or a toast.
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

        <Group justify="space-between" align="center">
          <AnchorLink to={loginRoute.to} size="sm">
            {t(($) => $.signUp.loginLink)}
          </AnchorLink>
          <Button type="submit" disabled={waiting} loading={mutation.isPending}>
            {label}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}
