import { Button, Card, DataList, Group, Stack, Text } from '@mantine/core'
import { useRouteContext } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { AuthenticatorSetup } from '../components/AuthenticatorSetup.tsx'
import { PageHeader } from '../components/PageHeader.tsx'
import { FormActions } from '../forms/FormActions.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import {
  staffMeChangePasswordMutation,
  staffMeReplaceAuthenticatorMutation,
  staffMeStartAuthenticatorReplacementMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import type { StaffAuthenticatorReplacement } from '../generated/staff/types.gen.ts'
import {
  zStaffChangePasswordInput,
  zStaffReplaceAuthenticatorInput,
} from '../generated/staff/zod.gen.ts'
import { useActionModal } from '../hooks/useActionModal.tsx'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { Route as consoleAuthedRoute } from '../routes/console/_authed/route.tsx'

function ChangePasswordForm({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '', newPassword: '', code: '' },
    validators: {
      onDynamic: zStaffChangePasswordInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const change = useResourceMutation({
    mutation: { ...staffMeChangePasswordMutation(), gcTime: 0 },
    form,
    successMessage: t(($) => $.console.account.passwordChanged),
    errorTitle: t(($) => $.profile.passwordErrorTitle),
  })
  async function save(body: typeof form.state.values) {
    await change.mutateAsync({ body })
  }

  return (
    <SaveForm form={form} pending={change.isPending}>
      <Stack>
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
  replacement,
  onClose,
}: {
  replacement: StaffAuthenticatorReplacement
  onClose: () => void
}) {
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
  const replace = useResourceMutation({
    mutation: { ...staffMeReplaceAuthenticatorMutation(), gcTime: 0 },
    form,
    successMessage: t(($) => $.console.account.authenticatorChanged),
    errorTitle: t(($) => $.console.account.authenticatorError),
  })
  async function save(proof: typeof form.state.values) {
    await replace.mutateAsync({ body: { ...proof, challenge: replacement.challenge } })
  }

  return (
    <Stack>
      <Text variant="description">{t(($) => $.console.login.enrolmentDescription)}</Text>
      <AuthenticatorSetup uri={replacement.enrolment.uri} secret={replacement.enrolment.secret} />
      <SaveForm form={form} pending={replace.isPending}>
        <Stack>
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

function ReplaceAuthenticatorForm({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const start = useResourceMutation({
    mutation: { ...staffMeStartAuthenticatorReplacementMutation(), gcTime: 0 },
    invalidate: false,
    errorTitle: t(($) => $.console.account.startReplacementError),
  })
  if (start.data) {
    return <ConfirmReplacementForm replacement={start.data} onClose={onClose} />
  }
  return (
    <Stack>
      <Text variant="description">{t(($) => $.console.account.replacementDescription)}</Text>
      <Group justify="flex-end">
        <Button variant="default" onClick={onClose}>
          {t(($) => $.actions.cancel)}
        </Button>
        <Button onClick={() => start.mutate({})} loading={start.isPending}>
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
    (close) => <ChangePasswordForm onClose={close} />,
  )
  const authenticator = useActionModal(
    t(($) => $.console.account.replaceAuthenticator),
    (close) => <ReplaceAuthenticatorForm onClose={close} />,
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
