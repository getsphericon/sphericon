import { Code, Grid, List, Paper, SimpleGrid, Stack, Text, Title } from '@mantine/core'
import { IconExternalLink } from '@tabler/icons-react'
import { Trans, useTranslation } from 'react-i18next'

import { CodeBlock } from '../../../components/CodeBlock.tsx'
import { CopyField } from '../../../components/CopyField.tsx'
import { CopyTextButton } from '../../../components/CopyTextButton.tsx'
import { AnchorLink, ButtonLink } from '../../../components/RouterLink.tsx'
import makeEvent from '../../../examples/make-event.json' with { type: 'json' }
import { Route as activityRoute } from '../../../routes/workspaces/$workspaceId/activity.tsx'
import { Route as apiKeysRoute } from '../../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as dataSourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/index.tsx'
import { Route as makeRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources/make.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

const EXAMPLE_BODY = JSON.stringify(makeEvent, null, 2)

// MakeSourcePage leads through a Make scenario that sends Events to the HTTP API: the steps at the
// left, the values of Make's request form at the right. API access and Activity open in a new tab,
// so the guide stays where the person left it.
export function MakeSourcePage() {
  const { workspaceId } = makeRoute.useParams()
  const { t } = useTranslation()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.dataSources.make.title)}>
      {() => (
        <Stack>
          <AnchorLink to={dataSourcesRoute.to} params={{ workspaceId }}>
            {t(($) => $.settings.dataSources.title)}
          </AnchorLink>
          <Grid gap="xl">
            <Grid.Col span={{ base: 12, lg: 5 }}>
              <Steps workspaceId={workspaceId} />
            </Grid.Col>
            <Grid.Col span={{ base: 12, lg: 7 }}>
              <RequestValues />
            </Grid.Col>
          </Grid>
        </Stack>
      )}
    </SettingsFrame>
  )
}

function Steps({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const components = { code: <Code /> }

  return (
    <List type="ordered" spacing="lg">
      <List.Item>
        <Stack gap="xs" align="flex-start">
          <Text>
            <Trans
              t={t}
              i18nKey={($) => $.settings.dataSources.make.createToken}
              components={components}
            />
          </Text>
          <ButtonLink
            to={apiKeysRoute.to}
            params={{ workspaceId }}
            target="_blank"
            variant="default"
            rightSection={<IconExternalLink size={14} aria-hidden />}
          >
            {t(($) => $.settings.dataSources.make.openApiAccess)}
          </ButtonLink>
        </Stack>
      </List.Item>
      <List.Item>{t(($) => $.settings.dataSources.make.startScenario)}</List.Item>
      <List.Item>{t(($) => $.settings.dataSources.make.addRequest)}</List.Item>
      <List.Item>
        <Stack gap="xs">
          <Text>{t(($) => $.settings.dataSources.make.mapBody)}</Text>
          <List size="sm" spacing={4}>
            <List.Item>
              <Trans
                t={t}
                i18nKey={($) => $.settings.dataSources.make.mapSubjectId}
                components={components}
              />
            </List.Item>
            <List.Item>
              <Trans
                t={t}
                i18nKey={($) => $.settings.dataSources.make.mapAction}
                components={components}
              />
            </List.Item>
            <List.Item>
              <Trans
                t={t}
                i18nKey={($) => $.settings.dataSources.make.mapClientEventId}
                components={components}
              />
            </List.Item>
          </List>
        </Stack>
      </List.Item>
      <List.Item>
        <Stack gap="xs" align="flex-start">
          <Text>
            <Trans
              t={t}
              i18nKey={($) => $.settings.dataSources.make.runOnce}
              components={components}
            />
          </Text>
          <ButtonLink
            to={activityRoute.to}
            params={{ workspaceId }}
            search={{ action: makeEvent.events[0]?.action, page: 1 }}
            target="_blank"
            variant="default"
            rightSection={<IconExternalLink size={14} aria-hidden />}
          >
            {t(($) => $.settings.dataSources.make.openActivity)}
          </ButtonLink>
        </Stack>
      </List.Item>
    </List>
  )
}

function RequestValues() {
  const { t } = useTranslation()
  // The instance's own address: the console is served from it.
  const url = `${window.location.origin}/api/events`

  return (
    <Paper withBorder p="md">
      <Stack>
        <Title order={2} size="h4">
          {t(($) => $.settings.dataSources.make.requestTitle)}
        </Title>
        <CopyField label={t(($) => $.settings.dataSources.make.url)} value={url} />
        <SimpleGrid cols={{ base: 1, sm: 2 }}>
          <CopyField label={t(($) => $.settings.dataSources.make.method)} value="POST" />
          <CopyField
            label={t(($) => $.settings.dataSources.make.contentType)}
            value="application/json"
          />
          <CopyField
            label={t(($) => $.settings.dataSources.make.keyHeader)}
            value="Authorization"
          />
          <CopyField
            label={t(($) => $.settings.dataSources.make.keyValue)}
            value="Bearer YOUR_API_TOKEN"
          />
        </SimpleGrid>
        <Stack gap="xs" align="flex-start">
          <Text size="sm" fw={500}>
            {t(($) => $.settings.dataSources.make.body)}
          </Text>
          <CodeBlock w="100%">{EXAMPLE_BODY}</CodeBlock>
          <CopyTextButton
            value={EXAMPLE_BODY}
            label={t(($) => $.settings.dataSources.make.copyBody)}
            variant="default"
          />
        </Stack>
      </Stack>
    </Paper>
  )
}
