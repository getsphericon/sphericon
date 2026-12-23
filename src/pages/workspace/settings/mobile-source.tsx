import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { Route as liveEventsRoute } from '../../../routes/workspaces/$workspaceId/live-events.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as mobileRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/mobile.tsx'
import { can } from '../../../utils/permissions.ts'
import { OwnSourceLogo } from './DataSourceLogo.tsx'
import { IdentitySecretSection } from './IdentitySecretSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { collectEventCommand, useTrackerUrl } from './trackerUrl.ts'

const MOBILE_SAMPLE_ACTION = 'app.setup_test'

export function MobileSourcePage() {
  const { workspaceId } = mobileRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      trail={
        <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
          {t(($) => $.settings.dataSources.title)}
        </AnchorLink>
      }
      logo={<OwnSourceLogo source="mobile" />}
      title={t(($) => $.settings.dataSources.mobileApp)}
    >
      {(workspace) => (
        <Stack gap="xl">
          <Stack gap="xs">
            <Title order={2}>{t(($) => $.settings.dataSources.authentication)}</Title>
            <Text>{t(($) => $.settings.dataSources.mobileAuthentication)}</Text>
          </Stack>
          <Stack gap="md">
            <Title order={2}>{t(($) => $.settings.dataSources.installation)}</Title>
            <MobileSetup workspace={workspace} />
          </Stack>
          {can(workspace, 'tokens:manage') && <MobileIdentity workspace={workspace} />}
        </Stack>
      )}
    </SettingsFrame>
  )
}

// The identify the app sends once its server has signed a token for the person signed in.
function MobileIdentity({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const trackerUrl = useTrackerUrl(workspace)
  const body = JSON.stringify({
    visitorId: 'app-user',
    identityToken: '<the token your server signs>',
  })
  const command = [
    `curl -X POST "${trackerUrl}/collect/identify" \\`,
    `  -H "content-type: application/json" \\`,
    `  -H "x-collect-key: ${workspace.collectKey}" \\`,
    `  -d '${body}'`,
  ].join('\n')

  return (
    <Stack gap="md">
      <Title order={2}>{t(($) => $.settings.nav.trackingIdentity)}</Title>
      <IdentitySecretSection
        workspaceId={workspace.id}
        description={t(($) => $.settings.identitySecret.mobileDescription)}
        sample={{ code: command, language: 'bash' }}
      />
    </Stack>
  )
}

function MobileSetup({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const trackerUrl = useTrackerUrl(workspace)
  const command = collectEventCommand(trackerUrl, workspace.collectKey, MOBILE_SAMPLE_ACTION)

  return (
    <Stack gap="sm">
      <Text>{t(($) => $.settings.dataSources.mobileInstructions)}</Text>
      <Text>{t(($) => $.settings.dataSources.mobileTestInstructions)}</Text>
      <HighlightedCode
        code={command}
        language="bash"
        copyLabel={t(($) => $.settings.dataSources.copySampleRequest)}
      />
      <AnchorLink
        to={liveEventsRoute.to}
        params={{ workspaceId: workspace.id }}
        search={{ source: 'browser', call: 'event', action: MOBILE_SAMPLE_ACTION, page: 1 }}
        size="sm"
      >
        {t(($) => $.settings.viewActivity)}
      </AnchorLink>
    </Stack>
  )
}
