import { Anchor, Button, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useLocation, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AccountUsername } from '../components/AccountUsername.tsx'
import { AuthenticatorSetup } from '../components/AuthenticatorSetup.tsx'
import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { StaffActivationConfirmInput as zStaffActivationConfirmInput } from '../generated/staff-orval/forms.ts'
import type {
  StaffActivationStartInput,
  StaffActivationStartResult,
} from '../generated/staff-orval/models.ts'
import {
  getStaffActivationLookupCreateSuspenseQueryOptions,
  useStaffActivationConfirmationCreate,
  useStaffActivationCreate,
} from '../generated/staff-orval/staffmember-auth/staffmember-auth.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { Route as consoleActivationRoute } from '../routes/console/activate.tsx'

function ActivateTOTP({
  attempt,
  onRestart,
}: {
  attempt: StaffActivationStartResult
  onRestart: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const form = useAppForm({
    defaultValues: { code: '' },
    validators: {
      onDynamic: zStaffActivationConfirmInput.pick({ code: true }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value.code)),
    },
  })
  const confirm = useStaffActivationConfirmationCreate({
    mutation: {
      gcTime: 0,
      onSuccess: async () => {
        await navigate({ to: consoleHomeRoute.to, replace: true })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.activation.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(code: string) {
    await confirm.mutateAsync({ data: { challenge: attempt.challenge, code } })
  }
  return (
    <Stack>
      <Text variant="description">{t(($) => $.console.login.enrolmentDescription)}</Text>
      <AuthenticatorSetup uri={attempt.enrolment.uri} secret={attempt.enrolment.secret} />
      <SaveForm form={form} pending={confirm.isPending}>
        <Stack>
          <form.AppField name="code">
            {(field) => <field.OneTimeCodeField label={t(($) => $.console.login.codeLabel)} />}
          </form.AppField>
          <Group justify="space-between">
            <Anchor component="button" type="button" size="sm" onClick={onRestart}>
              {t(($) => $.console.login.startOver)}
            </Anchor>
            <Button type="submit" loading={confirm.isPending}>
              {t(($) => $.console.activation.confirm)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
    </Stack>
  )
}

function ActivatePassword({
  token,
  email,
  onStart,
}: {
  token: string
  email: string
  onStart: (attempt: StaffActivationStartResult) => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { password: '' },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, start({ token, password: value.password })),
    },
  })
  const mutation = useStaffActivationCreate({
    mutation: {
      gcTime: 0,
      meta: { invalidates: false },
      onSuccess: onStart,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.activation.errorTitle),
          form,
        ),
    },
  })
  async function start(body: StaffActivationStartInput) {
    await mutation.mutateAsync({ data: body })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <Text>{t(($) => $.console.activation.recipient, { email })}</Text>
        <AccountUsername email={email} />
        <form.AppField name="password">
          {(field) => (
            <field.PasswordField
              label={t(($) => $.console.login.passwordLabel)}
              autoComplete="new-password"
              required
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.console.activation.continue)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

function recipientOptions(token: string) {
  return getStaffActivationLookupCreateSuspenseQueryOptions(
    { token },
    { query: { gcTime: 0, staleTime: 'static', retry: false } },
  )
}

function Activation({ token }: { token: string }) {
  const [attempt, setAttempt] = useState<StaffActivationStartResult>()
  const { data } = useSuspenseQuery(recipientOptions(token))

  return attempt ? (
    <ActivateTOTP attempt={attempt} onRestart={() => setAttempt(undefined)} />
  ) : (
    <ActivatePassword token={token} email={data.email} onStart={setAttempt} />
  )
}

export function ConsoleActivationPage() {
  const { t } = useTranslation()
  const token = useLocation({
    select: ({ pathname, hash }) =>
      pathname === consoleActivationRoute.fullPath ? hash : undefined,
  })
  // The activation page can stay mounted while the destination's auth guard loads.
  if (token === undefined) {
    return null
  }

  return (
    <CenteredLayout maw={420}>
      <PageHeader title={t(($) => $.console.activation.title)} />
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.console.activation.loadError)}
      >
        <Activation key={token} token={token} />
      </QueryBoundary>
    </CenteredLayout>
  )
}
