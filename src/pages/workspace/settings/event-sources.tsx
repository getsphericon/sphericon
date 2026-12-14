import { Anchor, Box, Group, Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { Route as sourcesRoute } from '../../../routes/workspaces/$workspaceId/settings/tracking/sources.tsx'
import { DOCS_URL, REPOSITORY_DOCS_URL } from '../../../utils/docs.ts'
import { can } from '../../../utils/permissions.ts'
import { EventSourcesSection } from './EventSourcesSection.tsx'
import { SettingsFrame } from './SettingsFrame.tsx'

// SendEvents links the SDKs that send events from the customer's own code, past the site tracker.
function SendEvents() {
  const { t } = useTranslation()
  const links = [
    { href: `${DOCS_URL}/sdk/analytics/`, label: t(($) => $.settings.browserSdkLink) },
    {
      href: `${REPOSITORY_DOCS_URL}/packages/node/README.md`,
      label: t(($) => $.settings.nodeSdkLink),
    },
    { href: `${REPOSITORY_DOCS_URL}/sdks/go/README.md`, label: 'Go' },
    { href: `${REPOSITORY_DOCS_URL}/sdks/java/README.md`, label: 'Java' },
    { href: `${REPOSITORY_DOCS_URL}/sdks/csharp/README.md`, label: 'C#' },
    { href: `${REPOSITORY_DOCS_URL}/sdks/python/README.md`, label: 'Python' },
    { href: `${REPOSITORY_DOCS_URL}/sdks/php/README.md`, label: 'PHP' },
    { href: `${REPOSITORY_DOCS_URL}/sdks/ruby/README.md`, label: 'Ruby' },
  ]

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.sendEventsTitle)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.sendEventsDescription)}
      </Text>
      <Group gap="md">
        {links.map((link) => (
          <Anchor key={link.href} href={link.href} target="_blank" rel="noreferrer" size="sm">
            {link.label}
          </Anchor>
        ))}
      </Group>
    </Box>
  )
}

// EventSourcesPage is where events come from past the site tracker: the customer data platforms an
// Owner or Admin connects (ADR 0236), offered only with event_sources:manage as the API refuses
// everyone else, and the SDKs for the customer's own code, which every member sees.
export function EventSourcesPage() {
  const { t } = useTranslation()
  const { workspaceId } = sourcesRoute.useParams()

  return (
    <SettingsFrame workspaceId={workspaceId} title={t(($) => $.settings.nav.trackingSources)}>
      {(workspace) => (
        <Stack gap="xl">
          {can(workspace, 'event_sources:manage') && (
            <EventSourcesSection workspaceId={workspace.id} />
          )}
          <SendEvents />
        </Stack>
      )}
    </SettingsFrame>
  )
}
