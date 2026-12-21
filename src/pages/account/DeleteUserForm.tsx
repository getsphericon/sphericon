import { Alert, Button, Divider, Group, Stack, Text } from '@mantine/core'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SitePasswordProofInput as zSitePasswordProofInput } from '../../generated/site-orval/forms.ts'
import { getSiteSecondFactorGetStatusQueryOptions } from '../../generated/site-orval/site-second-factor/site-second-factor.ts'
import {
  getSiteUserGetMeQueryOptions,
  useSiteUserPasswordProofsCreate,
  useSiteUserDeletionLinkProofsCreate,
  useSiteUserDeleteMe,
  useSiteUserDeletionLinksCreate,
} from '../../generated/site-orval/site-user/site-user.ts'
import { getSiteWorkspaceDeletionsListQueryOptions } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as loginRoute } from '../../routes/sign-in.tsx'

// SoleOwnedWindowAlert warns that a Workspace in its deletion window, whose only Owner the
// User is, can no longer be restored once the User is gone (User deletion, ADR 0050). Nothing
// is shown when there is no such Workspace.
function SoleOwnedWindowAlert() {
  const { t } = useTranslation()
  const deletedQuery = useQuery(getSiteWorkspaceDeletionsListQueryOptions())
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

// typedEmail is the schema of the email typed to confirm a deletion: the User's own address, which
// only this dialog checks (ADR 0330). Case and surrounding spaces do not matter.
function typedEmail(own: string, message: string) {
  return z
    .string()
    .refine((typed) => typed.trim().toLowerCase() === own.trim().toLowerCase(), { error: message })
}

// DeleteUserForm finishes the deletion of the signed-in User: the typed email, which only the
// form checks, the proof (the password, or the `token` of the mailed link of a User with no
// password) and, with a Second factor, a code, under the warning that nothing comes back. The proof
// is sent first and puts a fresh proof in the session, then `DELETE /me` deletes (ADR 0176). It
// lands on the login screen once the User is gone. onCancel, when given, adds a Cancel button.
// The fields it does not show go blank, which the server reads as not given.
export function DeleteUserForm({ token, onCancel }: { token?: string; onCancel?: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const statusQuery = useQuery(getSiteSecondFactorGetStatusQueryOptions())
  const meQuery = useQuery(getSiteUserGetMeQueryOptions())
  const email = meQuery.data?.email ?? ''
  // The form holds every field, a blank one standing for none, as the server reads it: the proof's
  // own fields as the contract has them (the password only where the password proves), and the
  // typed email, which only this form checks. `required()` types the contract's optional code as
  // the form holds it and adds no check.
  const proofSchema = (
    token === undefined
      ? zSitePasswordProofInput
      : zSitePasswordProofInput.extend({ currentPassword: z.string() })
  ).required()
  const form = useAppForm({
    defaultValues: { email: '', currentPassword: '', code: '' },
    validators: {
      onDynamic: proofSchema.extend({
        email: typedEmail(
          email,
          t(($) => $.profile.deleteUserEmailMismatch),
        ),
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })

  const provePassword = useSiteUserPasswordProofsCreate({
    mutation: {
      meta: { invalidates: false },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.profile.deleteUserErrorTitle),
          form,
        ),
    },
  })
  const proveLink = useSiteUserDeletionLinkProofsCreate({
    mutation: {
      meta: { invalidates: false },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.profile.deleteUserErrorTitle),
          form,
        ),
    },
  })
  const deleteUser = useSiteUserDeleteMe({
    mutation: {
      meta: { invalidates: false },
      onSuccess: async () => {
        queryClient.clear()
        await navigate({ to: loginRoute.to })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.profile.deleteUserErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutations each name the other: a function declaration is hoisted.
  async function save(value: typeof form.state.values) {
    if (token === undefined) {
      await provePassword.mutateAsync({
        data: { currentPassword: value.currentPassword, code: value.code },
      })
    } else {
      await proveLink.mutateAsync({ data: { token, code: value.code } })
    }
    await deleteUser.mutateAsync()
  }

  const status = statusQuery.data
  if (!status || meQuery.data === undefined) {
    return null
  }

  return (
    <SaveForm
      form={form}
      pending={deleteUser.isPending || provePassword.isPending || proveLink.isPending}
    >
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
          loading={deleteUser.isPending || provePassword.isPending || proveLink.isPending}
          onCancel={onCancel}
        />
      </Stack>
    </SaveForm>
  )
}

// DeleteUserLinkForm asks, for a User with no password, for a one-time link to their Verified
// email that finishes the deletion on the confirm page. The typed email is checked here alone.
function DeleteUserLinkForm({ onCancel, onSent }: { onCancel: () => void; onSent: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const meQuery = useQuery(getSiteUserGetMeQueryOptions())
  const form = useAppForm({
    defaultValues: { email: '' },
    validators: {
      onDynamic: z.object({
        email: typedEmail(
          meQuery.data?.email ?? '',
          t(($) => $.profile.deleteUserEmailMismatch),
        ),
      }),
      onSubmitAsync: async ({ formApi }): Promise<Refused> => refusedBy(formApi, save()),
    },
  })

  const requestLink = useSiteUserDeletionLinksCreate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.profile.deleteUserLinkSent))
        return onSent()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.profile.deleteUserLinkErrorTitle),
          form,
        ),
    },
  })
  async function save() {
    await requestLink.mutateAsync()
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
  const statusQuery = useQuery(getSiteSecondFactorGetStatusQueryOptions())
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
    <Stack>
      <Divider label={t(($) => $.profile.deleteUserSectionTitle)} />
      <Text size="sm" c="dimmed">
        {passwordSet
          ? t(($) => $.profile.deleteUserDescription)
          : t(($) => $.profile.deleteUserLinkDescription)}
      </Text>
      <Group justify="flex-end">
        <Button variant="light" onClick={open}>
          {t(($) => $.profile.deleteUserButton)}
        </Button>
      </Group>
      {modal}
    </Stack>
  )
}
