import { Alert, Button, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ProofGate, ProofPasswordField } from '../../components/ProofGate.tsx'
import { FormActions } from '../../forms/FormActions.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import type {
  SiteLinkedIdentities,
  SiteLinkedIdentity,
  SiteSigninError,
  SiteSigninProvider,
} from '../../generated/site-orval/models.ts'
import { getSiteAuthSignInProvidersListSuspenseQueryOptions } from '../../generated/site-orval/site-auth/site-auth.ts'
import {
  getSiteIdentitiesListSuspenseQueryOptions,
  useSiteIdentitiesUnlink,
  useSiteIdentitiesLinksCreate,
} from '../../generated/site-orval/site-linked-identities/site-linked-identities.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as securityRoute } from '../../routes/account/security.tsx'
import { SecurityBlock, SecurityRow, SecurityRows, SecuritySection } from './SecuritySection.tsx'

// The account's Linked identities (ADR 0048): one row per Sign-in provider the Instance enabled,
// with Connect while the User has no account of it linked and Disconnect once they have, and a
// Disconnect row for an identity whose provider the Instance no longer offers. Both ask for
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
    queries: [
      getSiteIdentitiesListSuspenseQueryOptions(),
      getSiteAuthSignInProvidersListSuspenseQueryOptions(),
    ],
  })

  const { items } = identities.data
  const enabled = providers.data.items
  if (items.length === 0 && enabled.length === 0) {
    return null
  }

  const disconnect = (identity: SiteLinkedIdentity) => (
    <DisconnectRow key={identity.id} identity={identity} standing={identities.data} />
  )

  return (
    <SecurityBlock title={t(($) => $.signin.linked.title)}>
      {linkError ? (
        <Alert color="red" title={t(($) => $.signin.linked.errorTitle)}>
          {t(($) => $.signin.errors[linkError])}
        </Alert>
      ) : null}
      <SecurityRows
        rows={[
          ...enabled.flatMap((provider) => {
            const linked = items.filter((identity) => identity.provider === provider.name)
            return linked.length > 0
              ? linked.map((identity) => disconnect(identity))
              : [<ConnectRow key={provider.name} provider={provider} standing={identities.data} />]
          }),
          ...items
            .filter((identity) => !enabled.some((provider) => provider.name === identity.provider))
            .map((identity) => disconnect(identity)),
        ]}
      />
    </SecurityBlock>
  )
}

// One Linked identity: Disconnect opens the proof in a modal, and ends the User's other sessions.
function DisconnectRow({
  identity,
  standing,
}: {
  identity: SiteLinkedIdentity
  standing: SiteLinkedIdentities
}) {
  const { t } = useTranslation()
  const disconnect = useActionModal(
    t(($) => $.signin.linked.disconnectTitle),
    (close) => (
      <Stack gap="xs">
        <Text variant="strong">{identity.displayName}</Text>
        <ProofGate
          standing={standing}
          hint={t(($) => $.signin.linked.disconnectProviderLoginHint)}
          returnTo={securityRoute.to}
        >
          {(passwordless) => (
            <DisconnectForm identity={identity} passwordless={passwordless} onClose={close} />
          )}
        </ProofGate>
      </Stack>
    ),
  )
  return (
    <SecurityRow label={identity.displayName}>
      <Button variant="default" size="compact-sm" onClick={disconnect.open}>
        {t(($) => $.signin.linked.disconnect)}
      </Button>
      {disconnect.modal}
    </SecurityRow>
  )
}

// DisconnectForm removes the Linked identity once the proof is given.
function DisconnectForm({
  identity,
  passwordless,
  onClose,
}: {
  identity: SiteLinkedIdentity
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
  const unlink = useSiteIdentitiesUnlink({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.signin.linked.disconnected))
        return onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.signin.linked.disconnectErrorTitle),
          form,
        ),
    },
  })
  async function save(body: typeof form.state.values) {
    await unlink.mutateAsync({ identityId: identity.id, data: body })
  }

  return (
    <SaveForm form={form} pending={unlink.isPending}>
      <Stack>
        <Text size="sm">{t(($) => $.signin.linked.disconnectDescription)}</Text>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} data-autofocus />}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.signin.linked.disconnect)}
          loading={unlink.isPending}
          onCancel={onClose}
        />
      </Stack>
    </SaveForm>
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
      <ProofGate
        standing={standing}
        hint={t(($) => $.signin.linked.providerLoginHint)}
        returnTo={securityRoute.to}
      >
        {(passwordless) => (
          <ConnectForm provider={provider} passwordless={passwordless} onClose={close} />
        )}
      </ProofGate>
    ),
  )
  return (
    <SecurityRow label={provider.displayName}>
      <Button variant="default" size="compact-sm" onClick={connect.open}>
        {t(($) => $.signin.linked.connect)}
      </Button>
      {connect.modal}
    </SecurityRow>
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { currentPassword: '' },
    validators: {
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const start = useSiteIdentitiesLinksCreate({
    mutation: {
      meta: { invalidates: false },
      onSuccess: (data) => window.location.assign(data.redirectUrl),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.signin.linked.errorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: typeof form.state.values) {
    await start.mutateAsync({ data: { provider: provider.name, ...value } })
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
