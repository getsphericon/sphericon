import { Anchor, Button, Group, Stack, Text } from '@mantine/core'
import { queryOptions, useSuspenseQuery } from '@tanstack/react-query'
import { useLocation, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AuthenticatorSetup } from '../components/AuthenticatorSetup.tsx'
import { CenteredLayout } from '../components/CenteredLayout.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../components/Skeletons.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  staffActivationConfirmationCreateMutation,
  staffActivationCreateMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import { staffActivationLookupCreate } from '../generated/staff/sdk.gen.ts'
import type {
  StaffActivationStartInput,
  StaffActivationStartResult,
} from '../generated/staff/types.gen.ts'
import { zStaffActivationConfirmInput } from '../generated/staff/zod.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { Route as consoleHomeRoute } from '../routes/console/_authed/index.tsx'
import { Route as consoleActivationRoute } from '../routes/console/activate.tsx'

function ActivateTOTP({
  attempt,
  onRestart,
}: {
  attempt: StaffActivationStartResult
  onRestart: () => void
}) {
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
  const confirm = useResourceMutation({
    mutation: { ...staffActivationConfirmationCreateMutation(), gcTime: 0 },
    errorTitle: t(($) => $.console.activation.errorTitle),
    form,
    onDone: async () => {
      await navigate({ to: consoleHomeRoute.to, replace: true })
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(code: string) {
    await confirm.mutateAsync({ body: { challenge: attempt.challenge, code } })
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
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { password: '' },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, start({ token, password: value.password })),
    },
  })
  const mutation = useResourceMutation({
    mutation: { ...staffActivationCreateMutation(), gcTime: 0 },
    invalidate: false,
    errorTitle: t(($) => $.console.activation.errorTitle),
    form,
    onDone: onStart,
  })
  async function start(body: StaffActivationStartInput) {
    await mutation.mutateAsync({ body })
  }
  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <Text>{t(($) => $.console.activation.recipient, { email })}</Text>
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
  return queryOptions({
    queryKey: ['staffInvitationRecipient', token],
    queryFn: async ({ signal }) => {
      const { data: recipient } = await staffActivationLookupCreate({
        body: { token },
        signal,
        throwOnError: true,
      })
      return recipient
    },
    gcTime: 0,
    staleTime: 'static',
    retry: false,
  })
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
      pathname === consoleActivationRoute.fullPath ? hash.replace(/^#/, '') : undefined,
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
