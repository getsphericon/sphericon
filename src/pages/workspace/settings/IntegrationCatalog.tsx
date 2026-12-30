import { Alert, Stack } from '@mantine/core'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ChoiceLink } from '../../../components/ChoiceTile.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { Route as newIntegrationRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/new.tsx'
import { dataSourceLink } from '../../../utils/dataSourceLink.ts'
import { can } from '../../../utils/permissions.ts'
import { isGuide } from '../../../utils/serviceUses.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ChoiceGroup } from './ChoiceGroup.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'

// The catalog of the outside services that do not send, over their list (ADR 0348, 0422). It only
// picks: a choice opens the page of that service.
export function IntegrationCatalogModal() {
  const { t } = useTranslation()
  const { workspaceId } = newIntegrationRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <RoutedDialog
      list={listRoute.to}
      size="xl"
      title={t(($) => $.settings.outsideServices.add)}
      allowed={can(workspace, 'integrations:manage')}
    >
      {() => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.providerCatalog.loadError)}
        >
          <Services workspaceId={workspaceId} />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

function Services({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const [{ data: catalog }, { data: summaries }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteDataSourcesListSuspenseQueryOptions(workspaceId),
    ],
  })
  const services = catalog.filter((entry) => !entry.sends)
  if (services.length === 0) {
    return <Alert>{t(($) => $.settings.outsideServices.none)}</Alert>
  }
  const inUse = new Set(summaries.map(({ providerId }) => providerId))
  const groups = [
    {
      title: t(($) => $.settings.outsideServices.externalServices),
      entries: services.filter((entry) => !isGuide(entry)),
    },
    {
      title: t(($) => $.settings.outsideServices.workflows),
      entries: services.filter((entry) => isGuide(entry)),
    },
  ]

  return (
    <Stack>
      {groups
        .filter(({ entries }) => entries.length > 0)
        .map(({ title, entries }) => (
          <ChoiceGroup key={title} title={title}>
            {entries.map((entry) => (
              <ChoiceLink
                key={entry.providerId}
                {...dataSourceLink(workspaceId, entry.providerId)}
                logo={<DataSourceLogo entry={entry} workspaceId={workspaceId} />}
                name={entry.displayName}
                description={
                  entry.description ||
                  (entry.dataSource?.receiveEvents?.mode === 'forwarded'
                    ? t(($) => $.settings.outsideServices.platformDescription, {
                        platform: entry.displayName,
                      })
                    : '')
                }
                badge={
                  inUse.has(entry.providerId) ? (
                    <StatusIndicator type="success">
                      {t(($) => $.settings.outsideServices.connected)}
                    </StatusIndicator>
                  ) : undefined
                }
              />
            ))}
          </ChoiceGroup>
        ))}
    </Stack>
  )
}
