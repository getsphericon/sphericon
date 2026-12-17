import { Button, Modal, Tabs } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
  siteIntegrationsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { can } from '../../../utils/permissions.ts'
import { CreateIntegrationForm } from '../CreateIntegrationForm.tsx'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { CONNECTED_SENDER_CHANNEL } from '../providerSetup.ts'
import type { ConnectTile } from '../providerSetup.ts'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'
import { SendingAccountActions } from './SendingAccountActions.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

const senderTiles = new Map<string, ConnectTile>([
  ['ses', 'connectedSes'],
  ['smtp', 'connectedSmtp'],
  ['telegram', 'connectedTelegram'],
  ['sms', 'connectedSms'],
  ['vonage', 'connectedSms'],
])

export function SendingProvidersPage() {
  const { workspaceId } = Route.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  const [tab, setTab] = useState<string | null>('accounts')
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
              <SendingAccounts workspace={workspace} create={{ opened, close }} />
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

function SendingAccounts({
  workspace,
  create,
}: {
  workspace: SiteWorkspaceResource
  create: { opened: boolean; close: () => void }
}) {
  const path = { workspaceId: workspace.id }
  const [{ data: connections }, { data: catalog }, { data: senders }] = useSuspenseQueries({
    queries: [
      siteConnectionsListOptions({ path }),
      siteConnectionsCatalogOptions({ path }),
      siteIntegrationsListOptions({ path }),
    ],
  })
  const canManage = can(workspace, 'integrations:manage')
  const sendingAccounts = connections.map((connection) => {
    const provider = catalog.find((entry) => entry.providerId === connection.providerId)
    const tile = provider && senderTiles.get(provider.setup)
    return {
      connection,
      actions: (
        <>
          {canManage && tile && !connection.paused && (
            <AddAccountSender
              workspaceId={workspace.id}
              connection={connection}
              tile={tile}
              hasActive={senders.some(({ channel }) => channel === CONNECTED_SENDER_CHANNEL[tile])}
            />
          )}
          <SendingAccountActions
            workspaceId={workspace.id}
            connection={connection}
            canManage={canManage}
          />
        </>
      ),
      providerName: provider?.displayName ?? connection.providerId,
      supportsSending:
        provider?.capabilities.some((capability) =>
          ['emailSend', 'smsSend', 'telegramBot'].includes(capability),
        ) ?? false,
    }
  })
  return (
    <IntegrationsSection workspace={workspace} create={create} sendingAccounts={sendingAccounts} />
  )
}

function AddAccountSender({
  workspaceId,
  connection,
  tile,
  hasActive,
}: {
  workspaceId: string
  connection: ConnectionResource
  tile: ConnectTile
  hasActive: boolean
}) {
  const [opened, { open, close }] = useDisclosure()
  const { t } = useTranslation()
  return (
    <>
      <Button size="compact-sm" variant="default" onClick={open}>
        {t(($) => $.settings.sendingProviders.addSender)}
      </Button>
      <Modal
        opened={opened}
        onClose={close}
        title={t(($) => $.settings.sendingProviders.addSenderTo, { name: connection.name })}
      >
        {opened && (
          <CreateIntegrationForm
            workspaceId={workspaceId}
            tile={tile}
            connectionId={connection.id}
            hasActive={hasActive}
            onBack={close}
            onDone={close}
          />
        )}
      </Modal>
    </>
  )
}
