import { Anchor, Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useResourceKind } from '../../../components/resourceKind.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/http-api.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { ApiEventAuthentication } from './ApiEventAuthentication.tsx'
import { ApiEventSample } from './ApiEventSample.tsx'
import { OwnSourceLogo } from './DataSourceLogo.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function HttpApiSourcePage() {
  const params = httpApiRoute.useParams()
  const kind = useResourceKind('dataSource')
  const { t } = useTranslation()

  return (
    <SettingsFrame
      workspaceId={params.workspaceId}
      kind={kind}
      logo={<OwnSourceLogo source="httpApi" />}
      title={t(($) => $.settings.dataSources.httpApi)}
    >
      {() => (
        <Stack>
          <Text variant="description">{t(($) => $.settings.dataSources.httpApiDescription)}</Text>
          <ApiEventAuthentication workspaceId={params.workspaceId} />
          <Stack gap="xs">
            <Title order={2}>{t(($) => $.settings.dataSources.workflowSetup)}</Title>
            <Text>{t(($) => $.settings.dataSources.workflowMapping)}</Text>
          </Stack>
          <ApiEventSample format="curl" />
          <Anchor href={docsLink('guide-api')}>
            {t(($) => $.settings.dataSources.httpApiGuide)}
          </Anchor>
        </Stack>
      )}
    </SettingsFrame>
  )
}
