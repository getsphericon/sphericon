import { Alert, Button, Group, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteAuthSigninProvidersOptions,
  siteIdentitiesLinkMutation,
  siteIdentitiesListOptions,
  siteIdentitiesUnlinkMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteLinkedIdentities,
  SiteLinkedIdentity,
  SiteSigninError,
  SiteSigninProvider,
} from '../../generated/site/types.gen.ts'
import { zSiteIdentityLinkInput } from '../../generated/site/zod.gen.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { FormActions } from './FormActions.tsx'
import { ProofGate, ProofPasswordField } from './ProofGate.tsx'
import { proofPassword } from './proofPassword.ts'
import { SecuritySection } from './SecuritySection.tsx'

// The account's Linked identities (ADR 0048): one row per Sign-in provider the Instance enabled,
// with Connect while the User has no account of it linked and Disconnect once they have, and a
// Disconnect row for an identity whose provider the Instance no longer offers. Connecting asks for
// the same proof as adding a Passkey (ProofGate, ADR 0176). Nothing is shown on an Instance with no
// provider and an account with no identity, so the title is part of what loads.
interface LinkedIdentitiesProps {
  // Why a link just made did not succeed, which the provider's callback put on the security page.
  linkError: SiteSigninError | undefined
}

export function LinkedIdentities({ linkError }: LinkedIdentitiesProps) {
  const { t } = useTranslation()
  return (
    <SecuritySection title={t(($) => $.signin.linked.title)}>
      <IdentityList linkError={linkError} />
    </SecuritySection>
  )
}

function IdentityList({ linkError }: LinkedIdentitiesProps) {
  const { t } = useTranslation()
  // Both lists are fetched at once rather than one after the other.
  const [identities, providers] = useSuspenseQueries({
    queries: [siteIdentitiesListOptions(), siteAuthSigninProvidersOptions()],
  })
  const confirm = useConfirmation()
  const unlink = useResourceMutation({
    mutation: siteIdentitiesUnlinkMutation(),
    successMessage: t(($) => $.signin.linked.disconnected),
    errorTitle: t(($) => $.signin.linked.disconnectErrorTitle),
  })

  const { items } = identities.data
  const enabled = providers.data.items
  if (items.length === 0 && enabled.length === 0) {
    return null
  }

  const disconnect = (identity: SiteLinkedIdentity) => (
    <Group key={identity.id} justify="space-between">
      <Text>{identity.displayName}</Text>
      <Button
        variant="default"
        loading={unlink.isPending && unlink.variables.path.id === identity.id}
        onClick={() =>
          confirm({
            title: t(($) => $.signin.linked.disconnectTitle, { name: identity.displayName }),
            description: t(($) => $.signin.linked.disconnectDescription),
            confirmLabel: t(($) => $.signin.linked.disconnect),
            onConfirm: () => unlink.mutate({ path: { id: identity.id } }),
          })
        }
      >
        {t(($) => $.signin.linked.disconnect)}
      </Button>
    </Group>
  )

  return (
    <Stack>
      <Title order={4}>{t(($) => $.signin.linked.title)}</Title>
      {linkError ? (
        <Alert color="red" title={t(($) => $.signin.linked.errorTitle)}>
          {t(($) => $.signin.errors[linkError])}
        </Alert>
      ) : null}
      {enabled.map((provider) => {
        const linked = items.filter((identity) => identity.provider === provider.name)
        return linked.length > 0 ? (
          linked.map((identity) => disconnect(identity))
        ) : (
          <ConnectRow key={provider.name} provider={provider} standing={identities.data} />
        )
      })}
      {items
        .filter((identity) => !enabled.some((provider) => provider.name === identity.provider))
        .map((identity) => disconnect(identity))}
    </Stack>
  )
}

// One provider the User has no account of linked: Connect opens the proof in a modal.
function ConnectRow({
  provider,
  standing,
}: {
  provider: SiteSigninProvider
  standing: SiteLinkedIdentities
}) {
  const { t } = useTranslation()
  const connect = useActionModal(
    t(($) => $.signin.linked.connectTitle, { provider: provider.displayName }),
    (close) => (
      <ProofGate standing={standing} hint={t(($) => $.signin.linked.providerLoginHint)}>
        {(passwordless) => (
          <ConnectForm provider={provider} passwordless={passwordless} onClose={close} />
        )}
      </ProofGate>
    ),
  )
  return (
    <>
      <Group justify="space-between">
        <Text>{provider.displayName}</Text>
        <Button variant="default" onClick={connect.open}>
          {t(($) => $.signin.linked.connect)}
        </Button>
      </Group>
      {connect.modal}
    </>
  )
}

// ConnectForm gives the proof and starts the link: the server answers the provider's URL, which
// the browser follows; the provider sends it back to the security page.
function ConnectForm({
  provider,
  passwordless,
  onClose,
}: {
  provider: SiteSigninProvider
  passwordless: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '' },
    validators: {
      onChange: zSiteIdentityLinkInput.pick({ currentPassword: true }).extend({
        currentPassword: proofPassword(zSiteIdentityLinkInput.shape.currentPassword, passwordless),
      }),
    },
    onSubmit: ({ value }) => save(value),
  })
  const start = useResourceMutation({
    mutation: siteIdentitiesLinkMutation(),
    // A link only begins here: nothing changes until the provider sends the browser back.
    invalidate: false,
    errorTitle: t(($) => $.signin.linked.errorTitle),
    form,
    onDone: (data) => window.location.assign(data.redirectUrl),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(value: typeof form.state.values) {
    start.mutate({ body: { provider: provider.name, ...value } })
  }

  return (
    <SaveForm form={form} pending={start.isPending}>
      <Stack>
        <Text size="sm">
          {t(($) => $.signin.linked.connectDescription, { provider: provider.displayName })}
        </Text>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.actions.continue)}
          loading={start.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
  )
}
