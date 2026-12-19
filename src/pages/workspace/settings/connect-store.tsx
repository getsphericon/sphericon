import { Button, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  siteConnectionsCatalogOptions,
  siteConnectionsListOptions,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as storeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/$connectionId.tsx'
import { readStoreOAuth, rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'
import { ProviderGuide } from './ProviderGuide.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'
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
  const kind = useResourceKind('dataSource')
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
  function setup() {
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
          {provider.canAuthorizeAccount && (
            <Button onClick={() => setAuthorizing(true)}>
              {t(($) => $.settings.sendingProviders.connectAccount)}
            </Button>
          )}
        </Stack>
      )
    }
    if (provider?.canAuthorizeAccount) {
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
    return null
  }

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      kind={kind}
      logo={<DataSourceLogo entry={provider} workspaceId={workspaceId} kind="store" />}
      title={provider?.displayName ?? t(($) => $.settings.store.connect)}
    >
      {() => (
        <Stack>
          {!provider?.canAuthorizeAccount && <ProviderSetupNotice entry={provider} />}
          {setup()}
          <ProviderGuide entry={provider} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
