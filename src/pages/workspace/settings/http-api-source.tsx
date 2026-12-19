import { Anchor, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useResourceKind } from '../../../components/resourceKind.tsx'
import { Route as httpApiRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/http-api.tsx'
import { docsLink } from '../../../utils/docs.ts'
import { ApiEventAuthentication } from './ApiEventAuthentication.tsx'
import { ApiEventSample } from './ApiEventSample.tsx'
import { OwnSourceLogo } from './DataSourceLogo.tsx'
import { SendEvents } from './SendEvents.tsx'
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
      title={t(($) => $.settings.dataSources.backend)}
    >
      {() => (
        <Stack>
          <Text variant="description">{t(($) => $.settings.dataSources.httpApiDescription)}</Text>
          <ApiEventAuthentication workspaceId={params.workspaceId} />
          <ApiEventSample format="curl" />
          <Anchor href={docsLink('guide-api')}>
            {t(($) => $.settings.dataSources.httpApiGuide)}
          </Anchor>
          <SendEvents />
        </Stack>
      )}
    </SettingsFrame>
  )
}
