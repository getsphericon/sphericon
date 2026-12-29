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
import type { AccountPage } from '../../../utils/storeOAuth.ts'
import { AccountStanding } from './AccountStanding.tsx'
import { ConnectionActions } from './ConnectionActions.tsx'
import { ConnectionStatusIndicator } from './ConnectionStatusIndicator.tsx'
import { DirectReception } from './DirectReception.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { StreamImport } from './StreamImport.tsx'
import { TopicSubscriptions } from './TopicSubscriptions.tsx'
import {
  hasConnectionAccount,
  importStreamUnavailable,
  useConnectionCheck,
} from './useAccountAccess.ts'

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
  const oauth = provider.setup === ProviderSetup.oauth
  const canManage = can(workspace, 'integrations:manage')
  const hasAccount = hasConnectionAccount(store, oauth)
  const importStreams = provider.dataSource?.importStreams ?? []
  return (
    <Stack gap="xl">
      <ConnectionStatusIndicator connection={store} />
      <AccountStanding
        standing={store.standing}
        sendQuotaPermission={provider.sendQuotaPermission}
      />
      {hasAccount && (
        <ConnectionAuthentication
          store={store}
          provider={provider}
          oauth={oauth || Boolean(store.oauthMetadata)}
        />
      )}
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

// How the Connection holds its account. `oauthMethod` says who authorizes it, in the words of the
// page it is on.
export function ConnectionAuthentication({
  store,
  provider,
  oauth,
  oauthMethod,
}: {
  store: ConnectionDetails
  // `dataSource` is left out where the account's data is no part of the page.
  provider: Pick<SiteProviderCatalogEntry, 'displayName' | 'dataSource'>
  oauth: boolean
  oauthMethod?: string
}) {
  const { t } = useTranslation()
  const metadata = store.oauthMetadata
  return (
    <Stack gap="xs">
      <Title order={2}>{t(($) => $.settings.dataSources.authentication)}</Title>
      {oauth ? (
        <>
          <Text>{oauthMethod ?? t(($) => $.settings.store.oauthMethod)}</Text>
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

export function StoreSettings({
  workspaceId,
  store,
  canManage,
  oauth,
  hasAccount,
  accountSchema,
  page,
  onDelete,
}: {
  workspaceId: string
  store: ConnectionDetails
  canManage: boolean
  oauth: boolean
  hasAccount: boolean
  accountSchema: string
  // Where a renewed authorization returns to.
  page?: AccountPage
  onDelete: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const origin = { providerId: store.providerId, ...(page && { page }) }
  const start = useSiteConnectionsCreateOAuthAttempt({
    mutation: {
      onSuccess: ({ authorizationUrl }) => {
        rememberStoreOAuth(workspaceId, authorizationUrl, origin)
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
            rememberStoreOAuth(workspaceId, authorizationUrl, origin)
          }
        />
      </Modal>
    </Stack>
  )
}
