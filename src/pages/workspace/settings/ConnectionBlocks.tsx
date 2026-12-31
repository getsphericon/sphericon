import { Button, Group, Modal, Stack, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import type {
  ConnectionDetails,
  SiteImportStream,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'
import { takesWarehouseFeed } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { AdSpendReading } from './connection/AdSpendReading.tsx'
import { importStreamUnavailable, useConnectionCheck } from './connection/useAccountAccess.ts'
import { WarehouseFeed } from './connection/WarehouseFeed.tsx'
import { ConnectionAdAudiences } from './ConnectionAdAudiences.tsx'
import { DirectReception } from './DirectReception.tsx'
import { StreamImport } from './StreamImport.tsx'
import { TopicSubscriptions } from './TopicSubscriptions.tsx'
import { VouchedSubscribers } from './VouchedSubscribers.tsx'
import { WonDeals } from './WonDeals.tsx'

export interface ConnectionBlockProps {
  workspace: SiteWorkspaceResource
  connection: ConnectionDetails
  // Undefined for a Provider the catalog does not list.
  provider: SiteProviderCatalogEntry | undefined
  canManage: boolean
}

// What a Connection is used for, under its account: a block for each Capability in use (ADR 0422).
// Each block decides by itself whether it is shown, so a new Capability adds one here and nothing
// else on the page.
export function ConnectionBlocks(props: ConnectionBlockProps) {
  return (
    <>
      <EventReception {...props} />
      <EventSubscriptions {...props} />
      <Deals {...props} />
      <Imports {...props} />
      <Subscribers {...props} />
      <AdAudiences {...props} />
      <Feed {...props} />
      <AdSpend {...props} />
    </>
  )
}

function EventReception({ workspace, connection, provider, canManage }: ConnectionBlockProps) {
  const reception = provider?.dataSource?.receiveEvents
  if (!canManage || reception?.mode !== 'direct') {
    return null
  }
  return (
    <DirectReception
      workspaceId={workspace.id}
      connectionId={connection.id}
      settingsSchema={reception.settingsSchema}
      consentForms={reception.consentForms ?? []}
      accountConsentForms={reception.accountConsentForms}
      showHistory={Boolean(provider?.dataSource?.subscriptionTopics.length)}
      canConfigure={!connection.managed || connection.canChangeAuthorization}
    />
  )
}

function EventSubscriptions({ workspace, connection, provider, canManage }: ConnectionBlockProps) {
  if (!canManage || !provider?.dataSource?.subscriptionTopics.length) {
    return null
  }
  return <TopicSubscriptions workspaceId={workspace.id} connectionId={connection.id} />
}

// Any Member reads the setting: it says where Orders come from.
function Deals({ workspace, connection, canManage }: ConnectionBlockProps) {
  return <WonDeals workspaceId={workspace.id} connection={connection} canManage={canManage} />
}

function Imports({ workspace, connection, provider, canManage }: ConnectionBlockProps) {
  const { t } = useTranslation()
  const check = useConnectionCheck({ workspaceId: workspace.id, connection })
  const report = check.failed ? undefined : check.report
  const streams = provider?.dataSource?.importStreams ?? []
  if (streams.length === 0) {
    return null
  }
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.dataSync)}</Title>
      {streams.map((stream) => (
        <ImportStreamControl
          key={stream.id}
          connectionId={connection.id}
          workspaceId={workspace.id}
          stream={stream}
          canManage={
            canManage && (stream.reader !== 'customers' || can(workspace, 'contacts:import'))
          }
          unavailable={connection.paused || importStreamUnavailable(report, stream.id)}
        />
      ))}
    </Stack>
  )
}

// Any Member reads the setting: it says why an address is verified.
function Subscribers({ workspace, connection, canManage }: ConnectionBlockProps) {
  return (
    <VouchedSubscribers workspaceId={workspace.id} connection={connection} canManage={canManage} />
  )
}

// Any Member reads them, as on the Segment. A Provider the catalog no longer lists says nothing of
// audiences, and those turned on while it did are still there.
function AdAudiences({ workspace, connection, provider }: ConnectionBlockProps) {
  if (provider && !provider.adAudiences) {
    return null
  }
  return (
    <ConnectionAdAudiences
      workspaceId={workspace.id}
      connectionId={connection.id}
      takesAudiences={provider !== undefined}
    />
  )
}

// Any Member reads its state (ADR 0417).
function Feed({ workspace, connection, provider, canManage }: ConnectionBlockProps) {
  if (!provider || !takesWarehouseFeed(provider)) {
    return null
  }
  return (
    <WarehouseFeed
      workspaceId={workspace.id}
      connectionId={connection.id}
      provider={provider}
      canManage={canManage}
    />
  )
}

// Any Member reads its state (ADR 0427). Turning it on writes ad spend, so it takes both permissions. A reading
// turned on while the catalog listed the Provider is still there.
function AdSpend({ workspace, connection, provider, canManage }: ConnectionBlockProps) {
  if (provider && !provider.adSpend) {
    return null
  }
  return (
    <AdSpendReading
      workspaceId={workspace.id}
      connectionId={connection.id}
      adSpend={provider?.adSpend}
      canManage={canManage && can(workspace, 'ad_spend:manage')}
    />
  )
}

function ImportStreamControl(props: {
  connectionId: string
  workspaceId: string
  stream: SiteImportStream
  canManage: boolean
  unavailable: boolean
}) {
  const [opened, { open, close }] = useDisclosure()
  return (
    <Group>
      <Button variant="default" onClick={open}>
        {props.stream.displayName}
      </Button>
      <Modal opened={opened} onClose={close} title={props.stream.displayName}>
        <StreamImport {...props} />
      </Modal>
    </Group>
  )
}
