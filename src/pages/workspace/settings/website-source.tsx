import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/website.tsx'
import { can } from '../../../utils/permissions.ts'
import { OwnSourceLogo } from './DataSourceLogo.tsx'
import { ExcludedReferrersSection } from './ExcludedReferrersSection.tsx'
import { IdentitySecretSection } from './IdentitySecretSection.tsx'
import { LinkIdentitySection } from './LinkIdentitySection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { SitesSection } from './SitesSection.tsx'
import { VerifiedAddressSetup } from './VerifiedAddressSetup.tsx'
import { TrackerConsentSetting, TrackerSetup } from './WebsiteTracking.tsx'

// The identify a signed-in page sends: the token is what the site's server signs with the secret.
const IDENTIFY_SNIPPET = `_spq.push(['identify', { identityToken: '<the token your server signs>' }]);`

export function WebsiteSourcePage() {
  const { workspaceId } = websiteRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      trail={
        <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.dataSources.title)}
        </AnchorLink>
      }
      logo={<OwnSourceLogo source="website" />}
      title={t(($) => $.settings.dataSources.website)}
    >
      {(workspace) => (
        <Stack gap="xl">
          <Stack gap="xs">
            <Title order={2}>{t(($) => $.settings.dataSources.authentication)}</Title>
            <Text>{t(($) => $.settings.dataSources.websiteAuthentication)}</Text>
          </Stack>
          <Stack gap="md">
            <Title order={2}>{t(($) => $.settings.dataSources.installation)}</Title>
            <TrackerSetup workspace={workspace} />
          </Stack>
          <SitesSection workspace={workspace} />
          <Stack gap="md">
            <Title order={2}>{t(($) => $.settings.nav.trackingIdentity)}</Title>
            {can(workspace, 'tokens:manage') && (
              <IdentitySecretSection
                workspaceId={workspaceId}
                description={t(($) => $.settings.identitySecret.description)}
                sample={{ code: IDENTIFY_SNIPPET, language: 'js' }}
              />
            )}
            <LinkIdentitySection workspace={workspace} />
          </Stack>
          <VerifiedAddressSetup workspace={workspace} fromBrowser />
          <Stack gap="md">
            <Title order={2}>{t(($) => $.settings.dataSources.consent)}</Title>
            <TrackerConsentSetting workspace={workspace} />
          </Stack>
          <ExcludedReferrersSection workspace={workspace} />
        </Stack>
      )}
    </SettingsFrame>
  )
}
