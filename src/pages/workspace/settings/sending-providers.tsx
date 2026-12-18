import { Alert, Button, Modal, Stack, Tabs, Text } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQueries } from '@tanstack/react-query'
import { Navigate } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { AddButton } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import { ProviderPickerModal } from '../../../components/sending-setup/ProviderPickerModal.tsx'
import { sendingProviderTile } from '../../../components/sending-setup/providerSetup.ts'
import { SenderSetupSections } from '../../../components/sending-setup/SenderSetupSections.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsGetOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  ProviderCapability,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { Route as connectRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/connect/$providerId.tsx'
import { Route as inboxRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/test-inbox.tsx'
import { hasErrorStatus } from '../../../utils/apiErrors.ts'
import { can } from '../../../utils/permissions.ts'
import { CredentialsModal } from '../CredentialsModal.tsx'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'
import { ConnectionActions } from './ConnectionActions.tsx'
import { EditConnectionForm } from './ConnectionForms.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { SingleSenderSettings } from './SingleSenderSettings.tsx'

// Whether a capability sends messages, which makes the account's Provider a sending one.
const SENDS: Record<ProviderCapability, boolean> = {
  emailSend: true,
  smsSend: true,
  telegramBot: true,
  eventSource: false,
  commerceSync: false,
  businessEvents: false,
  deliveryCallbacks: false,
}

export function SendingProvidersPage() {
  const { workspaceId } = Route.useParams()
  const { setup, sender, credentials, inbound } = Route.useSearch()
  const navigate = Route.useNavigate()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  function closeSetup() {
    close()
    if (setup) {
      void navigate({ search: (previous) => ({ ...previous, setup: undefined }), replace: true })
    }
  }
  const [tab, setTab] = useState<string | null>('accounts')
  if (sender && !credentials && !inbound && !setup) {
    return (
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
        renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
      >
        <SenderPage key={sender} workspaceId={workspaceId} id={sender} />
      </QueryBoundary>
    )
  }
  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.sendingProviders.title)}
      renderAdd={(workspace) =>
        tab === 'accounts' &&
        can(workspace, 'integrations:manage') && (
          <AddButton label={t(($) => $.settings.integrations.add)} onClick={open} />
        )
      }
    >
      {(workspace) => (
        <Tabs value={tab} onChange={setTab} keepMounted={false}>
          <Tabs.List aria-label={t(($) => $.settings.sendingProviders.title)}>
            <Tabs.Tab value="accounts">{t(($) => $.settings.sendingProviders.accounts)}</Tabs.Tab>
            <Tabs.Tab value="channel">
              {t(($) => $.settings.sendingProviders.channelSettings)}
            </Tabs.Tab>
          </Tabs.List>
          <Tabs.Panel value="accounts" pt="md">
            <QueryBoundary
              fallback={<TableSkeleton />}
              errorTitle={t(($) => $.settings.integrations.loadError)}
            >
              <SendingAccounts workspace={workspace} />
              {(opened || setup) && can(workspace, 'integrations:manage') && (
                <ProviderPickerModal
                  workspaceId={workspace.id}
                  {...(setup ? { channel: setup } : { includeInbox: true })}
                  onClose={closeSetup}
                />
              )}
            </QueryBoundary>
          </Tabs.Panel>
          <Tabs.Panel value="channel" pt="md">
            <ConfirmedOptInSection workspace={workspace} />
          </Tabs.Panel>
        </Tabs>
      )}
    </SettingsFrame>
  )
}

// A sender link survives attaching a Connection. From then on the account owns its settings.
function SenderPage({ workspaceId, id }: { workspaceId: string; id: string }) {
  const { t } = useTranslation()
  const [editing, form] = useDisclosure()
  const [{ data: sender }] = useSuspenseQueries({
    queries: [siteIntegrationsGetOptions({ path: { workspaceId, id } })],
  })
  const { config } = sender
  if ('connectionId' in config) {
    return (
      <Navigate
        to={accountRoute.to}
        params={{ workspaceId, connectionId: config.connectionId }}
        replace
      />
    )
  }
  if (config.kind === 'inbox') {
    return <Navigate to={inboxRoute.to} params={{ workspaceId }} replace />
  }

  return (
    <SettingsFrame workspaceId={workspaceId} title={sender.name}>
      {(workspace) => {
        const canManage = can(workspace, 'integrations:manage')
        const canEdit =
          canManage && config.kind !== 'twilioApiKey' && config.kind !== 'twilioAuthToken'
        return (
          <Stack>
            <AnchorLink to={Route.to} params={{ workspaceId }}>
              {t(($) => $.settings.sendingProviders.accounts)}
            </AnchorLink>
            {config.kind === 'telegram' && <Text>{`@${config.username}`}</Text>}
            {canEdit && (
              <Button variant="default" w="fit-content" onClick={form.open}>
                {t(($) => $.settings.integrations.credentials.editSender)}
              </Button>
            )}
            {canEdit && editing && (
              <CredentialsModal
                workspaceId={workspaceId}
                integration={sender}
                onClose={form.close}
              />
            )}
            <SingleSenderSettings workspaceId={workspaceId} sender={sender} canManage={canManage} />
            {sender.channel === 'email' && (
              <SenderSetupSections workspace={workspace} senders={[sender]} />
            )}
          </Stack>
        )
      }}
    </SettingsFrame>
  )
}

function SendingAccounts({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const navigate = Route.useNavigate()
  const { inbound, sender, credentials } = Route.useSearch()
  const path = { workspaceId: workspace.id }
  const [{ data: connections }, { data: catalog }] = useSuspenseQueries({
    queries: [siteConnectionsListOptions({ path }), siteConnectionsCatalogOptions({ path })],
  })
  const canManage = can(workspace, 'integrations:manage')
  const sendingAccounts = connections.map((connection) => {
    const provider = catalog.find((entry) => entry.providerId === connection.providerId)
    const tile = provider && sendingProviderTile(provider)
    return {
      connection,
      actions: (
        <>
          {canManage && tile && tile !== 'connectedTelegram' && !connection.paused && (
            <AddAccountSender workspaceId={workspace.id} connection={connection} />
          )}
          <ConnectionActions
            workspaceId={workspace.id}
            connection={connection}
            canManage={canManage}
          />
        </>
      ),
      providerName: provider?.displayName ?? connection.providerId,
      supportsSending: provider?.capabilities.some((capability) => SENDS[capability]) ?? false,
    }
  })
  return (
    <>
      {sender && (
        <AnchorLink to={Route.to} params={path} size="sm">
          {t(($) => $.settings.sendingProviders.accounts)}
        </AnchorLink>
      )}
      <IntegrationsSection
        workspace={workspace}
        sendingAccounts={sendingAccounts}
        senderId={sender}
        inbound={{
          id: inbound,
          onChange: (id) =>
            void navigate({ search: (previous) => ({ ...previous, inbound: id }), replace: true }),
        }}
      />
      {credentials &&
        (canManage ? (
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.integrations.loadError)}
            renderError={(error) => (hasErrorStatus(error, [404]) ? <NotFoundPage /> : undefined)}
          >
            <SendingCredentials
              workspaceId={workspace.id}
              senderId={credentials}
              connections={connections}
              onClose={() =>
                void navigate({
                  search: (previous) => ({ ...previous, credentials: undefined }),
                  replace: true,
                })
              }
            />
          </QueryBoundary>
        ) : (
          <Alert>{t(($) => $.settings.integrations.credentials.forbidden)}</Alert>
        ))}
    </>
  )
}

function SendingCredentials({
  workspaceId,
  senderId,
  connections,
  onClose,
}: {
  workspaceId: string
  senderId: string
  connections: ConnectionResource[]
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [{ data: sender }] = useSuspenseQueries({
    queries: [siteIntegrationsGetOptions({ path: { workspaceId, id: senderId } })],
  })
  const { config } = sender
  const account =
    'connectionId' in config ? connections.find(({ id }) => id === config.connectionId) : undefined
  if (account?.canChangeAuthorization) {
    return (
      <Modal opened onClose={onClose} title={t(($) => $.settings.connections.edit)}>
        <EditConnectionForm workspaceId={workspaceId} record={account} onDone={onClose} />
      </Modal>
    )
  }
  return <CredentialsModal workspaceId={workspaceId} integration={sender} onClose={onClose} />
}

// A sender is added to the account on the Provider's page, which offers the account first.
function AddAccountSender({
  workspaceId,
  connection,
}: {
  workspaceId: string
  connection: ConnectionResource
}) {
  const { t } = useTranslation()
  return (
    <ButtonLink
      size="compact-sm"
      variant="default"
      to={connectRoute.to}
      params={{ workspaceId, providerId: connection.providerId }}
      search={{ account: connection.id }}
    >
      {t(($) => $.settings.sendingProviders.addSender)}
    </ButtonLink>
  )
}
