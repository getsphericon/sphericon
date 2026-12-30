import { Button, Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { omit } from 'es-toolkit'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { SiteSignUpInput as zSiteSignUpInput } from '../generated/site-orval/forms.ts'
import { useSiteAuthSignUpsCreate } from '../generated/site-orval/site-auth/site-auth.ts'
import { getSiteSignUpItemsListSuspenseQueryOptions } from '../generated/site-orval/site-sign-up-items/site-sign-up-items.ts'
import { useBotCheck } from '../hooks/useBotCheck.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useVerificationMailWait } from '../hooks/useVerificationMailWait.ts'
import { Route as loginRoute } from '../routes/sign-in.tsx'
import { getSiteError } from '../utils/apiErrors.ts'
import { blankAnswers } from '../utils/signupItems.ts'
import { AnchorLink } from './RouterLink.tsx'
import { SignupItemFields } from './SignupItemFields.tsx'

// The Sign-up as the form holds it: the request, with the answers it always holds (none with no
// items in effect), and the confirmation the form keeps to itself.
const signUpForm = zSiteSignUpInput.extend({
  signupItems: zSiteSignUpInput.shape.signupItems.unwrap(),
  confirm: z.string(),
})
type SignUpValues = z.input<typeof signUpForm>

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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { items } = useSuspenseQuery(getSiteSignUpItemsListSuspenseQueryOptions()).data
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
  const mutation = useSiteAuthSignUpsCreate({
    mutation: {
      onSuccess: async ({ nextRequestAt }, variables) => {
        if (nextRequestAt) {
          wait.remember(variables.data.email, nextRequestAt)
        }
        await onSignedUp(variables.data.email)
      },
      onError: (error, variables) => {
        const { nextRequestAt } = getSiteError(error) ?? {}

        // The token is spent by any answer that refuses the request: the widget makes a new one.
        botCheck.reset()
        if (!nextRequestAt) {
          return actionFeedback.error(
            error,
            t(($) => $.signUp.errorTitle),
            form,
          )
        }
        wait.remember(variables.data.email, nextRequestAt)
        return
      },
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
        data: {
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
          {(field) => (
            <field.TextField label={t(($) => $.signUp.nameLabel)} autoComplete="name" required />
          )}
        </form.AppField>
        <form.AppField name="email">
          {(field) => (
            <field.TextField
              label={t(($) => $.signUp.emailLabel)}
              type="email"
              autoComplete="username"
              required
            />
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
