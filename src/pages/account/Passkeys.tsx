import { Button, Stack, Text } from '@mantine/core'
import { startRegistration } from '@simplewebauthn/browser'
import { useSuspenseQuery, useMutation } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'

import { AddButton } from '../../components/PageHeader.tsx'
import { ProofGate, ProofPasswordField } from '../../components/ProofGate.tsx'
import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { Name as zName } from '../../generated/site-orval/forms.ts'
import type { SitePasskey, SitePasskeyList } from '../../generated/site-orval/models.ts'
import {
  sitePasskeysChallengeCreate,
  sitePasskeysCreate,
  getSitePasskeysListSuspenseQueryOptions,
  useSitePasskeysRename,
  useSitePasskeysRemove,
} from '../../generated/site-orval/site-passkeys/site-passkeys.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as securityRoute } from '../../routes/account/security.tsx'
import { isDeclined } from '../../utils/webauthn.ts'
import { SecurityBlock, SecurityRow, SecurityRows, SecuritySection } from './SecuritySection.tsx'

interface AddPasskey {
  name: string
  currentPassword: string
}

// The browser's side of a registration (ADR 0052): the server's creation options go to the
// authenticator and its answer goes back, with the name and the proof of identity.
async function addPasskey(input: AddPasskey) {
  const begun = await sitePasskeysChallengeCreate()
  const credential = await startRegistration({ optionsJSON: begun.options })
  return sitePasskeysCreate({ ...input, credential: { ...credential } })
}

// AddPasskeyForm names the new Passkey and gives the proof before the browser's authenticator
// answers.
function AddPasskeyForm({ passwordless, onClose }: { passwordless: boolean; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { name: '', currentPassword: '' },
    validators: {
      // A check of the page's own: the server reads the name and the password only at the finish,
      // after the authenticator has made the key, which a refusal then leaves unstored. The name is
      // trimmed as the server reads it (`Name`), so spaces alone are no name either; the password is
      // blank for a User who has none.
      onDynamic: z.object({
        name: zName.trim().min(1),
        currentPassword: passwordless ? z.string() : z.string().min(1),
      }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const add = useMutation({
    mutationFn: addPasskey,
    onSuccess: () => {
      actionFeedback.success(t(($) => $.security.passkeys.added))
      return onClose()
    },
    onError: (error) => {
      if (isDeclined(error)) {
        return
      }
      actionFeedback.error(
        error,
        t(($) => $.security.passkeys.addErrorTitle),
        form,
      )
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: AddPasskey) {
    await add.mutateAsync(value)
  }

  return (
    <SaveForm form={form} pending={add.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.security.passkeys.nameLabel)}
              required
              data-autofocus
              maxLength={zName.maxLength ?? undefined}
            />
          )}
        </form.AppField>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.actions.continue)}
          loading={add.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}

// The User's Passkeys (ADR 0052): the list with its names, dates and last use, and the button that adds
// one in a modal. Adding asks for the proof (ProofGate); the User's sessions all go on.
export function Passkeys() {
  const { t } = useTranslation()
  return (
    <SecuritySection title={t(($) => $.security.passkeys.title)}>
      <PasskeyList />
    </SecuritySection>
  )
}

function PasskeyList() {
  const { t } = useTranslation()
  const data = useSuspenseQuery(getSitePasskeysListSuspenseQueryOptions()).data

  const add = useActionModal(
    t(($) => $.security.passkeys.addButton),
    (close) => (
      <ProofGate
        standing={data}
        hint={t(($) => $.security.passkeys.providerLoginHint)}
        returnTo={securityRoute.to}
      >
        {(passwordless) => <AddPasskeyForm passwordless={passwordless} onClose={close} />}
      </ProofGate>
    ),
  )

  // An Instance served on an IP address has no host name to bind a Passkey to.
  if (!data.available) {
    return null
  }

  return (
    <SecurityBlock
      title={t(($) => $.security.passkeys.title)}
      action={
        <AddButton
          variant="default"
          label={t(($) => $.security.passkeys.addButton)}
          onClick={add.open}
        />
      }
    >
      {data.items.length === 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.security.passkeys.empty)}
        </Text>
      ) : (
        <SecurityRows
          rows={data.items.map((passkey) => (
            <PasskeyRow key={passkey.id} passkey={passkey} standing={data} />
          ))}
        />
      )}
      {add.modal}
    </SecurityBlock>
  )
}

// RenamePasskeyForm gives a Passkey a new name.
function RenamePasskeyForm({ passkey, onClose }: { passkey: SitePasskey; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { name: passkey.name },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const rename = useSitePasskeysRename({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.security.passkeys.renamed))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.security.passkeys.renameErrorTitle),
          form,
        ),
    },
  })
  async function save(body: typeof form.state.values) {
    await rename.mutateAsync({ passkeyId: passkey.id, data: body })
  }

  return (
    <SaveForm form={form} pending={rename.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.security.passkeys.renameLabel)}
              required
              data-autofocus
              maxLength={zName.maxLength ?? undefined}
            />
          )}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.security.passkeys.save)}
          loading={rename.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}

// RemovePasskeyForm removes a Passkey once the proof is given.
function RemovePasskeyForm({
  passkey,
  passwordless,
  onClose,
}: {
  passkey: SitePasskey
  passwordless: boolean
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '' },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const remove = useSitePasskeysRemove({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.security.passkeys.removed))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.security.passkeys.removeErrorTitle),
          form,
        ),
    },
  })
  async function save(body: typeof form.state.values) {
    await remove.mutateAsync({ passkeyId: passkey.id, data: body })
  }

  return (
    <SaveForm form={form} pending={remove.isPending}>
      <Stack>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.security.passkeys.removeButton)}
          loading={remove.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}

// One Passkey of the list: its name, when it was added and its last use, with a rename and a remove, each in a modal.
// Removing asks for the same proof as adding and ends the User's other sessions (ADR 0052).
function PasskeyRow({ passkey, standing }: { passkey: SitePasskey; standing: SitePasskeyList }) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const rename = useActionModal(
    t(($) => $.security.passkeys.renameButton),
    (close) => <RenamePasskeyForm passkey={passkey} onClose={close} />,
  )
  const remove = useActionModal(
    t(($) => $.security.passkeys.removeTitle),
    (close) => (
      <Stack>
        <Text variant="strong">{passkey.name}</Text>
        <Text>{t(($) => $.security.passkeys.removeConfirm)}</Text>
        <ProofGate
          standing={standing}
          hint={t(($) => $.security.passkeys.removeProviderLoginHint)}
          returnTo={securityRoute.to}
        >
          {(passwordless) => (
            <RemovePasskeyForm passkey={passkey} passwordless={passwordless} onClose={close} />
          )}
        </ProofGate>
      </Stack>
    ),
  )

  return (
    <SecurityRow
      label={passkey.name}
      description={[
        t(($) => $.security.passkeys.addedOn, { date: formatDate(passkey.createdAt) }),
        passkey.lastUsedAt
          ? t(($) => $.security.passkeys.lastUsed, { date: formatDate(passkey.lastUsedAt) })
          : t(($) => $.security.passkeys.neverUsed),
      ].join(' · ')}
    >
      <Button variant="default" size="compact-sm" onClick={rename.open}>
        {t(($) => $.security.passkeys.renameButton)}
      </Button>
      <Button variant="default" size="compact-sm" onClick={remove.open}>
        {t(($) => $.security.passkeys.removeButton)}
      </Button>
      {rename.modal}
      {remove.modal}
    </SecurityRow>
  )
}
