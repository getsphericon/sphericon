import { Stack } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { NotFoundPage } from '../../../components/NotFoundPage.tsx'
import { ProviderGuide } from '../../../components/ProviderGuide.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { useResourceKind } from '../../../components/resourceKind.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { Route as guideRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/guides/$providerId.tsx'
import { dataSourceKind } from '../../../utils/dataSourceLink.ts'
import { ApiEventAuthentication } from './ApiEventAuthentication.tsx'
import { ApiEventSample } from './ApiEventSample.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function WorkflowGuidePage() {
  const { providerId } = guideRoute.useParams()
  const { t } = useTranslation()

  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.providerCatalog.loadError)}
      resetKeys={[providerId]}
    >
      <WorkflowGuide />
    </QueryBoundary>
  )
}

function WorkflowGuide() {
  const { workspaceId, providerId } = guideRoute.useParams()
  const kind = useResourceKind('dataSource')

  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const entry = catalog.find(
    (provider) => provider.providerId === providerId && dataSourceKind(provider) === 'guide',
  )
  if (!entry) {
    return <NotFoundPage />
  }

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      kind={kind}
      logo={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind="guide" />}
      title={entry.displayName}
    >
      {() => (
        <Stack gap="lg">
          <ProviderGuide entry={entry} />
          <ApiEventAuthentication workspaceId={workspaceId} />
          <ApiEventSample format="http" />
        </Stack>
      )}
    </SettingsFrame>
  )
}
