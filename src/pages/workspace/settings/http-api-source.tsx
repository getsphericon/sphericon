import { Anchor, Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/http-api.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { ApiEventAuthentication } from './ApiEventAuthentication.tsx'
import { ApiEventSample } from './ApiEventSample.tsx'
import { OwnSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { VerifiedAddressSetup } from './VerifiedAddressSetup.tsx'

export function HttpApiSourcePage() {
  const params = httpApiRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame
      workspaceId={params.workspaceId}
      trail={
        <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId: params.workspaceId }}>
          {t(($) => $.settings.dataSources.title)}
        </AnchorLink>
      }
      logo={<OwnSourceLogo source="httpApi" />}
      title={t(($) => $.settings.dataSources.httpApi)}
    >
      {(workspace) => (
        <Stack>
          <Text variant="description">{t(($) => $.settings.dataSources.httpApiDescription)}</Text>
          <ApiEventAuthentication workspaceId={params.workspaceId} />
          <Stack gap="xs">
            <Title order={2}>{t(($) => $.settings.dataSources.workflowSetup)}</Title>
            <Text>{t(($) => $.settings.dataSources.workflowMapping)}</Text>
          </Stack>
          <ApiEventSample format="curl" apiUrl={workspace.apiUrl} />
          <VerifiedAddressSetup workspace={workspace} />
          <Anchor href={docsLink('guide-api')}>
            {t(($) => $.settings.dataSources.httpApiGuide)}
          </Anchor>
        </Stack>
      )}
    </SettingsFrame>
  )
}
