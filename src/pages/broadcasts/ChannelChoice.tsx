import { Box, Card, Group, SimpleGrid, Stack, Text, ThemeIcon } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink, CardLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { siteIntegrationsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { BroadcastChannel } from '../../generated/site/types.gen.ts'
import { zBroadcastChannel } from '../../generated/site/zod.gen.ts'
import { Route as broadcastsCreateRoute } from '../../routes/workspaces/$workspaceId/broadcasts/new_/$channel.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/settings/channels/index.tsx'
import { channelIcons } from '../../utils/channelIcons.ts'

// A new Broadcast starts with its Channel (ADR 0080): a card per Channel, each a link to that
// Channel's create page. A Channel the Workspace has no enabled Integration for is shown but not
// offered, with the way to set one up at the foot of its card.
export function BroadcastChannelChoicePage() {
  const { t } = useTranslation()
  return (
    <Stack>
      <div>
        <PageHeader title={t(($) => $.broadcasts.createTitle)} />
        <Text c="dimmed">{t(($) => $.broadcasts.createDescription)}</Text>
      </div>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.broadcasts.channelsLoadError)}
      >
        <ChannelCards />
      </QueryBoundary>
    </Stack>
  )
}

function ChannelCards() {
  const { workspaceId } = workspaceRoute.useParams()
  const { data: integrations } = useSuspenseQuery(
    siteIntegrationsListOptions({ path: { workspaceId } }),
  )
  const sendable = (channel: BroadcastChannel) =>
    integrations.some((integration) => integration.enabled && integration.channel === channel)

  return (
    <SimpleGrid cols={{ base: 1, sm: 3 }}>
      {zBroadcastChannel.options.map((channel) =>
        sendable(channel) ? (
          <CardLink
            key={channel}
            withBorder
            padding="lg"
            to={broadcastsCreateRoute.to}
            params={{ workspaceId, channel }}
          >
            <ChannelText channel={channel} />
          </CardLink>
        ) : (
          <Card key={channel} withBorder padding="lg" aria-disabled>
            <ChannelText channel={channel} disabled />
          </Card>
        ),
      )}
    </SimpleGrid>
  )
}

function ChannelText({ channel, disabled }: { channel: BroadcastChannel; disabled?: boolean }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const Icon = channelIcons[channel]
  return (
    <Stack gap="xs" flex={1}>
      <Group gap="sm" wrap="nowrap">
        <ThemeIcon variant="light" size="lg" {...(disabled && { color: 'gray' })}>
          <Icon size={20} aria-hidden />
        </ThemeIcon>
        <Text fw={600} {...(disabled && { c: 'dimmed' })}>
          {t(($) => $.broadcasts.channels[channel])}
        </Text>
      </Group>
      <Text size="sm" c="dimmed">
        {t(($) => $.broadcasts.channelDescriptions[channel])}
      </Text>
      {disabled ? (
        <Box mt="auto">
          <AnchorLink size="sm" to={channelsRoute.to} params={{ workspaceId }}>
            {t(($) => $.broadcasts.channelNoneLink)}
          </AnchorLink>
        </Box>
      ) : null}
    </Stack>
  )
}
