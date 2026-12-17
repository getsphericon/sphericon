import { Button, Card, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPlus } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../../components/headerControl.ts'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as websiteRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/website.tsx'
import { DataSourceCatalog } from './DataSourceCatalog.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'
import { WebsiteActivity } from './WebsiteTracking.tsx'

export function DataSourcesPage() {
  const { workspaceId } = dataSourcesRoute.useParams()
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()

  return (
    <SettingsFrame
      workspaceId={workspaceId}
      title={t(($) => $.settings.dataSources.title)}
      renderAdd={() => (
        <Button {...headerControl} leftSection={<IconPlus size={14} aria-hidden />} onClick={open}>
          {t(($) => $.settings.dataSources.add)}
        </Button>
      )}
    >
      {() => (
        <>
          <DataSourceCatalog workspaceId={workspaceId} opened={opened} onClose={close} />
          <Card withBorder>
            <Stack gap="xs">
              <Title order={2}>
                <AnchorLink to={websiteRoute.to} params={{ workspaceId }} inherit>
                  {t(($) => $.settings.dataSources.website)}
                </AnchorLink>
              </Title>
              <Text size="sm" c="dimmed">
                {t(($) => $.settings.dataSources.websiteType)}
              </Text>
              <WebsiteActivity workspaceId={workspaceId} />
            </Stack>
          </Card>
        </>
      )}
    </SettingsFrame>
  )
}
