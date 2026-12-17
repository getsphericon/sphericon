import { Alert, Button, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { ConnectProviderForm } from '../../../components/sending-setup/ConnectProviderForm.tsx'
import { CreateIntegrationForm } from '../../../components/sending-setup/CreateIntegrationForm.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../components/sending-setup/ProviderHeader.tsx'
import {
  CONNECTED_SENDER_CHANNEL,
  sendingProviderTile,
} from '../../../components/sending-setup/providerSetup.ts'
import { RecoverSetupSave } from '../../../components/sending-setup/RecoverSetupSave.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { useNotify } from '../../../hooks/useNotify.ts'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { can } from '../../../utils/permissions.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

// The page of a Provider before its account is saved (ADR 0299): it connects the account and its
// first sender, or adds a sender to an account the Workspace has at this Provider already. It is
// addressed by the Provider, and by the account once a sender is being added to one, so a reload
// keeps the step.
export function ConnectSendingProviderPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.providerCatalog.loadError)}
    >
      <ConnectSendingProvider />
    </QueryBoundary>
  )
}

function ConnectSendingProvider() {
  const { workspaceId, providerId } = Route.useParams()
  const { t } = useTranslation()
  const kind = useResourceKind('sendingProvider')
  const path = { workspaceId }
  const [{ data: catalog }] = useSuspenseQueries({
    queries: [siteConnectionsCatalogOptions({ path })],
  })
  const provider = catalog.find((entry) => entry.providerId === providerId)
  const tile = provider && sendingProviderTile(provider)
  if (!provider || !tile) {
    return <NotFoundPage />
  }
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={provider.displayName}
      kind={kind}
      logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
    >
      {(workspace) => (
        <Stack>
          <ProviderAbout workspaceId={workspaceId} provider={provider} />
          {can(workspace, 'integrations:manage') ? (
            <ProviderSetup workspaceId={workspaceId} providerId={providerId} />
          ) : (
            <Alert>{t(($) => $.settings.sendingProviders.connect.forbidden)}</Alert>
          )}
        </Stack>
      )}
    </SettingsFrame>
  )
}

function ProviderSetup({ workspaceId, providerId }: { workspaceId: string; providerId: string }) {
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = Route.useNavigate()
  const { account: accountId } = Route.useSearch()
  const path = { workspaceId }
  const [{ data: catalog }, connectionList, { data: senders }] = useSuspenseQueries({
    queries: [
      siteConnectionsCatalogOptions({ path }),
      siteConnectionsListOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const { data: connections } = connectionList
  // The accounts there were when the page opened: one that appears while a save is unconfirmed is
  // the save that was lost.
  const [knownAccounts] = useState(() => new Set(connections.map(({ id }) => id)))
  const [unconfirmed, setUnconfirmed] = useState(false)
  const [newAccount, setNewAccount] = useState(false)
  const provider = catalog.find((entry) => entry.providerId === providerId)
  const tile = provider && sendingProviderTile(provider)
  if (!provider || !tile) {
    return null
  }
  const accounts = connections.filter(
    (record) => record.providerId === providerId && !record.paused,
  )
  const account = accounts.find(({ id }) => id === accountId)
  const toAccount = (connectionId: string) =>
    void navigate({ to: accountRoute.to, params: { workspaceId, connectionId } })

  if (unconfirmed) {
    return (
      <RecoverSetupSave
        candidates={accounts
          .filter(({ id }) => !knownAccounts.has(id))
          .map((record) => ({
            id: record.id,
            name: record.name,
            select: () => {
              setUnconfirmed(false)
              void navigate({ search: { account: record.id } })
            },
          }))}
        loading={connectionList.isFetching}
        failed={connectionList.isRefetchError}
        onCheck={() => void connectionList.refetch()}
        onStartOver={() => setUnconfirmed(false)}
      />
    )
  }

  if (account) {
    return (
      <Stack>
        <Text>{t(($) => $.settings.sendingProviders.addSenderTo, { name: account.name })}</Text>
        <CreateIntegrationForm
          workspaceId={workspaceId}
          tile={tile}
          connectionId={account.id}
          hasActive={senders.some(
            (sender) => sender.channel === CONNECTED_SENDER_CHANNEL[tile] && sender.isDefault,
          )}
          onBack={() => toAccount(account.id)}
          onDone={() => toAccount(account.id)}
          // A reply lost after the save is told on the account's page, whose list of senders shows
          // whether it landed.
          onUnconfirmedSave={() => {
            notify({
              outcome: 'warning',
              title: t(($) => $.settings.sendingProviders.saveUnconfirmed),
              message: t(($) => $.settings.sendingProviders.account.saveUnconfirmed),
            })
            toAccount(account.id)
          }}
        />
      </Stack>
    )
  }

  if (accounts.length > 0 && !newAccount) {
    return (
      <Stack align="start">
        <Text>{t(($) => $.settings.sendingProviders.chooseAccount)}</Text>
        {accounts.map((record) => (
          <ButtonLink
            key={record.id}
            variant="default"
            to={Route.to}
            params={{ workspaceId, providerId }}
            search={{ account: record.id }}
          >
            {record.name}
          </ButtonLink>
        ))}
        <Button onClick={() => setNewAccount(true)}>
          {t(($) => $.settings.sendingProviders.connectAccount)}
        </Button>
      </Stack>
    )
  }

  return (
    <ConnectProviderForm
      workspaceId={workspaceId}
      provider={provider}
      tile={tile}
      accountNames={connections.map(({ name }) => name)}
      hasActive={senders.some(
        (sender) => sender.channel === CONNECTED_SENDER_CHANNEL[tile] && sender.isDefault,
      )}
      onBack={accounts.length > 0 ? () => setNewAccount(false) : undefined}
      onSaved={(saved, next) =>
        next === 'sender' ? void navigate({ search: { account: saved.id } }) : toAccount(saved.id)
      }
      onUnconfirmedSave={() => setUnconfirmed(true)}
    />
  )
}
