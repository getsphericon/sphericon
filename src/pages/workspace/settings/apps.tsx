import { Anchor, Button, Card, List, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { CodeBlock } from '../../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../../components/CopyTextButton.tsx'
import { AnchorLink } from '../../../components/RouterLink.tsx'
import { Route as activityRoute } from '../../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as appsRoute } from '../../../routes/workspaces/$workspaceId/settings/apps.tsx'
import { appsCatalog, hasDocumentedApps } from '../../../utils/appsCatalog.ts'
import { SettingsFrame } from './SettingsFrame.tsx'

type CatalogApp = (typeof appsCatalog)[number]

export function AppsPage({ catalog = appsCatalog }: { catalog?: readonly CatalogApp[] }) {
  const { workspaceId } = appsRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.apps)}>
      {() =>
        hasDocumentedApps(catalog) ? (
          <Stack>
            {catalog.map((app) => (
              <AppCard key={app.id} app={app} workspaceId={workspaceId} />
            ))}
          </Stack>
        ) : (
          <Text>{t(($) => $.settings.apps.empty)}</Text>
        )
      }
    </SettingsFrame>
  )
}

function AppCard({ app, workspaceId }: { app: CatalogApp; workspaceId: string }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  const setupTitle = t(($) => $.settings.apps.catalog[app.id].setup)
  const exampleBody = JSON.stringify(app.example, null, 2)

  return (
    <Card withBorder>
      <Stack align="flex-start">
        <Title order={2}>{t(($) => $.settings.apps.catalog[app.id].name)}</Title>
        <Stack gap="xs">
          <Title order={3}>{t(($) => $.settings.apps.trigger)}</Title>
          <Text>{t(($) => $.settings.apps.catalog[app.id].trigger)}</Text>
          <Title order={3}>{t(($) => $.settings.apps.action)}</Title>
          <Text>{t(($) => $.settings.apps.catalog[app.id].action)}</Text>
        </Stack>
        <Button onClick={open}>{setupTitle}</Button>
      </Stack>

      <Modal opened={opened} onClose={close} title={setupTitle} size="lg">
        <Stack>
          <Anchor href={app.setupUrl} target="_blank" rel="noopener noreferrer">
            {t(($) => $.settings.apps.catalog[app.id].open)}
          </Anchor>
          <List type="ordered" spacing="sm">
            <List.Item>
              <Text>{t(($) => $.settings.apps.createToken)}</Text>
              <AnchorLink to={apiKeysRoute.to} params={{ workspaceId }}>
                {t(($) => $.settings.nav.apiKeys)}
              </AnchorLink>
            </List.Item>
            <List.Item>{t(($) => $.settings.apps.catalog[app.id].scenario)}</List.Item>
            <List.Item>{t(($) => $.settings.apps.catalog[app.id].request)}</List.Item>
            <List.Item>{t(($) => $.settings.apps.catalog[app.id].credentials)}</List.Item>
            <List.Item>{t(($) => $.settings.apps.catalog[app.id].test)}</List.Item>
          </List>
          <Stack gap="xs" align="stretch">
            <Text fw={500}>{t(($) => $.settings.apps.exampleBody)}</Text>
            <CodeBlock>{exampleBody}</CodeBlock>
            <CopyTextButton value={exampleBody} label={t(($) => $.settings.apps.copyExample)} />
          </Stack>
          <Text>{t(($) => $.settings.apps.catalog[app.id].verify)}</Text>
          <AnchorLink
            to={activityRoute.to}
            params={{ workspaceId }}
            search={{ action: app.example.events[0]?.action, page: 1 }}
          >
            {t(($) => $.activity.title)}
          </AnchorLink>
        </Stack>
      </Modal>
    </Card>
  )
}
