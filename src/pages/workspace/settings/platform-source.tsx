import { Alert, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/platforms/$platform.tsx'
import { can } from '../../../utils/permissions.ts'
import { EventSourcesSection } from './EventSourcesSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function PlatformSourcePage() {
  const { workspaceId, platform } = platformRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.eventSources.pageTitle)}>
      {(workspace) => (
        <Stack>
          <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
            {t(($) => $.settings.dataSources.title)}
          </AnchorLink>
          {can(workspace, 'event_sources:manage') ? (
            <EventSourcesSection workspaceId={workspaceId} platform={platform} />
          ) : (
            <Alert>{t(($) => $.settings.eventSources.manageRequired)}</Alert>
          )}
        </Stack>
      )}
    </SettingsFrame>
  )
}
