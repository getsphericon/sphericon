import { Group, Paper, Stack, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { siteIntegrationsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zIntegrationChannel } from '../../generated/site/zod.gen.ts'
import { Route } from '../../routes/workspaces/$workspaceId/channels.tsx'
import { IntegrationsSection } from './IntegrationsSection.tsx'
import { SettingsFrame } from './settings/SettingsFrame.tsx'

function ChannelDirectory({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(siteIntegrationsListOptions({ path: { workspaceId } }))
  return (
    <Stack>
      {zIntegrationChannel.options.map((channel) => {
        const providers = data.filter((provider) => provider.channel === channel)
        let status: string = t(($) => $.channelDirectory.empty)
        if (providers.length > 0) {
          status = providers.some((provider) => provider.enabled)
            ? t(($) => $.channelDirectory.enabled)
            : t(($) => $.channelDirectory.disabled)
        }
        return (
          <Paper key={channel} withBorder p="md">
            <Group justify="space-between">
              <AnchorLink to={Route.to} params={{ workspaceId }} search={{ channel }}>
                {t(($) => $.settings.integrations.channels[channel])}
              </AnchorLink>
              <Text size="sm">{status}</Text>
            </Group>
          </Paper>
        )
      })}
    </Stack>
  )
}

export function ChannelsPage() {
  const { t } = useTranslation()
  const { workspaceId } = Route.useParams()
  const { channel } = Route.useSearch()
  if (channel) {
    return (
      <SettingsFrame
        workspaceId={workspaceId}
        title={t(($) => $.settings.integrations.channels[channel])}
      >
        {(workspace) => (
          <IntegrationsSection key={channel} workspace={workspace} channelFilter={channel} />
        )}
      </SettingsFrame>
    )
  }
  return (
    <Stack>
      <Title order={2}>{t(($) => $.nav.channels)}</Title>
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <ChannelDirectory workspaceId={workspaceId} />
      </QueryBoundary>
    </Stack>
  )
}
