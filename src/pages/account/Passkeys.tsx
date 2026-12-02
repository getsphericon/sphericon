import { Button, Group, Stack, Text, TextInput } from '@mantine/core'
import { useForm } from '@mantine/form'
import { startRegistration } from '@simplewebauthn/browser'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import {
  sitePasskeysListOptions,
  sitePasskeysListQueryKey,
  sitePasskeysRemoveMutation,
  sitePasskeysRenameMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import {
  sitePasskeysBeginRegistration,
  sitePasskeysFinishRegistration,
} from '../../generated/site/sdk.gen.ts'
import type { SitePasskey, SitePasskeyList } from '../../generated/site/types.gen.ts'
import { zName } from '../../generated/site/zod.gen.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { FormActions } from './FormActions.tsx'
import { proofOf } from './proof.ts'
import { ProofGate, ProofPasswordField } from './ProofGate.tsx'
import { SecuritySection } from './SecuritySection.tsx'

interface AddPasskey {
  name: string
  currentPassword: string
}

// The browser's side of a registration (ADR 0052): the server's creation options go to the
// authenticator and its answer goes back, with the name and the proof of identity.
async function addPasskey({ name, currentPassword }: AddPasskey, passwordless: boolean) {
  const begun = await sitePasskeysBeginRegistration({ throwOnError: true })
  const credential = await startRegistration({ optionsJSON: begun.data.options })
  return sitePasskeysFinishRegistration({
    body: { name, credential: { ...credential }, ...proofOf(passwordless, currentPassword) },
    throwOnError: true,
  })
}

// AddPasskeyForm names the new Passkey and gives the proof before the browser's authenticator
// answers.
function AddPasskeyForm({ passwordless, onClose }: { passwordless: boolean; onClose: () => void }) {
  const { t } = useTranslation()
  const form = useForm({ initialValues: { name: '', currentPassword: '' } })
  const add = useResourceMutation({
    mutation: {
      mutationFn: async (input: AddPasskey) => addPasskey(input, passwordless),
    },
    invalidate: [sitePasskeysListQueryKey()],
    successMessage: t(($) => $.security.passkeys.added),
    errorTitle: t(($) => $.security.passkeys.addErrorTitle),
    onDone: onClose,
  })

  return (
    <form onSubmit={form.onSubmit((v) => add.mutate(v))}>
      <Stack>
        <TextInput
          label={t(($) => $.security.passkeys.nameLabel)}
          required
          data-autofocus
          maxLength={zName.maxLength ?? undefined}
          {...form.getInputProps('name')}
        />
        <ProofPasswordField
          passwordless={passwordless}
          {...form.getInputProps('currentPassword')}
        />
        <FormActions
          submitLabel={t(($) => $.actions.continue)}
          loading={add.isPending}
          onCancel={onClose}
        />
      </Stack>
    </form>
  )
}

// The User's Passkeys (ADR 0052): the list with its names and last use, and the button that adds
// one in a modal. Adding asks for the proof (ProofGate); a successful add ends the User's other
// sessions.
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
  const data = useSuspenseQuery(sitePasskeysListOptions()).data

  const add = useActionModal(
    t(($) => $.security.passkeys.addButton),
    (close) => (
      <ProofGate standing={data} hint={t(($) => $.security.passkeys.providerLoginHint)}>
        {(passwordless) => <AddPasskeyForm passwordless={passwordless} onClose={close} />}
      </ProofGate>
    ),
  )

  // An Instance served on an IP address has no host name to bind a Passkey to.
  if (!data.available) {
    return null
  }

  return (
    <Stack>
      <PageHeader order={4} title={t(($) => $.security.passkeys.title)}>
        <AddButton label={t(($) => $.security.passkeys.addButton)} onClick={add.open} />
      </PageHeader>
      {data.items.length === 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.security.passkeys.empty)}
        </Text>
      ) : null}
      {data.items.map((passkey) => (
        <PasskeyRow key={passkey.id} passkey={passkey} standing={data} />
      ))}
      {add.modal}
    </Stack>
  )
}

// RenamePasskeyForm gives a Passkey a new name.
function RenamePasskeyForm({ passkey, onClose }: { passkey: SitePasskey; onClose: () => void }) {
  const { t } = useTranslation()
  const form = useForm({ initialValues: { name: passkey.name } })
  const rename = useResourceMutation({
    mutation: sitePasskeysRenameMutation(),
    successMessage: t(($) => $.security.passkeys.renamed),
    errorTitle: t(($) => $.security.passkeys.renameErrorTitle),
    onDone: onClose,
  })

  return (
    <form
      onSubmit={form.onSubmit((v) =>
        rename.mutate({ path: { id: passkey.id }, body: { name: v.name } }),
      )}
    >
      <Stack>
        <TextInput
          label={t(($) => $.security.passkeys.renameLabel)}
          required
          data-autofocus
          maxLength={zName.maxLength ?? undefined}
          {...form.getInputProps('name')}
        />
        <FormActions
          submitLabel={t(($) => $.security.passkeys.save)}
          loading={rename.isPending}
          onCancel={onClose}
        />
      </Stack>
    </form>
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
  const { t } = useTranslation()
  const form = useForm({ initialValues: { currentPassword: '' } })
  const remove = useResourceMutation({
    mutation: sitePasskeysRemoveMutation(),
    successMessage: t(($) => $.security.passkeys.removed),
    errorTitle: t(($) => $.security.passkeys.removeErrorTitle),
    onDone: onClose,
  })

  return (
    <form
      onSubmit={form.onSubmit((v) =>
        remove.mutate({
          path: { id: passkey.id },
          body: proofOf(passwordless, v.currentPassword),
        }),
      )}
    >
      <Stack>
        <ProofPasswordField
          passwordless={passwordless}
          data-autofocus
          {...form.getInputProps('currentPassword')}
        />
        <FormActions
          submitLabel={t(($) => $.security.passkeys.removeButton)}
          destructive
          loading={remove.isPending}
          onCancel={onClose}
        />
      </Stack>
    </form>
  )
}

// One Passkey of the list: its name and last use, with a rename and a remove, each in a modal.
// Removing asks for the same proof as adding and ends the User's other sessions (ADR 0052).
function PasskeyRow({ passkey, standing }: { passkey: SitePasskey; standing: SitePasskeyList }) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const rename = useActionModal(
    t(($) => $.security.passkeys.renameButton),
    (close) => <RenamePasskeyForm passkey={passkey} onClose={close} />,
  )
  const remove = useActionModal(
    t(($) => $.security.passkeys.removeButton),
    (close) => (
      <Stack>
        <Text>{t(($) => $.security.passkeys.removeConfirm, { name: passkey.name })}</Text>
        <ProofGate standing={standing} hint={t(($) => $.security.passkeys.removeProviderLoginHint)}>
          {(passwordless) => (
            <RemovePasskeyForm passkey={passkey} passwordless={passwordless} onClose={close} />
          )}
        </ProofGate>
      </Stack>
    ),
  )

  return (
    <>
      <Group justify="space-between">
        <Stack gap={0}>
          <Text>{passkey.name}</Text>
          <Text size="sm" c="dimmed">
            {passkey.lastUsedAt
              ? t(($) => $.security.passkeys.lastUsed, {
                  date: formatDate(passkey.lastUsedAt),
                })
              : t(($) => $.security.passkeys.neverUsed)}
          </Text>
        </Stack>
        <Group>
          <Button variant="subtle" onClick={rename.open}>
            {t(($) => $.security.passkeys.renameButton)}
          </Button>
          <Button variant="subtle" color="red" onClick={remove.open}>
            {t(($) => $.security.passkeys.removeButton)}
          </Button>
        </Group>
      </Group>
      {rename.modal}
      {remove.modal}
    </>
  )
}
