import { Alert, Button, Code, Group, List, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { parseSchema } from '../../../forms/schemaForm.ts'
import { ProviderSetup } from '../../../generated/site-orval/models.ts'
import type {
  ConnectionCheck,
  ConnectionDetails,
  SiteImportStream,
  SiteWorkspaceResource,
  SiteProviderCatalogEntry,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetSuspenseQueryOptions,
  useSiteConnectionsCreateOAuthAttempt,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { can } from '../../../utils/permissions.ts'
import { rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { ConnectionActions } from './ConnectionActions.tsx'
import { CustomerImport } from './CustomerImport.tsx'
import { DirectReception } from './DirectReception.tsx'
import { EventImport } from './EventImport.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { OrderImport } from './OrderImport.tsx'
import { TopicSubscriptions } from './TopicSubscriptions.tsx'
import { useConnectionCheck } from './useAccountAccess.ts'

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
      <StoreDetails key={props.connectionId} {...props} />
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
  const check = useConnectionCheck(workspaceId, connectionId)
  const report = check.isError ? undefined : check.data
  const { data: store } = useSuspenseQuery(
    getSiteConnectionsGetSuspenseQueryOptions(workspaceId, connectionId),
  )
  if (store.providerId !== provider.providerId) {
    return <Alert>{t(($) => $.settings.store.connectionNotFound)}</Alert>
  }
  const oauth = provider.setup === ProviderSetup.oauth
  const canManage = can(workspace, 'integrations:manage')
  const hasAccount = hasConnectionAccount(store, oauth)
  return (
    <Stack gap="xl">
      {hasAccount && (
        <StoreAuthentication
          store={store}
          provider={provider}
          oauth={oauth || Boolean(store.oauthMetadata)}
        />
      )}
      {store.paused && (
        <Alert>
          <Stack gap="xs">
            <Text>{t(($) => $.settings.store.connectionPaused)}</Text>
            {store.waitingOrderEvents > 0 && (
              <Text>
                {t(($) => $.settings.store.waitingOrders, { count: store.waitingOrderEvents })}
              </Text>
            )}
          </Stack>
        </Alert>
      )}
      {canManage && (
        <>
          <ConnectionReception workspaceId={workspaceId} store={store} provider={provider} />
          <ConnectionTopics workspaceId={workspaceId} connectionId={store.id} provider={provider} />
          {(provider.dataSource?.importStreams.length ?? 0) > 0 && (
            <StoreSync
              workspaceId={workspaceId}
              store={store}
              recordStreams={
                provider.dataSource?.importStreams.filter(
                  ({ reader }) => reader !== 'customers' || can(workspace, 'contacts:import'),
                ) ?? []
              }
              report={report}
            />
          )}
        </>
      )}
      <StoreSettings
        workspaceId={workspaceId}
        store={store}
        canManage={canManage}
        oauth={oauth}
        hasAccount={hasAccount}
        accountSchema={provider.accountSchema}
        onDelete={onDelete}
      />
    </Stack>
  )
}

function hasConnectionAccount(store: ConnectionDetails, oauth: boolean) {
  return oauth || Boolean(store.oauthMetadata) || store.canChangeAuthorization
}

function ConnectionTopics({
  workspaceId,
  connectionId,
  provider,
}: {
  workspaceId: string
  connectionId: string
  provider: SiteProviderCatalogEntry
}) {
  const source = provider.dataSource
  if (!source?.subscriptionTopics.length) {
    return null
  }
  return <TopicSubscriptions workspaceId={workspaceId} connectionId={connectionId} />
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
      showHistory={Boolean(definition?.subscriptionTopics.length)}
      canConfigure={!store.managed || store.canChangeAuthorization}
    />
  )
}

function StoreAuthentication({
  store,
  provider,
  oauth,
}: {
  store: ConnectionDetails
  provider: SiteProviderCatalogEntry
  oauth: boolean
}) {
  const { t } = useTranslation()
  const metadata = store.oauthMetadata
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.dataSources.authentication)}</Title>
      {oauth ? (
        <>
          <Text>{t(($) => $.settings.store.oauthMethod)}</Text>
          {metadata && (
            <Text>{t(($) => $.settings.store.oauthAccount, { account: metadata.account })}</Text>
          )}
          {metadata?.hasAuthorization ? (
            <>
              <Text>{t(($) => $.settings.store.oauthSaved)}</Text>
              {metadata.grantedScopes.length > 0 ? (
                <>
                  <Title order={3}>{t(($) => $.settings.store.grantedPermissions)}</Title>
                  <List size="sm">
                    {metadata.grantedScopes.map((scope) => (
                      <List.Item key={scope}>
                        <Code>{scope}</Code>
                      </List.Item>
                    ))}
                  </List>
                </>
              ) : (
                <Text>{t(($) => $.settings.store.noPermissionsReported)}</Text>
              )}
            </>
          ) : (
            <Text>{t(($) => $.settings.store.oauthRequired)}</Text>
          )}
        </>
      ) : (
        <Text>{t(($) => $.settings.store.accountCredentials)}</Text>
      )}
      {(provider.dataSource?.subscriptionTopics.length ?? 0) > 0 && (
        <Text>
          {t(($) => $.settings.store.topicCallbackVerification, { provider: provider.displayName })}
        </Text>
      )}
    </Stack>
  )
}

function StoreSync({
  workspaceId,
  store,
  recordStreams,
  report,
}: {
  workspaceId: string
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
          workspaceId={workspaceId}
          stream={stream}
          unavailable={
            store.paused ||
            report?.access === 'unavailable' ||
            report?.importStreams?.some(
              ({ id, availability }) => id === stream.id && availability === 'unavailable',
            ) === true
          }
        />
      ))}
    </Stack>
  )
}

function ImportStreamControl(props: {
  connectionId: string
  workspaceId: string
  stream: SiteImportStream
  unavailable: boolean
}) {
  const [opened, { open, close }] = useDisclosure()
  return (
    <Group>
      <Button variant="default" onClick={open}>
        {props.stream.displayName}
      </Button>
      <Modal opened={opened} onClose={close} title={props.stream.displayName}>
        {props.stream.reader === 'orders' && <OrderImport {...props} />}
        {props.stream.reader === 'events' && <EventImport {...props} />}
        {props.stream.reader === 'customers' && <CustomerImport {...props} />}
      </Modal>
    </Group>
  )
}

function StoreSettings({
  workspaceId,
  store,
  canManage,
  oauth,
  hasAccount,
  accountSchema,
  onDelete,
}: {
  workspaceId: string
  store: ConnectionDetails
  canManage: boolean
  oauth: boolean
  hasAccount: boolean
  accountSchema: string
  onDelete: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const start = useSiteConnectionsCreateOAuthAttempt({
    mutation: {
      onSuccess: ({ authorizationUrl }) => {
        rememberStoreOAuth(workspaceId, authorizationUrl, {
          providerId: store.providerId,
        })
        window.location.assign(authorizationUrl)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.connectionOAuth.error),
        ),
    },
  })
  const [editingOAuth, oauthEditor] = useDisclosure()
  const reauthorize = () => {
    if (Object.keys(parseSchema(accountSchema).properties ?? {}).length > 1) {
      oauthEditor.open()
      return
    }
    start.mutate({
      workspaceId,
      data: {
        connectionId: store.id,
        providerId: store.providerId,
        name: '',
        account: '',
      },
    })
  }
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.store.settings)}</Title>
      <Group>
        <ConnectionActions
          workspaceId={workspaceId}
          connection={store}
          canManage={canManage}
          canCheck={hasAccount}
          {...(oauth && { onReauthorize: reauthorize })}
          onDelete={onDelete}
        />
        {canManage && oauth && store.canChangeAuthorization && (
          <Button variant="default" loading={start.isPending} onClick={reauthorize}>
            {t(($) => $.settings.connectionOAuth.reauthorize)}
          </Button>
        )}
      </Group>
      <Modal
        opened={editingOAuth}
        onClose={oauthEditor.close}
        title={t(($) => $.settings.connectionOAuth.reauthorize)}
      >
        <OAuthConnectionForm
          workspaceId={workspaceId}
          providerId={store.providerId}
          accountSchema={accountSchema}
          connectionId={store.id}
          keepSettings={store.oauthMetadata?.hasAuthorization === true}
          draft={{ name: store.name, account: store.oauthMetadata?.account ?? '' }}
          onCancel={oauthEditor.close}
          onRedirect={(authorizationUrl) =>
            rememberStoreOAuth(workspaceId, authorizationUrl, { providerId: store.providerId })
          }
        />
      </Modal>
    </Stack>
  )
}
