import { Badge, SimpleGrid, Stack, Title } from '@mantine/core'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ChoiceLink } from '../../../components/ChoiceTile.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { Route as contactImportRoute } from '../../../routes/workspaces/$workspaceId/contacts_/imports/new.tsx'
import { Route as formsRoute } from '../../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as newSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/new.tsx'
import { Route as backendRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/backend.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/http-api.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/mobile.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { dataSourceKind, dataSourceLink } from '../../../utils/dataSourceLink.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { DataSourceLogo, OwnSourceLogo } from './DataSourceLogo.tsx'

// The catalog of Data sources over their list, at an address of its own (ADR 0348). It only picks:
// a choice opens that source's page.
export function DataSourceCatalogModal() {
  const { t } = useTranslation()
  const { workspaceId } = newSourceRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const params = { workspaceId }
  const builtInGroups = [
    {
      title: t(($) => $.settings.dataSources.websiteAndApps),
      choices: [
        {
          source: 'website',
          to: websiteRoute.to,
          name: t(($) => $.settings.dataSources.website),
          description: t(($) => $.settings.dataSources.websiteDescription),
        },
        {
          source: 'mobile',
          to: mobileRoute.to,
          name: t(($) => $.settings.dataSources.mobileApp),
          description: t(($) => $.settings.dataSources.mobileDescription),
        },
        {
          source: 'forms',
          to: formsRoute.to,
          name: t(($) => $.nav.onsiteForms),
          description: t(($) => $.settings.dataSources.formsDescription),
        },
      ],
    },
    {
      title: t(($) => $.settings.dataSources.custom),
      choices: [
        {
          source: 'backend',
          to: backendRoute.to,
          name: t(($) => $.settings.dataSources.backend),
          description: t(($) => $.settings.dataSources.backendHint),
        },
        {
          source: 'httpApi',
          to: httpApiRoute.to,
          name: t(($) => $.settings.dataSources.httpApi),
          description: t(($) => $.settings.dataSources.httpApiHint),
        },
        {
          source: 'csv',
          to: contactImportRoute.to,
          name: t(($) => $.settings.dataSources.csvImport),
          description: t(($) => $.settings.dataSources.csvImportDescription),
          disabled: !can(workspace, 'contacts:import'),
        },
      ],
    },
  ] as const

  return (
    <RoutedDialog list={listRoute.to} size="xl" title={t(($) => $.settings.dataSources.add)}>
      {() => (
        <Stack>
          {builtInGroups.map(({ title, choices }) => (
            <SourceGroup key={title} title={title}>
              {choices.map(({ source, ...choice }) => {
                const disabled = 'disabled' in choice && choice.disabled
                return (
                  <ChoiceLink
                    key={source}
                    {...choice}
                    params={params}
                    disabled={disabled}
                    logo={<OwnSourceLogo source={source} />}
                    badge={
                      disabled ? (
                        <Badge color="gray" variant="light">
                          {t(($) => $.settings.dataSources.csvImportPermission)}
                        </Badge>
                      ) : undefined
                    }
                  />
                )
              })}
            </SourceGroup>
          ))}
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.providerCatalog.loadError)}
          >
            <ProviderSources workspaceId={workspaceId} />
          </QueryBoundary>
        </Stack>
      )}
    </RoutedDialog>
  )
}

function ProviderSources({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()

  const [{ data: catalog }, { data: summaries }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteDataSourcesListSuspenseQueryOptions(workspaceId),
    ],
  })
  const connectedProviders = new Set(summaries.map(({ providerId }) => providerId))
  const groups: Record<'adapter' | 'guide', SiteProviderCatalogEntry[]> = {
    adapter: [],
    guide: [],
  }
  for (const entry of catalog) {
    const kind = dataSourceKind(entry)
    if (kind) {
      groups[kind].push(entry)
    }
  }
  const sections = [
    { kind: 'adapter', title: t(($) => $.settings.dataSources.externalServices) },
    { kind: 'guide', title: t(($) => $.settings.dataSources.workflows) },
  ] as const

  return sections.map(({ kind, title }) =>
    groups[kind].length > 0 ? (
      <SourceGroup key={kind} title={title}>
        {groups[kind].map((entry) => (
          <ChoiceLink
            key={entry.providerId}
            {...dataSourceLink(workspaceId, entry.providerId)}
            logo={<DataSourceLogo entry={entry} workspaceId={workspaceId} kind={kind} />}
            name={entry.displayName}
            description={
              entry.description ||
              (entry.dataSource?.receiveEvents?.mode === 'forwarded'
                ? t(($) => $.settings.dataSources.platformDescription, {
                    platform: entry.displayName,
                  })
                : '')
            }
            badge={
              kind !== 'guide' && connectedProviders.has(entry.providerId) ? (
                <StatusIndicator type="success">
                  {t(($) => $.settings.dataSources.connected)}
                </StatusIndicator>
              ) : undefined
            }
          />
        ))}
      </SourceGroup>
    ) : null,
  )
}

function SourceGroup({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Stack gap="xs">
      <Title order={3} size="h4">
        {title}
      </Title>
      <SimpleGrid cols={{ base: 1, sm: 2 }} spacing="sm">
        {children}
      </SimpleGrid>
    </Stack>
  )
}
