import { Tabs } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { AddButton } from '../../../components/PageHeader.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../../components/RouterLink.tsx'
import { ProviderPickerModal } from '../../../components/sending-setup/ProviderPickerModal.tsx'
import { sendingProviderTile } from '../../../components/sending-setup/providerSetup.ts'
import { TableSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  ConnectionResource,
  ProviderCapability,
  SiteWorkspaceResource,
} from '../../../generated/site/types.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as newSenderRoute } from '../../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId_/senders/new.tsx'
import { isOneOf } from '../../../utils/oneOf.ts'
import { can } from '../../../utils/permissions.ts'
import { IntegrationsSection } from '../IntegrationsSection.tsx'
import { ConfirmedOptInSection } from './ConfirmedOptInSection.tsx'
import { ConnectionActions } from './ConnectionActions.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

const sendingProvidersTabs = ['accounts', 'channel'] as const
type SendingProvidersTab = (typeof sendingProvidersTabs)[number]

// Whether a capability sends messages, which makes the account's Provider a sending one.
const SENDS: Record<ProviderCapability, boolean> = {
  emailSend: true,
  smsSend: true,
  telegramBot: true,
  eventSource: false,
  commerceSync: false,
  businessEvents: false,
  deliveryCallbacks: false,
  smsCallbackSetup: false,
}

export function SendingProvidersPage() {
  const { workspaceId } = Route.useParams()
  const { setup } = Route.useSearch()
  const navigate = Route.useNavigate()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  function closeSetup() {
    close()
    if (setup) {
      void navigate({ search: (previous) => ({ ...previous, setup: undefined }), replace: true })
    }
  }
  const [tab, setTab] = useState<SendingProvidersTab>('accounts')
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
        <Tabs
          value={tab}
          onChange={(next) => {
            if (isOneOf(sendingProvidersTabs, next)) {
              setTab(next)
            }
          }}
          keepMounted={false}
        >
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

function SendingAccounts({ workspace }: { workspace: SiteWorkspaceResource }) {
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
  return <IntegrationsSection workspace={workspace} sendingAccounts={sendingAccounts} />
}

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
      to={newSenderRoute.to}
      params={{ workspaceId, connectionId: connection.id }}
    >
      {t(($) => $.settings.sendingProviders.addSender)}
    </ButtonLink>
  )
}
