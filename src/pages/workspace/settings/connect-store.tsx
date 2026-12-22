import { Alert, Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { Route } from '../../../routes/workspaces/$workspaceId/settings/data-sources/stores/new.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { StoreConnections } from './StoreConnections.tsx'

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
  const { workspaceId } = Route.useParams()
  const { providerId, connectionId } = Route.useSearch()
  const navigate = Route.useNavigate()
  const kind = useResourceKind('dataSource')
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const provider = catalog.find(
    (entry) => entry.providerId === providerId && entry.dataSource !== undefined,
  )
  const label = t(($) => $.settings.eventSources.addConnection)

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      kind={kind}
      logo={<DataSourceLogo entry={provider} workspaceId={workspaceId} kind="adapter" />}
      title={provider?.displayName ?? t(($) => $.settings.store.connect)}
    >
      {(workspace) =>
        provider ? (
          <Stack>
            <StoreConnections
              workspace={workspace}
              provider={provider}
              addLabel={label}
              connectionId={connectionId}
              onSelect={(id) =>
                void navigate({
                  search: (previous) => ({ ...previous, connectionId: id, page: 1 }),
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
