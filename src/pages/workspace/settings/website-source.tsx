import { Stack, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { can } from '../../../utils/permissions.ts'
import { IdentitySecretSection } from './IdentitySecretSection.tsx'
import { LinkIdentitySection } from './LinkIdentitySection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { TrackerConsentSetting, TrackerSetup } from './WebsiteTracking.tsx'

export function WebsiteSourcePage() {
  const { workspaceId } = websiteRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.dataSources.website)}>
      {(workspace) => (
        <Stack gap="xl">
          <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
            {t(($) => $.settings.dataSources.title)}
          </AnchorLink>
          <Stack gap="md">
            <Title order={2}>{t(($) => $.settings.dataSources.installation)}</Title>
            <TrackerSetup workspace={workspace} />
          </Stack>
          <Stack gap="md">
            <Title order={2}>{t(($) => $.settings.nav.trackingIdentity)}</Title>
            {can(workspace, 'tokens:manage') && <IdentitySecretSection workspaceId={workspaceId} />}
            <LinkIdentitySection workspace={workspace} />
          </Stack>
          <Stack gap="md">
            <Title order={2}>{t(($) => $.settings.dataSources.consent)}</Title>
            <TrackerConsentSetting workspace={workspace} />
          </Stack>
        </Stack>
      )}
    </SettingsFrame>
  )
}
