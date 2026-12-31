import { Button, Group, Loader, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuthLayout } from '../../components/AuthLayout.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { SignupItemFields } from '../../components/SignupItemFields.tsx'
import { placeRefusals, refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteResetPasswordInput as zSiteResetPasswordInput } from '../../generated/site-orval/forms.ts'
import type { SiteSignupItem } from '../../generated/site-orval/models.ts'
import { useSiteAuthPasswordUpdate } from '../../generated/site-orval/site-auth/site-auth.ts'
import { getSiteSignUpItemsListSuspenseQueryOptions } from '../../generated/site-orval/site-sign-up-items/site-sign-up-items.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useNotify } from '../../hooks/useNotify.ts'
import { useStillHere } from '../../hooks/useStillHere.ts'
import { Route as resetPasswordRoute } from '../../routes/reset-password.tsx'
import { Route as loginRoute } from '../../routes/sign-in.tsx'
import {
  getApiErrorMessage,
  hasErrorStatus,
  isGoneError,
  isInvalidReferenceError,
} from '../../utils/apiErrors.ts'
import { blankAnswers } from '../../utils/signupItems.ts'
import { passwordSchema } from './passwordSchema.ts'

const NO_ITEMS: readonly SiteSignupItem[] = []

// The form of a new password. `items` are the Sign-up items it asks, none until the server says the
// reset needs them: `onItemsDue` then takes the typed password to the form that asks them, and null
// back to the empty form that asks none, for a link that no longer stands.
function ResetForm({
  token,
  items,
  initialPassword,
  onItemsDue,
}: {
  token: string
  items: readonly SiteSignupItem[]
  initialPassword: string
  onItemsDue: (password: string | null) => void
}) {
  const { t } = useTranslation()
  const notify = useNotify()
  const actionFeedback = useMutationFeedback()
  const navigate = useNavigate()
  const stillHere = useStillHere()

  const form = useAppForm({
    defaultValues: {
      password: initialPassword,
      confirm: initialPassword,
      signupItems: blankAnswers(items),
    },
    validators: {
      onDynamic: passwordSchema(t(($) => $.resetPassword.mismatch)).safeExtend({
        signupItems: zSiteResetPasswordInput.shape.signupItems.unwrap(),
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.password, value.signupItems)),
    },
  })

  const mutation = useSiteAuthPasswordUpdate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.resetPassword.successMessage))
        if (stillHere()) {
          void navigate({ to: loginRoute.to })
        }
      },
      onError: (error, { data }) => {
        // The reset completes a sign-up outside the browser it began in (428).
        if (hasErrorStatus(error, [428])) {
          onItemsDue(data.password)
          return
        }
        const refusal = placeRefusals(form, error)
        if (!refusal.unplaced) {
          return
        }
        if (isInvalidReferenceError(error) || isGoneError(error)) {
          form.reset()
          onItemsDue(null)
        }
        notify({
          outcome: 'error',
          title: t(($) => $.resetPassword.errorTitle),
          message:
            refusal.unplacedMessage ??
            getApiErrorMessage(
              error,
              t(($) => $.resetPassword.errorMessage),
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

  return (
    <AuthLayout maw={420}>
      <PageHeader title={t(($) => $.resetPassword.title)} />
      {items.length > 0 ? <Text c="dimmed">{t(($) => $.resetPassword.itemsBody)}</Text> : null}

      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <form.AppField name="password">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.resetPassword.newPasswordLabel)}
                autoComplete="new-password"
                required
              />
            )}
          </form.AppField>
          <form.AppField name="confirm">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.resetPassword.confirmPasswordLabel)}
                autoComplete="new-password"
                required
              />
            )}
          </form.AppField>
          <SignupItemFields form={form} fields={{ signupItems: 'signupItems' }} items={items} />
          <Group justify="flex-end">
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.resetPassword.submitButton)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </AuthLayout>
  )
}

function ResetFormWithItems(props: {
  token: string
  initialPassword: string
  onItemsDue: (password: string | null) => void
}) {
  const { items } = useSuspenseQuery(getSiteSignUpItemsListSuspenseQueryOptions()).data
  return <ResetForm {...props} items={items} />
}

export function ResetPasswordPage() {
  const { t } = useTranslation()
  const { token = '' } = resetPasswordRoute.useSearch()
  // The password typed when the server asked for the Sign-up items, null until it does.
  const [itemsDue, setItemsDue] = useState<string | null>(null)

  if (itemsDue === null) {
    return <ResetForm token={token} items={NO_ITEMS} initialPassword="" onItemsDue={setItemsDue} />
  }

  return (
    <QueryBoundary
      fallback={
        <AuthLayout maw={420}>
          <Loader />
        </AuthLayout>
      }
      errorTitle={t(($) => $.resetPassword.errorTitle)}
    >
      <ResetFormWithItems token={token} initialPassword={itemsDue} onItemsDue={setItemsDue} />
    </QueryBoundary>
  )
}
