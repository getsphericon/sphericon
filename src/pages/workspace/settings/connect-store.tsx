import { Alert, Button, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as storeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { can } from '../../../utils/permissions.ts'
import { readStoreOAuth, rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function ConnectStorePage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.providerCatalog.loadError)}
    >
      <ConnectStore />
    </QueryBoundary>
  )
}

function ConnectStore() {
  const { t } = useTranslation()
  const { workspaceId, providerId } = Route.useParams()
  const path = { workspaceId }
  const [{ data: catalog }, { data: connections }] = useSuspenseQueries({
    queries: [siteConnectionsCatalogOptions({ path }), siteConnectionsListOptions({ path })],
  })
  const [authorizing, setAuthorizing] = useState(false)
  const accounts = connections.filter((connection) => connection.providerId === providerId)
  const provider = catalog.find(
    (entry) => entry.providerId === providerId && isStoreProvider(entry),
  )
  const attempt = readStoreOAuth(workspaceId)
  function setup(canManage: boolean) {
    if (provider && accounts.length > 0 && !authorizing) {
      return (
        <Stack align="start">
          <Text>{t(($) => $.settings.sendingProviders.chooseAccount)}</Text>
          {accounts.map((connection) => (
            <AnchorLink
              key={connection.id}
              to={storeRoute.to}
              params={{ workspaceId, connectionId: connection.id }}
            >
              {connection.name}
            </AnchorLink>
          ))}
          {provider.setup === 'oauth' && canManage && (
            <Button onClick={() => setAuthorizing(true)}>
              {t(($) => $.settings.sendingProviders.connectAccount)}
            </Button>
          )}
        </Stack>
      )
    }
    if (provider?.setup === 'oauth' && canManage) {
      return (
        <OAuthConnectionForm
          key={providerId}
          {...(accounts.length > 0 && { onBack: () => setAuthorizing(false) })}
          workspaceId={workspaceId}
          providerId={providerId}
          accountSchema={provider.accountSchema}
          draft={attempt?.providerId === providerId ? attempt.draft : undefined}
          onRedirect={(url, draft) => rememberStoreOAuth(workspaceId, url, { providerId, draft })}
        />
      )
    }
    return (
      <Alert>{provider?.setupInstructions ?? t(($) => $.settings.store.setupUnavailable)}</Alert>
    )
  }

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={provider?.displayName ?? t(($) => $.settings.store.connect)}
    >
      {(workspace) => (
        <Stack>
          <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
            {t(($) => $.settings.dataSources.title)}
          </AnchorLink>
          {setup(can(workspace, 'integrations:manage'))}
        </Stack>
      )}
    </SettingsFrame>
  )
}
