import { Alert, Button, Group, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type {
  ConnectionCheck,
  ConnectionDetails,
  SiteImportStream,
  SiteWorkspaceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsGetSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { takesWarehouseFeed } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { AccountStanding } from './connection/AccountStanding.tsx'
import { ConnectionAccountSettings } from './connection/ConnectionAccountSettings.tsx'
import { ConnectionAuthentication } from './connection/ConnectionAuthentication.tsx'
import { ConnectionStatusIndicator } from './connection/ConnectionStatusIndicator.tsx'
import { importStreamUnavailable, useConnectionCheck } from './connection/useAccountAccess.ts'
import { WarehouseFeed } from './connection/WarehouseFeed.tsx'
import { DirectReception } from './DirectReception.tsx'
import { StreamImport } from './StreamImport.tsx'
import { TopicSubscriptions } from './TopicSubscriptions.tsx'

interface StoreConnectionDetailsProps {
  workspace: SiteWorkspaceResource
  connectionId: string
  provider: SiteProviderCatalogEntry
  onDelete: () => void
}

export function StoreConnectionDetails(props: StoreConnectionDetailsProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.connections.loadError)}
    >
      <StoreDetails {...props} />
    </QueryBoundary>
  )
}

function StoreDetails({
  workspace,
  connectionId,
  provider,
  onDelete,
}: StoreConnectionDetailsProps) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const { data: store } = useSuspenseQuery(
    getSiteConnectionsGetSuspenseQueryOptions(workspaceId, connectionId),
  )
  const check = useConnectionCheck({ workspaceId, connection: store })
  const report = check.failed ? undefined : check.report
  if (store.providerId !== provider.providerId) {
    return <Alert>{t(($) => $.settings.store.connectionNotFound)}</Alert>
  }
  const canManage = can(workspace, 'integrations:manage')
  const importStreams = provider.dataSource?.importStreams ?? []
  return (
    <Stack gap="xl">
      <ConnectionStatusIndicator connection={store} />
      <AccountStanding
        standing={store.standing}
        sendQuotaPermission={provider.sendQuotaPermission}
      />
      <ConnectionAuthentication connection={store} entry={provider} />
      {store.paused && (
        <Alert>
          <Stack gap="xs">
            <Text>{t(($) => $.settings.store.connectionPaused)}</Text>
            {store.waitingDeliveries > 0 && (
              <Text>
                {t(($) => $.settings.store.waitingDeliveries, { count: store.waitingDeliveries })}
              </Text>
            )}
          </Stack>
        </Alert>
      )}
      {canManage && (
        <>
          <ConnectionReception workspaceId={workspaceId} store={store} provider={provider} />
          {Boolean(provider.dataSource?.subscriptionTopics.length) && (
            <TopicSubscriptions workspaceId={workspaceId} connectionId={store.id} />
          )}
        </>
      )}
      {importStreams.length > 0 && (
        <StoreSync
          workspace={workspace}
          store={store}
          recordStreams={importStreams}
          report={report}
        />
      )}
      {takesWarehouseFeed(provider) && (
        <WarehouseFeed workspaceId={workspaceId} connectionId={store.id} canManage={canManage} />
      )}
      <ConnectionAccountSettings
        workspaceId={workspaceId}
        connection={store}
        entry={provider}
        canManage={canManage}
        onDelete={onDelete}
      />
    </Stack>
  )
}

function ConnectionReception({
  workspaceId,
  store,
  provider,
}: {
  workspaceId: string
  store: ConnectionDetails
  provider: SiteProviderCatalogEntry
}) {
  const definition = provider.dataSource
  const reception = definition?.receiveEvents
  if (reception?.mode !== 'direct') {
    return null
  }
  return (
    <DirectReception
      workspaceId={workspaceId}
      connectionId={store.id}
      settingsSchema={reception.settingsSchema}
      consentForms={reception.consentForms ?? []}
      accountConsentForms={reception.accountConsentForms}
      showHistory={Boolean(definition?.subscriptionTopics.length)}
      canConfigure={!store.managed || store.canChangeAuthorization}
    />
  )
}

function StoreSync({
  workspace,
  store,
  recordStreams,
  report,
}: {
  workspace: StoreConnectionDetailsProps['workspace']
  store: ConnectionDetails
  recordStreams: SiteImportStream[]
  report: ConnectionCheck | undefined
}) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.dataSync)}</Title>
      {recordStreams.map((stream) => (
        <ImportStreamControl
          key={stream.id}
          connectionId={store.id}
          workspaceId={workspace.id}
          stream={stream}
          canManage={
            can(workspace, 'integrations:manage') &&
            (stream.reader !== 'customers' || can(workspace, 'contacts:import'))
          }
          unavailable={store.paused || importStreamUnavailable(report, stream.id)}
        />
      ))}
    </Stack>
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
