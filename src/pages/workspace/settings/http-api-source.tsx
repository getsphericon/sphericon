import { Anchor, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/http-api.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { SendEvents } from './SendEvents.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

export function HttpApiSourcePage() {
  const params = httpApiRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame
      workspaceId={params.workspaceId}
      title={t(($) => $.settings.dataSources.httpApi)}
    >
      {() => (
        <Stack>
          <AnchorLink to={dataSourcesRoute.to} params={params}>
            {t(($) => $.settings.dataSources.title)}
          </AnchorLink>
          <Text variant="description">{t(($) => $.settings.dataSources.httpApiDescription)}</Text>
          <Group>
            <Anchor href={docsLink('guide-api')}>
              {t(($) => $.settings.dataSources.httpApiGuide)}
            </Anchor>
            <AnchorLink to={apiKeysRoute.to} params={params}>
              {t(($) => $.settings.nav.apiKeys)}
            </AnchorLink>
          </Group>
          <SendEvents />
        </Stack>
      )}
    </SettingsFrame>
  )
}
