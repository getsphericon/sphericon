import { Alert, Button, Divider, Group, Stack, Text } from '@mantine/core'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSecondFactorGetStatusOptions,
  siteUserDeleteUserLinkMutation,
  siteUserDeleteUserMutation,
  siteWorkspacesListDeletedOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteDeleteUserInput, zSiteDeleteUserLinkInput } from '../../generated/site/zod.gen.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as loginRoute } from '../../routes/login.tsx'
import { FormActions } from './FormActions.tsx'
import { proofPassword } from './proofPassword.ts'

// SoleOwnedWindowAlert warns that a Workspace in its deletion window, whose only Owner the
// User is, can no longer be restored once the User is gone (User deletion, ADR 0050). Nothing
// is shown when there is no such Workspace.
function SoleOwnedWindowAlert() {
  const { t } = useTranslation()
  const deletedQuery = useQuery(siteWorkspacesListDeletedOptions())
  const doomed = (deletedQuery.data ?? []).filter((workspace) => workspace.onlyOwner)
  if (doomed.length === 0) {
    return null
  }
  return (
    <Alert color="yellow">
      {t(($) => $.profile.deleteUserWindowWarning, {
        workspaces: doomed.map((workspace) => workspace.name).join(', '),
      })}
    </Alert>
  )
}

// DeleteUserForm finishes the deletion of the signed-in User: the typed email, the proof (the
// password, or the `token` of the mailed link of a User with no password) and, with a Second
// factor, a code, under the warning that nothing comes back. It lands on the login screen once
// the User is gone. onCancel, when given, adds a Cancel button. The fields it does not show go
// blank, which the server reads as not given.
export function DeleteUserForm({ token, onCancel }: { token?: string; onCancel?: () => void }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const statusQuery = useQuery(siteSecondFactorGetStatusOptions())
  const form = useAppForm({
    defaultValues: { email: '', currentPassword: '', code: '' },
    // The fields the form holds, all of them always there: the server reads a blank one as not
    // given. A blank password or code is refused here, not sent: the password shows without a
    // link's token, the code with a Second factor.
    validators: {
      onChange: zSiteDeleteUserInput
        .pick({ email: true, currentPassword: true, code: true })
        .required()
        .extend({
          currentPassword: proofPassword(
            zSiteDeleteUserInput.shape.currentPassword,
            token !== undefined,
          ),
          code: statusQuery.data?.enabled
            ? zSiteDeleteUserInput.shape.code.unwrap().min(1)
            : zSiteDeleteUserInput.shape.code.unwrap(),
        }),
    },
    onSubmit: ({ value }) => save(value),
  })

  const deleteUser = useResourceMutation({
    mutation: siteUserDeleteUserMutation(),
    // The session ends: nothing of it is refreshed, the cache is cleared below.
    invalidate: false,
    errorTitle: t(($) => $.profile.deleteUserErrorTitle),
    form,
    onDone: async () => {
      queryClient.clear()
      await navigate({ to: loginRoute.to })
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: typeof form.state.values) {
    deleteUser.mutate({ body: { ...value, ...(token === undefined ? {} : { token }) } })
  }

  const status = statusQuery.data
  if (!status) {
    return null
  }

  return (
    <SaveForm form={form} pending={deleteUser.isPending}>
      <Stack>
        <Alert color="red" variant="light">
          {t(($) => $.profile.deleteUserConfirm)}
        </Alert>
        <SoleOwnedWindowAlert />
        <form.AppField name="email">
          {(field) => (
            <field.TextField
              label={t(($) => $.profile.deleteUserEmailLabel)}
              type="email"
              required
              data-autofocus
            />
          )}
        </form.AppField>
        {token === undefined ? (
          <form.AppField name="currentPassword">
            {(field) => (
              <field.PasswordField label={t(($) => $.profile.deleteUserPasswordLabel)} required />
            )}
          </form.AppField>
        ) : null}
        {status.enabled ? (
          <form.AppField name="code">
            {(field) => (
              <field.TextField label={t(($) => $.profile.deleteUserCodeLabel)} required />
            )}
          </form.AppField>
        ) : null}
        <FormActions
          submitLabel={t(($) => $.profile.deleteUserButton)}
          loading={deleteUser.isPending}
          destructive
          onCancel={onCancel}
        />
      </Stack>
    </SaveForm>
  )
}

// DeleteUserLinkForm asks, for a User with no password, for a one-time link to their Verified
// email that finishes the deletion on the confirm page.
function DeleteUserLinkForm({ onCancel, onSent }: { onCancel: () => void; onSent: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { email: '' },
    validators: { onChange: zSiteDeleteUserLinkInput },
    onSubmit: ({ value }) => save(value),
  })

  const requestLink = useResourceMutation({
    mutation: siteUserDeleteUserLinkMutation(),
    errorTitle: t(($) => $.profile.deleteUserLinkErrorTitle),
    successMessage: t(($) => $.profile.deleteUserLinkSent),
    form,
    onDone: onSent,
  })
  function save(body: typeof form.state.values) {
    requestLink.mutate({ body })
  }

  return (
    <SaveForm form={form} pending={requestLink.isPending}>
      <Stack>
        <SoleOwnedWindowAlert />
        <form.AppField name="email">
          {(field) => (
            <field.TextField
              label={t(($) => $.profile.deleteUserEmailLabel)}
              type="email"
              required
              data-autofocus
            />
          )}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.profile.deleteUserLinkButton)}
          loading={requestLink.isPending}
          destructive
          onCancel={onCancel}
        />
      </Stack>
    </SaveForm>
  )
}

// DeleteUserSection erases the User at once (User deletion, ADR 0050): a button that opens the
// form in a modal, the typed email, the password and, with a Second factor, a code. A Workspace
// waiting for erasure that the User solely owns is named, since it can no longer be restored
// afterwards. A User with no password asks there for a one-time link to their Verified email
// instead of typing a password; the link lands on the confirm page.
export function DeleteUserSection() {
  const { t } = useTranslation()
  const statusQuery = useQuery(siteSecondFactorGetStatusOptions())
  const passwordSet = statusQuery.data?.passwordSet
  const { open, modal } = useActionModal(
    t(($) => $.profile.deleteUserTitle),
    (close) =>
      passwordSet ? (
        <DeleteUserForm onCancel={close} />
      ) : (
        <DeleteUserLinkForm onCancel={close} onSent={close} />
      ),
  )

  if (passwordSet === undefined) {
    return null
  }

  return (
    <Stack maw={420}>
      <Divider label={t(($) => $.profile.deleteUserSectionTitle)} />
      <Text size="sm" c="dimmed">
        {passwordSet
          ? t(($) => $.profile.deleteUserDescription)
          : t(($) => $.profile.deleteUserLinkDescription)}
      </Text>
      <Group justify="flex-end">
        <Button color="red" variant="light" onClick={open}>
          {t(($) => $.profile.deleteUserButton)}
        </Button>
      </Group>
      {modal}
    </Stack>
  )
}
