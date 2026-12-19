import { Alert, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { siteConnectionsCatalogOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/connect-store/$providerId.tsx'
import { isStoreProvider } from '../../../utils/storeProvider.ts'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { ProviderGuide } from './ProviderGuide.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { AddStoreConnection, StoreConnections } from './StoreConnections.tsx'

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
  const { connectionId } = Route.useSearch()
  const navigate = Route.useNavigate()
  const kind = useResourceKind('dataSource')
  const { data: catalog } = useSuspenseQuery(
    siteConnectionsCatalogOptions({ path: { workspaceId } }),
  )
  const provider = catalog.find(
    (entry) => entry.providerId === providerId && isStoreProvider(entry),
  )
  const label = t(($) => $.settings.eventSources.addConnection)

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      kind={kind}
      logo={<DataSourceLogo entry={provider} workspaceId={workspaceId} kind="store" />}
      title={provider?.displayName ?? t(($) => $.settings.store.connect)}
      renderAdd={() =>
        provider && (
          <AddStoreConnection workspaceId={workspaceId} provider={provider} label={label} />
        )
      }
    >
      {(workspace) =>
        provider ? (
          <Stack>
            <StoreConnections
              workspace={workspace}
              provider={provider}
              connectionId={connectionId}
              onSelect={(id) =>
                void navigate({
                  search: { connectionId: id },
                  replace: id === undefined,
                  resetScroll: false,
                })
              }
            />
            <ProviderGuide entry={provider} />
          </Stack>
        ) : (
          <Alert>{t(($) => $.settings.store.setupUnavailable)}</Alert>
        )
      }
    </SettingsFrame>
  )
}
