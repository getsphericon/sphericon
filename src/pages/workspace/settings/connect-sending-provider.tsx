import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { ConnectProviderForm } from '../../../components/sending-setup/ConnectProviderForm.tsx'
import { CreateIntegrationForm } from '../../../components/sending-setup/CreateIntegrationForm.tsx'
import {
  ProviderAbout,
  SendingProviderLogo,
} from '../../../components/sending-setup/ProviderHeader.tsx'
import {
  sendingProviderTile,
  unsupportedSenderChannel,
} from '../../../components/sending-setup/providerSetup.ts'
import type { ConnectTile } from '../../../components/sending-setup/providerSetup.ts'
import { RecoverSetupSave } from '../../../components/sending-setup/RecoverSetupSave.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteProviderCatalogEntry } from '../../../generated/site/types.gen.ts'
import { useNotify } from '../../../hooks/useNotify.ts'
import { Route as providersRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { can } from '../../../utils/permissions.ts'
import { accountSenders, hasDefaultSender } from './accountSenders.ts'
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
  const unsupported = provider !== undefined && unsupportedSenderChannel(provider) !== undefined
  if (!provider || (!tile && !unsupported)) {
    return <NotFoundPage />
  }
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={
        tile === 'connectedTelegram'
          ? t(($) => $.settings.connections.addTelegram)
          : provider.displayName
      }
      kind={kind}
      logo={<SendingProviderLogo provider={provider} workspaceId={workspaceId} />}
    >
      {(workspace) => (
        <Stack>
          <ProviderAbout workspaceId={workspaceId} provider={provider} />
          {tile && can(workspace, 'integrations:manage') && (
            <ProviderSetup workspaceId={workspaceId} provider={provider} tile={tile} />
          )}
          {tile && !can(workspace, 'integrations:manage') && (
            <Alert>{t(($) => $.settings.sendingProviders.connect.forbidden)}</Alert>
          )}
          {!tile && <Alert>{t(($) => $.settings.providerCatalog.unsupported)}</Alert>}
        </Stack>
      )}
    </SettingsFrame>
  )
}

function ProviderSetup({
  workspaceId,
  provider,
  tile,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  tile: ConnectTile
}) {
  const { providerId } = provider
  const { t } = useTranslation()
  const notify = useNotify()
  const navigate = Route.useNavigate()
  const { account: accountId } = Route.useSearch()
  const path = { workspaceId }
  const [connectionList, { data: senders }] = useSuspenseQueries({
    queries: [siteConnectionsListOptions({ path }), siteIntegrationsListOptions({ path })],
  })
  const { data: connections } = connectionList
  // The accounts there were when the page opened: one that appears while a save is unconfirmed is
  // the save that was lost.
  const [knownAccounts] = useState(() => new Set(connections.map(({ id }) => id)))
  const [unconfirmed, setUnconfirmed] = useState(false)
  const [newAccount, setNewAccount] = useState(false)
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

  const bot = tile === 'connectedTelegram'
  // A saved bot with no sender can still finish setup after a partial save.
  if (account && (!bot || accountSenders(senders, account.id).length === 0)) {
    return (
      <Stack>
        <Text>{t(($) => $.settings.sendingProviders.addSenderTo, { name: account.name })}</Text>
        <CreateIntegrationForm
          workspaceId={workspaceId}
          tile={tile}
          connection={account}
          hasActive={hasDefaultSender(senders, tile)}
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

  if (!bot && accounts.length > 0 && !newAccount) {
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

  const bots = bot
    ? senders.flatMap(({ id, config, enabled }) =>
        'botId' in config ? [{ id, config, enabled }] : [],
      )
    : []
  return (
    <Stack>
      {bots.length > 0 && (
        <Group gap="xs">
          <Text size="sm">{t(($) => $.settings.sendingProviders.connect.bots)}</Text>
          {bots.map(({ id, config }) =>
            'connectionId' in config ? (
              <AnchorLink
                key={id}
                to={accountRoute.to}
                params={{ workspaceId, connectionId: config.connectionId }}
              >{`@${config.username}`}</AnchorLink>
            ) : (
              <AnchorLink
                key={id}
                to={providersRoute.to}
                params={{ workspaceId }}
                search={{ sender: id }}
              >{`@${config.username}`}</AnchorLink>
            ),
          )}
        </Group>
      )}
      <ConnectProviderForm
        workspaceId={workspaceId}
        provider={provider}
        tile={tile}
        activeBots={bots.flatMap(({ config, enabled }) =>
          enabled && 'connectionId' in config ? [config] : [],
        )}
        accountNames={connections.map(({ name }) => name)}
        hasActive={hasDefaultSender(senders, tile)}
        onBack={!bot && accounts.length > 0 ? () => setNewAccount(false) : undefined}
        onSaved={(saved, next) =>
          next === 'sender' ? void navigate({ search: { account: saved.id } }) : toAccount(saved.id)
        }
        onUnconfirmedSave={() => setUnconfirmed(true)}
      />
    </Stack>
  )
}
