import { Badge, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Trans, useTranslation } from 'react-i18next'

import { ChoiceLink } from '../../../components/ChoiceTile.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as contactImportRoute } from '../../../routes/workspaces/$workspaceId/contacts/imports/new.tsx'
import { Route as formsRoute } from '../../../routes/workspaces/$workspaceId/onsite-forms.tsx'
import { Route as listRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as newSourceRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/new.tsx'
import { Route as backendRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/backend.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/http-api.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/mobile.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { Route as integrationsRoute } from '../../../routes/workspaces/$workspaceId/settings/integrations.tsx'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ChoiceGroup } from './ChoiceGroup.tsx'
import { OwnSourceLogo } from './DataSourceLogo.tsx'

// The catalog of the Workspace's own Data sources over their list, at an address of its own (ADR 0348).
// It only picks: a choice opens that source's page. An outside service is in the catalog of
// Integrations (ADR 0422).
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
          ...(!can(workspace, 'contacts:import') && {
            disabled: true,
            badge: (
              <Badge color="gray" variant="light">
                {t(($) => $.settings.dataSources.csvImportPermission)}
              </Badge>
            ),
          }),
        },
      ],
    },
  ] as const

  return (
    <RoutedDialog list={listRoute.to} size="xl" title={t(($) => $.settings.dataSources.add)}>
      {() => (
        <Stack>
          {builtInGroups.map(({ title, choices }) => (
            <ChoiceGroup key={title} title={title} order={3}>
              {choices.map(({ source, ...choice }) => (
                <ChoiceLink
                  key={source}
                  {...choice}
                  params={params}
                  logo={<OwnSourceLogo source={source} />}
                />
              ))}
            </ChoiceGroup>
          ))}
          <Text size="sm">
            <Trans
              t={t}
              i18nKey={($) => $.settings.dataSources.integrationsHint}
              components={{
                integrations: <AnchorLink to={integrationsRoute.to} params={params} size="sm" />,
              }}
            />
          </Text>
        </Stack>
      )}
    </RoutedDialog>
  )
}
