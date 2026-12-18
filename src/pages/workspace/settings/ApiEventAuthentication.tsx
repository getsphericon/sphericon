import { Code, Stack, Text, Title } from '@mantine/core'
import { Trans, useTranslation } from 'react-i18next'

import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'

export function ApiEventAuthentication({
  workspaceId,
  target,
}: {
  workspaceId: string
  target?: '_blank'
}) {
  const { t } = useTranslation()

  return (
    <Stack gap="xs" align="flex-start">
      <Title order={2}>{t(($) => $.settings.dataSources.authentication)}</Title>
      <Text>
        <Trans
          t={t}
          i18nKey={($) => $.settings.dataSources.apiEventAuthentication}
          components={{ code: <Code /> }}
        />
      </Text>
      <AnchorLink to={apiKeysRoute.to} params={{ workspaceId }} {...(target && { target })}>
        {t(($) => $.settings.nav.apiKeys)}
      </AnchorLink>
    </Stack>
  )
}
