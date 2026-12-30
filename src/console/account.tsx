import { Button, Card, DataList, Group, Stack, Text } from '@mantine/core'
import { useRouteContext } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AccountUsername } from '../components/AccountUsername.tsx'
import { AuthenticatorSetup } from '../components/AuthenticatorSetup.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { FormActions } from '../forms/FormActions.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  StaffChangePasswordInput as zStaffChangePasswordInput,
  StaffReplaceAuthenticatorInput as zStaffReplaceAuthenticatorInput,
} from '../generated/staff-orval/forms.ts'
import type { StaffAuthenticatorReplacement } from '../generated/staff-orval/models.ts'
import {
  useStaffMeChangePassword,
  useStaffMeReplaceAuthenticator,
  useStaffMeStartAuthenticatorReplacement,
} from '../generated/staff-orval/staff-member/staff-member.ts'
import { useActionModal } from '../hooks/useActionModal.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as consoleAuthedRoute } from '../routes/console/_authed/route.tsx'

function ChangePasswordForm({ email, onClose }: { email: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '', newPassword: '', code: '' },
    validators: {
      onDynamic: zStaffChangePasswordInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const change = useStaffMeChangePassword({
    mutation: {
      gcTime: 0,
      onSuccess: () => {
        actionFeedback.success(t(($) => $.console.account.passwordChanged))
        onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.profile.passwordErrorTitle),
          form,
        ),
    },
  })
  async function save(body: typeof form.state.values) {
    await change.mutateAsync({ data: body })
  }

  return (
    <SaveForm form={form} pending={change.isPending}>
      <Stack>
        <AccountUsername email={email} />
        <form.AppField name="currentPassword">
          {(field) => (
            <field.PasswordField
              label={t(($) => $.profile.currentPasswordLabel)}
              autoComplete="current-password"
              data-autofocus
              required
            />
          )}
        </form.AppField>
        <form.AppField name="newPassword">
          {(field) => (
            <field.PasswordField
              label={t(($) => $.profile.newPasswordLabel)}
              autoComplete="new-password"
              required
            />
          )}
        </form.AppField>
        <form.AppField name="code">
          {(field) => (
            <field.OneTimeCodeField
              label={t(($) => $.console.account.currentCode)}
              description={t(($) => $.console.account.freshCode)}
            />
          )}
        </form.AppField>
        <Text variant="description">{t(($) => $.console.account.sessionNotice)}</Text>
        <FormActions loading={change.isPending} onCancel={onClose} />
      </Stack>
    </SaveForm>
  )
}

function ConfirmReplacementForm({
  email,
  replacement,
  onClose,
}: {
  email: string
  replacement: StaffAuthenticatorReplacement
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '', code: '', newCode: '' },
    validators: {
      onDynamic: zStaffReplaceAuthenticatorInput.pick({
        currentPassword: true,
        code: true,
        newCode: true,
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const replace = useStaffMeReplaceAuthenticator({
    mutation: {
      gcTime: 0,
      onSuccess: () => {
        actionFeedback.success(t(($) => $.console.account.authenticatorChanged))
        onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.account.authenticatorError),
          form,
        ),
    },
  })
  async function save(proof: typeof form.state.values) {
    await replace.mutateAsync({ data: { ...proof, challenge: replacement.challenge } })
  }

  return (
    <Stack>
      <Text variant="description">{t(($) => $.console.login.enrolmentDescription)}</Text>
      <AuthenticatorSetup uri={replacement.enrolment.uri} secret={replacement.enrolment.secret} />
      <SaveForm form={form} pending={replace.isPending}>
        <Stack>
          <AccountUsername email={email} />
          <form.AppField name="currentPassword">
            {(field) => (
              <field.PasswordField
                label={t(($) => $.profile.currentPasswordLabel)}
                autoComplete="current-password"
                required
              />
            )}
          </form.AppField>
          <form.AppField name="code">
            {(field) => (
              <field.OneTimeCodeField
                label={t(($) => $.console.account.currentCode)}
                description={t(($) => $.console.account.freshCode)}
              />
            )}
          </form.AppField>
          <form.AppField name="newCode">
            {(field) => <field.OneTimeCodeField label={t(($) => $.console.account.newCode)} />}
          </form.AppField>
          <Text variant="description">{t(($) => $.console.account.sessionNotice)}</Text>
          <FormActions loading={replace.isPending} onCancel={onClose} />
        </Stack>
      </SaveForm>
    </Stack>
  )
}

function ReplaceAuthenticatorForm({ email, onClose }: { email: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const start = useStaffMeStartAuthenticatorReplacement({
    mutation: {
      gcTime: 0,
      meta: { invalidates: false },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.account.startReplacementError),
        ),
    },
  })
  if (start.data) {
    return <ConfirmReplacementForm email={email} replacement={start.data} onClose={onClose} />
  }
  return (
    <Stack>
      <Text variant="description">{t(($) => $.console.account.replacementDescription)}</Text>
      <Group justify="flex-end">
        <Button variant="default" onClick={onClose}>
          {t(($) => $.actions.cancel)}
        </Button>
        <Button onClick={() => start.mutate()} loading={start.isPending}>
          {t(($) => $.console.account.startReplacement)}
        </Button>
      </Group>
    </Stack>
  )
}

export function ConsoleAccountPage() {
  const { t } = useTranslation()
  const { staff } = useRouteContext({ from: consoleAuthedRoute.id })
  const password = useActionModal(
    t(($) => $.profile.passwordSectionTitle),
    (close) => <ChangePasswordForm email={staff.email} onClose={close} />,
  )
  const authenticator = useActionModal(
    t(($) => $.console.account.replaceAuthenticator),
    (close) => <ReplaceAuthenticatorForm email={staff.email} onClose={close} />,
  )

  return (
    <Stack maw={720}>
      <PageHeader title={t(($) => $.console.account.title)} />
      <Card withBorder>
        <DataList>
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.console.login.emailLabel)}</DataList.ItemLabel>
            <DataList.ItemValue>{staff.email}</DataList.ItemValue>
          </DataList.Item>
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.console.login.passwordLabel)}</DataList.ItemLabel>
            <DataList.ItemValue>
              <Button variant="default" onClick={password.open}>
                {t(($) => $.profile.passwordSectionTitle)}
              </Button>
            </DataList.ItemValue>
          </DataList.Item>
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.console.account.authenticator)}</DataList.ItemLabel>
            <DataList.ItemValue>
              <Group>
                <Text size="sm">{t(($) => $.console.account.authenticatorActive)}</Text>
                <Button variant="default" onClick={authenticator.open}>
                  {t(($) => $.console.account.replaceAuthenticator)}
                </Button>
              </Group>
            </DataList.ItemValue>
          </DataList.Item>
        </DataList>
      </Card>
      {password.modal}
      {authenticator.modal}
    </Stack>
  )
}
