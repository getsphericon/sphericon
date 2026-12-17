import { Alert, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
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
  const { data: catalog } = useSuspenseQuery(
    siteConnectionsCatalogOptions({ path: { workspaceId } }),
  )
  const provider = catalog.find(
    (entry) => entry.providerId === providerId && isStoreProvider(entry),
  )
  const attempt = readStoreOAuth(workspaceId)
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
          {provider?.setup === 'oauth' && can(workspace, 'integrations:manage') ? (
            <OAuthConnectionForm
              key={providerId}
              workspaceId={workspaceId}
              providerId={providerId}
              accountSchema={provider.accountSchema}
              draft={attempt?.providerId === providerId ? attempt.draft : undefined}
              onRedirect={(url, draft) =>
                rememberStoreOAuth(workspaceId, url, { providerId, draft })
              }
            />
          ) : (
            <Alert>
              {provider?.setupInstructions ?? t(($) => $.settings.store.setupUnavailable)}
            </Alert>
          )}
        </Stack>
      )}
    </SettingsFrame>
  )
}
