import { Alert, Badge, Stack, TextInput } from '@mantine/core'
import { IconSearch } from '@tabler/icons-react'
import { useSuspenseQueries, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ChoiceLink } from '../../../components/ChoiceTile.tsx'
import { NoMatchState } from '../../../components/DataTable.tsx'
import { Icon } from '../../../components/Icon.tsx'
import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { StatusIndicator } from '../../../components/StatusIndicator.tsx'
import type { ProviderCategory } from '../../../generated/site-orval/models.ts'
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { getSiteDataSourcesListSuspenseQueryOptions } from '../../../generated/site-orval/site-data-sources/site-data-sources.ts'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { Route as newIntegrationRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations/new.tsx'
import { catalogGroups } from '../../../utils/catalogGroups.ts'
import { dataSourceLink } from '../../../utils/dataSourceLink.ts'
import { isOneOf } from '../../../utils/oneOf.ts'
import { can } from '../../../utils/permissions.ts'
import { isGuide, serviceUses } from '../../../utils/serviceUses.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ChoiceGroup } from './ChoiceGroup.tsx'
import { DataSourceLogo } from './DataSourceLogo.tsx'
import { ServiceUseBadges } from './ServiceUseBadges.tsx'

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

// The Categories of the bundled adapters. One of an operator's own adapter keeps the title of its
// manifest.
const CATEGORIES = [
  'advertising',
  'automation',
  'cdp',
  'chat',
  'commerce',
  'crm',
  'database',
  'email',
  'forms',
  'messaging',
  'payments',
  'push',
  'scheduling',
  'sms',
  'support',
] as const

function Services({ workspaceId }: { workspaceId: string }) {
  const { t, i18n } = useTranslation()
  const [search, setSearch] = useState('')
  const [{ data: catalog }, { data: summaries }] = useSuspenseQueries({
    queries: [
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
      getSiteDataSourcesListSuspenseQueryOptions(workspaceId),
    ],
  })
  const services = catalog
    .filter((entry) => !entry.sends)
    .map((entry) => ({
      entry,
      description:
        entry.description ||
        (entry.dataSource?.receiveEvents?.mode === 'forwarded'
          ? t(($) => $.settings.outsideServices.platformDescription, {
              platform: entry.displayName,
            })
          : ''),
    }))
  if (services.length === 0) {
    return <Alert>{t(($) => $.settings.outsideServices.none)}</Alert>
  }
  const inUse = new Set(summaries.map(({ providerId }) => providerId))
  const categoryTitle = (category: ProviderCategory | undefined) => {
    if (!category) {
      return t(($) => $.settings.outsideServices.otherServices)
    }
    const { id, title } = category
    return isOneOf(CATEGORIES, id) ? t(($) => $.settings.outsideServices.categories[id]) : title
  }
  const groups = catalogGroups(services, {
    query: search,
    locale: i18n.language,
    title: categoryTitle,
  })

  return (
    <Stack>
      <TextInput
        type="search"
        aria-label={t(($) => $.settings.outsideServices.search)}
        placeholder={t(($) => $.settings.outsideServices.search)}
        leftSection={<Icon icon={IconSearch} />}
        value={search}
        onChange={(event) => setSearch(event.currentTarget.value)}
      />
      {groups.length === 0 && <NoMatchState onClear={() => setSearch('')} />}
      {groups.map((group) => (
        <ChoiceGroup key={group.id} title={group.title}>
          {group.services.map(({ entry, description }) => (
            <ChoiceLink
              key={entry.providerId}
              {...dataSourceLink(workspaceId, entry.providerId)}
              logo={<DataSourceLogo entry={entry} workspaceId={workspaceId} />}
              name={entry.displayName}
              description={description}
              badge={
                <>
                  <ServiceUseBadges uses={serviceUses(entry)} />
                  {isGuide(entry) && (
                    <Badge variant="light" color="gray">
                      {t(($) => $.settings.outsideServices.guide)}
                    </Badge>
                  )}
                  {inUse.has(entry.providerId) && (
                    <StatusIndicator type="success">
                      {t(($) => $.settings.outsideServices.connected)}
                    </StatusIndicator>
                  )}
                </>
              }
            />
          ))}
        </ChoiceGroup>
      ))}
    </Stack>
  )
}
